// Package report_service makes the reports (Denúncia) of users and unofficial events (US #41, Taiga #173) and lists them
// for the moderators of the admin webapp (US #44, Taiga #177).
package report_service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/report_repository"
)

// TODO(DP-056): reason length and page sizes proposed by the backend, pending the frontend and the admin webapp.
const (
	MaxReasonLength = 1000
	DefaultPageSize = 20
	MaxPageSize     = 50
)

type ReportService struct {
	repository report_repository.Repository
	avatars    s3_client.AvatarSigner
}

var _ Service = (*ReportService)(nil)

func NewReportService(repository report_repository.Repository) *ReportService {
	return &ReportService{repository: repository}
}

// WithAvatarSigner signs the profile pictures of the users in the reports (#247).
func (s *ReportService) WithAvatarSigner(avatars s3_client.AvatarSigner) *ReportService {
	s.avatars = avatars
	return s
}

func (s *ReportService) ReportUser(ctx context.Context, reporterID, reportedUserID, reason string) (report_model.Report, error) {
	reporter, err := user_model.ParseID(reporterID)
	if err != nil {
		return report_model.Report{}, fmt.Errorf("%w: %w", ErrInvalidUserID, err)
	}
	reported, err := user_model.ParseID(reportedUserID)
	if err != nil {
		return report_model.Report{}, fmt.Errorf("%w: %w", ErrInvalidUserID, err)
	}
	reason, err = normalizeReason(reason)
	if err != nil {
		return report_model.Report{}, err
	}
	// R14: nobody reports themselves
	if reporter == reported {
		return report_model.Report{}, ErrSelfReport
	}
	exists, err := s.repository.UserExists(ctx, reported)
	if err != nil {
		return report_model.Report{}, err
	}
	if !exists {
		return report_model.Report{}, ErrUserNotFound
	}

	id, err := s.repository.CreateUserReport(ctx, reporter, reported, reason)
	if err != nil {
		return report_model.Report{}, mapRepositoryError(err)
	}
	return s.GetReport(ctx, id)
}

func (s *ReportService) ReportEvent(ctx context.Context, reporterID string, eventID int, reason string) (report_model.Report, error) {
	reporter, err := user_model.ParseID(reporterID)
	if err != nil {
		return report_model.Report{}, fmt.Errorf("%w: %w", ErrInvalidUserID, err)
	}
	if eventID <= 0 {
		return report_model.Report{}, ErrInvalidEventID
	}
	reason, err = normalizeReason(reason)
	if err != nil {
		return report_model.Report{}, err
	}

	event, err := s.repository.GetReportableEvent(ctx, eventID)
	if err != nil {
		return report_model.Report{}, mapRepositoryError(err)
	}
	// Official (Generalitat) and external (Talaia) events are not unofficial: they cannot be reported
	if !event.IsUnofficial {
		return report_model.Report{}, ErrNotReportable
	}
	// R14: nobody reports an unofficial event they created
	if event.Creator == reporter {
		return report_model.Report{}, ErrOwnEvent
	}
	if event.State == event_model.UnofficialStateWithdrawn {
		return report_model.Report{}, fmt.Errorf("%w: the event is already withdrawn", ErrNotReportable)
	}

	id, err := s.repository.CreateEventReport(ctx, reporter, eventID, reason)
	if err != nil {
		return report_model.Report{}, mapRepositoryError(err)
	}
	return s.GetReport(ctx, id)
}

func (s *ReportService) ListReports(ctx context.Context, filter report_model.Filter) (report_model.Page, error) {
	if filter.PageSize == 0 {
		filter.PageSize = DefaultPageSize
	}
	if filter.PageNum < 0 || filter.PageSize < 0 || filter.PageSize > MaxPageSize {
		return report_model.Page{}, fmt.Errorf("%w: pageNum must be at least 0 and pageSize between 1 and %d", ErrInvalidFilter, MaxPageSize)
	}
	if err := validateFilter(filter); err != nil {
		return report_model.Page{}, err
	}

	reports, total, err := s.repository.ListReports(ctx, filter)
	if err != nil {
		return report_model.Page{}, err
	}
	if reports == nil {
		reports = []report_model.Report{}
	}
	s.resolveAvatars(ctx, reports)
	return report_model.Page{Total: total, PageNum: filter.PageNum, PageSize: filter.PageSize, Reports: reports}, nil
}

func (s *ReportService) GetReport(ctx context.Context, id int) (report_model.Report, error) {
	if id <= 0 {
		return report_model.Report{}, ErrReportNotFound
	}
	report, err := s.repository.GetReport(ctx, id)
	if err != nil {
		return report_model.Report{}, mapRepositoryError(err)
	}
	reports := []report_model.Report{report}
	s.resolveAvatars(ctx, reports)
	return reports[0], nil
}

// ParseState accepts a state of report in any case ("pending", "Pending") and returns its canonical name.
func ParseState(value string) (string, bool) {
	for _, state := range []string{report_model.StatePending, report_model.StateAccepted, report_model.StateRejected} {
		if strings.EqualFold(value, state) {
			return state, true
		}
	}
	return "", false
}

// ParseType accepts a type of report in any case ("user", "Event") and returns its canonical name.
func ParseType(value string) (string, bool) {
	for _, reportType := range []string{report_model.TypeUser, report_model.TypeEvent} {
		if strings.EqualFold(value, reportType) {
			return reportType, true
		}
	}
	return "", false
}

func validateFilter(filter report_model.Filter) error {
	if filter.State != "" {
		if _, ok := ParseState(filter.State); !ok {
			return fmt.Errorf("%w: state must be Pending, Accepted or Rejected", ErrInvalidFilter)
		}
	}
	if filter.Type != "" {
		if _, ok := ParseType(filter.Type); !ok {
			return fmt.Errorf("%w: type must be User or Event", ErrInvalidFilter)
		}
	}
	if filter.EventID < 0 {
		return fmt.Errorf("%w: invalid event id", ErrInvalidFilter)
	}
	return nil
}

// normalizeReason trims the reason (motiu) and checks that it is not empty nor too long.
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
	case errors.Is(err, report_repository.ErrAlreadyReported):
		return fmt.Errorf("%w: %w", ErrAlreadyReported, err)
	case errors.Is(err, report_repository.ErrUserNotFound):
		return fmt.Errorf("%w: %w", ErrUserNotFound, err)
	case errors.Is(err, report_repository.ErrEventNotFound):
		return fmt.Errorf("%w: %w", ErrEventNotFound, err)
	case errors.Is(err, report_repository.ErrReportNotFound):
		return fmt.Errorf("%w: %w", ErrReportNotFound, err)
	default:
		return err
	}
}

// resolveAvatars signs the profile pictures of every user in the reports with a single request.
func (s *ReportService) resolveAvatars(ctx context.Context, reports []report_model.Report) {
	var fields []s3_client.AvatarField
	add := func(user *user_model.UserSummary) {
		if user != nil {
			fields = append(fields, s3_client.AvatarField{UserID: user.ID.String(), Picture: &user.ProfilePicture})
		}
	}
	for i := range reports {
		report := &reports[i]
		add(report.Reporter)
		add(report.ResolvedBy)
		if report.ReportedUser != nil {
			add(&report.ReportedUser.UserSummary)
		}
		if report.ReportedEvent != nil {
			add(report.ReportedEvent.Creator)
		}
	}
	if err := s3_client.ResolveAvatars(ctx, s.avatars, fields); err != nil {
		slog.Warn("could not sign the profile pictures of the reports", "error", err)
	}
}
