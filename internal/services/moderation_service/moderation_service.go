// Package moderation_service has the moderation of the admin webapp: backlog of unofficial events, approval and
// withdrawal (US #335, Taiga #336; US #43, Taiga #176), the alerts of illicit content (US #306 and #307, Taiga #328
// and #330), and the moderation of users and resolution of reports (US #338 and #42, Taiga #339 and #175).
package moderation_service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/repositories/moderation_repository"
	"api-aprop/internal/services/report_service"
)

// TODO(DP-057): page sizes and lengths proposed by the backend, pending the admin webapp.
const (
	DefaultPageSize = 20
	MaxPageSize     = 50
	MaxQueryLength  = 100
	MaxReasonLength = 1000
)

// ReportLister reads the reports for the moderation cards and the resolutions.
type ReportLister interface {
	ListReports(ctx context.Context, filter report_model.Filter) (report_model.Page, error)
	GetReport(ctx context.Context, id int) (report_model.Report, error)
}

type ModerationService struct {
	repository moderation_repository.Repository
	reports    ReportLister
	avatars    s3_client.AvatarSigner
	accounts   AccountDisabler
}

var _ Service = (*ModerationService)(nil)

func NewModerationService(repository moderation_repository.Repository, reports ReportLister) *ModerationService {
	return &ModerationService{repository: repository, reports: reports}
}

// WithAvatarSigner signs the profile pictures of the creators and moderators (#247).
func (s *ModerationService) WithAvatarSigner(avatars s3_client.AvatarSigner) *ModerationService {
	s.avatars = avatars
	return s
}

func (s *ModerationService) ListUnofficialEvents(ctx context.Context, filter moderation_model.EventFilter) (moderation_model.EventPage, error) {
	if filter.PageSize == 0 {
		filter.PageSize = DefaultPageSize
	}
	if filter.PageNum < 0 || filter.PageSize < 0 || filter.PageSize > MaxPageSize {
		return moderation_model.EventPage{}, fmt.Errorf("%w: pageNum must be at least 0 and pageSize between 1 and %d", ErrInvalidFilter, MaxPageSize)
	}
	filter.Query = strings.TrimSpace(filter.Query)
	if utf8.RuneCountInString(filter.Query) > MaxQueryLength {
		return moderation_model.EventPage{}, fmt.Errorf("%w: q must have at most %d characters", ErrInvalidFilter, MaxQueryLength)
	}
	if filter.ReviewStatus != "" {
		if _, ok := ParseReviewStatus(filter.ReviewStatus); !ok {
			return moderation_model.EventPage{}, fmt.Errorf("%w: status must be Pending, Approved or Withdrawn", ErrInvalidFilter)
		}
	}

	events, total, pending, err := s.repository.ListUnofficialEvents(ctx, filter)
	if err != nil {
		return moderation_model.EventPage{}, err
	}
	if events == nil {
		events = []moderation_model.UnofficialEvent{}
	}
	s.resolveAvatars(ctx, events)
	return moderation_model.EventPage{Total: total, PendingCount: pending, PageNum: filter.PageNum, PageSize: filter.PageSize, Events: events}, nil
}

func (s *ModerationService) GetUnofficialEvent(ctx context.Context, id int) (moderation_model.UnofficialEventDetail, error) {
	event, err := s.getEvent(ctx, id)
	if err != nil {
		return moderation_model.UnofficialEventDetail{}, err
	}
	page, err := s.reports.ListReports(ctx, report_model.Filter{EventID: id, PageSize: report_service.MaxPageSize})
	if err != nil {
		return moderation_model.UnofficialEventDetail{}, fmt.Errorf("list the reports of event %d: %w", id, err)
	}
	return moderation_model.UnofficialEventDetail{UnofficialEvent: event, Reports: page.Reports}, nil
}

func (s *ModerationService) ApproveEvent(ctx context.Context, admin admin_model.Admin, id int) (moderation_model.UnofficialEvent, error) {
	if id <= 0 {
		return moderation_model.UnofficialEvent{}, ErrInvalidEventID
	}
	err := s.repository.ApproveEvent(ctx, id, admin.ID, func(target moderation_model.ReviewTarget) error {
		if err := checkNotOwnEvent(admin, target); err != nil {
			return err
		}
		if target.State == event_model.UnofficialStateWithdrawn || target.ReviewStatus == moderation_model.ReviewWithdrawn {
			return ErrEventWithdrawn
		}
		return nil
	})
	if err != nil {
		return moderation_model.UnofficialEvent{}, mapRepositoryError(err)
	}
	return s.getEvent(ctx, id)
}

func (s *ModerationService) WithdrawEvent(ctx context.Context, admin admin_model.Admin, id int, reason string) (moderation_model.Withdrawal, error) {
	if id <= 0 {
		return moderation_model.Withdrawal{}, ErrInvalidEventID
	}
	reason, err := normalizeReason(reason)
	if err != nil {
		return moderation_model.Withdrawal{}, err
	}
	result, err := s.repository.WithdrawEvent(ctx, id, admin.ID, reason, func(target moderation_model.ReviewTarget) error {
		if err := checkNotOwnEvent(admin, target); err != nil {
			return err
		}
		if target.State == event_model.UnofficialStateWithdrawn {
			return ErrEventWithdrawn
		}
		return nil
	})
	if err != nil {
		return moderation_model.Withdrawal{}, mapRepositoryError(err)
	}
	event, err := s.getEvent(ctx, id)
	if err != nil {
		return moderation_model.Withdrawal{}, err
	}
	return moderation_model.Withdrawal{
		Event: event, ReportID: result.ReportID, AcceptedCount: result.AcceptedCount, NotifiedUsers: result.NotifiedUsers,
	}, nil
}

// ParseReviewStatus accepts a review status in any case ("pending", "Approved") and returns its canonical name.
func ParseReviewStatus(value string) (string, bool) {
	for _, status := range []string{moderation_model.ReviewPending, moderation_model.ReviewApproved, moderation_model.ReviewWithdrawn} {
		if strings.EqualFold(value, status) {
			return status, true
		}
	}
	return "", false
}

// checkNotOwnEvent applies R14: a moderator never approves nor withdraws an unofficial event they created.
func checkNotOwnEvent(admin admin_model.Admin, target moderation_model.ReviewTarget) error {
	if target.Creator == admin.ID {
		return ErrOwnEvent
	}
	return nil
}

func (s *ModerationService) getEvent(ctx context.Context, id int) (moderation_model.UnofficialEvent, error) {
	if id <= 0 {
		return moderation_model.UnofficialEvent{}, ErrInvalidEventID
	}
	event, err := s.repository.GetUnofficialEvent(ctx, id)
	if err != nil {
		return moderation_model.UnofficialEvent{}, mapRepositoryError(err)
	}
	events := []moderation_model.UnofficialEvent{event}
	s.resolveAvatars(ctx, events)
	return events[0], nil
}

func normalizeReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return "", fmt.Errorf("%w: the reason is required", ErrInvalidReason)
	}
	if utf8.RuneCountInString(reason) > MaxReasonLength {
		return "", fmt.Errorf("%w: the reason must have at most %d characters", ErrInvalidReason, MaxReasonLength)
	}
	return reason, nil
}

func mapRepositoryError(err error) error {
	switch {
	case errors.Is(err, moderation_repository.ErrEventNotFound):
		return fmt.Errorf("%w: %w", ErrEventNotFound, err)
	case errors.Is(err, moderation_repository.ErrNotUnofficial):
		return fmt.Errorf("%w: %w", ErrNotUnofficial, err)
	case errors.Is(err, moderation_repository.ErrImageChanged):
		return fmt.Errorf("%w: %w", ErrImageChanged, err)
	case errors.Is(err, moderation_repository.ErrUserNotFound):
		return fmt.Errorf("%w: %w", ErrUserNotFound, err)
	case errors.Is(err, moderation_repository.ErrReportNotFound):
		return fmt.Errorf("%w: %w", ErrReportNotFound, err)
	default:
		return err
	}
}

func (s *ModerationService) resolveAvatars(ctx context.Context, events []moderation_model.UnofficialEvent) {
	fields := make([]s3_client.AvatarField, 0, 2*len(events))
	for i := range events {
		creator := &events[i].Creator
		fields = append(fields, s3_client.AvatarField{UserID: creator.ID.String(), Picture: &creator.ProfilePicture})
		if reviewer := events[i].ReviewedBy; reviewer != nil {
			fields = append(fields, s3_client.AvatarField{UserID: reviewer.ID.String(), Picture: &reviewer.ProfilePicture})
		}
	}
	if err := s3_client.ResolveAvatars(ctx, s.avatars, fields); err != nil {
		slog.Warn("could not sign the profile pictures of the moderation backlog", "error", err)
	}
}
