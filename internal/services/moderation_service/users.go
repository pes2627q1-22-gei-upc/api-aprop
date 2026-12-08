package moderation_service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/moderation_repository"
	"api-aprop/internal/services/report_service"
)

// firebaseTimeout bounds the call to Firebase after a deactivation or a reactivation is committed.
const firebaseTimeout = 10 * time.Second

// AccountDisabler disables and enables the Firebase account of a user (firebase_client.AccountDisabler).
type AccountDisabler interface {
	DisableUser(ctx context.Context, uid string) error
	EnableUser(ctx context.Context, uid string) error
}

// WithAccountDisabler disables the Firebase account of the deactivated users, so they are signed out (US #42). Without
// it the API still rejects them (ResolveUserID), but they can keep their Firebase session.
func (s *ModerationService) WithAccountDisabler(accounts AccountDisabler) *ModerationService {
	s.accounts = accounts
	return s
}

func (s *ModerationService) ListUsers(ctx context.Context, filter moderation_model.UserFilter) (moderation_model.UserPage, error) {
	if filter.PageSize == 0 {
		filter.PageSize = DefaultPageSize
	}
	if filter.PageNum < 0 || filter.PageSize < 0 || filter.PageSize > MaxPageSize {
		return moderation_model.UserPage{}, fmt.Errorf("%w: pageNum must be at least 0 and pageSize between 1 and %d", ErrInvalidFilter, MaxPageSize)
	}
	filter.Query = strings.TrimSpace(filter.Query)
	if utf8.RuneCountInString(filter.Query) > MaxQueryLength {
		return moderation_model.UserPage{}, fmt.Errorf("%w: q must have at most %d characters", ErrInvalidFilter, MaxQueryLength)
	}
	if filter.AccountState != "" {
		state, ok := ParseAccountState(filter.AccountState)
		if !ok {
			return moderation_model.UserPage{}, fmt.Errorf("%w: state must be Active or Deactivated", ErrInvalidFilter)
		}
		filter.AccountState = state
	}
	users, total, err := s.repository.ListUsers(ctx, filter)
	if err != nil {
		return moderation_model.UserPage{}, err
	}
	if users == nil {
		users = []moderation_model.User{}
	}
	s.resolveUserAvatars(ctx, users)
	return moderation_model.UserPage{Total: total, PageNum: filter.PageNum, PageSize: filter.PageSize, Users: users}, nil
}

func (s *ModerationService) GetUser(ctx context.Context, id string) (moderation_model.UserDetail, error) {
	uid, err := parseUserID(id)
	if err != nil {
		return moderation_model.UserDetail{}, err
	}
	user, err := s.getUser(ctx, uid)
	if err != nil {
		return moderation_model.UserDetail{}, err
	}
	events, _, _, err := s.repository.ListUnofficialEvents(ctx, moderation_model.EventFilter{Creator: uid, PageSize: MaxPageSize})
	if err != nil {
		return moderation_model.UserDetail{}, fmt.Errorf("list the events of user %s: %w", id, err)
	}
	if events == nil {
		events = []moderation_model.UnofficialEvent{}
	}
	s.resolveAvatars(ctx, events)
	page, err := s.reports.ListReports(ctx, report_model.Filter{InvolvedUser: uid, PageSize: report_service.MaxPageSize})
	if err != nil {
		return moderation_model.UserDetail{}, fmt.Errorf("list the reports of user %s: %w", id, err)
	}
	return moderation_model.UserDetail{User: user, Events: events, Reports: page.Reports}, nil
}

func (s *ModerationService) DeactivateUser(ctx context.Context, admin admin_model.Admin, id, reason string) (moderation_model.Deactivation, error) {
	uid, err := parseUserID(id)
	if err != nil {
		return moderation_model.Deactivation{}, err
	}
	reason, err = normalizeReason(reason)
	if err != nil {
		return moderation_model.Deactivation{}, err
	}
	result, err := s.repository.DeactivateUser(ctx, uid, admin.ID, reason, func(target moderation_model.UserTarget) error {
		if err := checkCanDeactivate(admin, target); err != nil {
			return err
		}
		if target.AccountState == moderation_model.AccountDeactivated {
			return ErrUserDeactivated
		}
		return nil
	})
	if err != nil {
		return moderation_model.Deactivation{}, mapRepositoryError(err)
	}
	return s.deactivation(ctx, result)
}

func (s *ModerationService) ReactivateUser(ctx context.Context, admin admin_model.Admin, id string) (moderation_model.Reactivation, error) {
	uid, err := parseUserID(id)
	if err != nil {
		return moderation_model.Reactivation{}, err
	}
	result, err := s.repository.ReactivateUser(ctx, uid, admin.ID, func(target moderation_model.UserTarget) error {
		if target.ID == admin.ID {
			return ErrSelfModeration
		}
		if target.AccountState != moderation_model.AccountDeactivated {
			return ErrUserNotDeactivated
		}
		return nil
	})
	if err != nil {
		return moderation_model.Reactivation{}, mapRepositoryError(err)
	}
	synced := s.syncFirebase(ctx, result.FirebaseUID, false)
	user, err := s.getUser(ctx, uid)
	if err != nil {
		return moderation_model.Reactivation{}, err
	}
	return moderation_model.Reactivation{User: user, RestoredEvents: result.RestoredEvents, FirebaseSynced: synced}, nil
}

func (s *ModerationService) ResolveReport(ctx context.Context, admin admin_model.Admin, id int, decision, resolution string) (moderation_model.ReportResolution, error) {
	if id <= 0 {
		return moderation_model.ReportResolution{}, ErrReportNotFound
	}
	decision, ok := ParseDecision(decision)
	if !ok {
		return moderation_model.ReportResolution{}, fmt.Errorf("%w: decision must be accept or reject", ErrInvalidDecision)
	}
	resolution, err := normalizeReason(resolution)
	if err != nil {
		return moderation_model.ReportResolution{}, err
	}
	result, err := s.repository.ResolveReport(ctx, id, admin.ID, decision, resolution, func(target moderation_model.ReportTarget) error {
		return checkCanResolve(admin, target, decision)
	})
	if err != nil {
		return moderation_model.ReportResolution{}, mapRepositoryError(err)
	}

	var resolved moderation_model.ReportResolution
	if result.Deactivation != nil {
		deactivation, err := s.deactivation(ctx, *result.Deactivation)
		if err != nil {
			return moderation_model.ReportResolution{}, err
		}
		resolved.Deactivation = &deactivation
	}
	if result.Withdrawal != nil {
		event, err := s.getEvent(ctx, result.Withdrawal.EventID)
		if err != nil {
			return moderation_model.ReportResolution{}, err
		}
		resolved.Withdrawal = &moderation_model.Withdrawal{
			Event: event, ReportID: result.Withdrawal.ReportID, AcceptedCount: result.Withdrawal.AcceptedCount,
			NotifiedUsers: result.Withdrawal.NotifiedUsers,
		}
	}
	// Read after the deactivation or withdrawal so the report shows its final state
	if resolved.Report, err = s.reports.GetReport(ctx, id); err != nil {
		return moderation_model.ReportResolution{}, err
	}
	return resolved, nil
}

// ParseAccountState accepts an account state in any case ("deactivated") and returns its canonical name.
func ParseAccountState(value string) (string, bool) {
	for _, state := range []string{moderation_model.AccountActive, moderation_model.AccountDeactivated} {
		if strings.EqualFold(value, state) {
			return state, true
		}
	}
	return "", false
}

// ParseDecision accepts accept or reject in any case.
func ParseDecision(value string) (string, bool) {
	for _, decision := range []string{moderation_model.DecisionAccept, moderation_model.DecisionReject} {
		if strings.EqualFold(strings.TrimSpace(value), decision) {
			return decision, true
		}
	}
	return "", false
}

// checkCanDeactivate applies R14 (a moderator never deactivates themselves) and protects the other moderators.
func checkCanDeactivate(admin admin_model.Admin, target moderation_model.UserTarget) error {
	if target.ID == admin.ID {
		return ErrSelfModeration
	}
	if target.IsAdmin {
		return ErrTargetIsAdmin
	}
	return nil
}

// checkCanResolve applies R14 and R15 to a report: it is still pending, the moderator is not the reported user nor the
// creator of the reported event, and accepting it does not deactivate another moderator.
func checkCanResolve(admin admin_model.Admin, target moderation_model.ReportTarget, decision string) error {
	if target.State != report_model.StatePending {
		return ErrReportResolved
	}
	switch target.Type {
	case report_model.TypeUser:
		if target.ReportedUser.ID == admin.ID {
			return ErrOwnReport
		}
		if decision == moderation_model.DecisionAccept && target.ReportedUser.IsAdmin &&
			target.ReportedUser.AccountState != moderation_model.AccountDeactivated {
			return ErrTargetIsAdmin
		}
	case report_model.TypeEvent:
		if target.EventCreator == admin.ID {
			return ErrOwnReport
		}
	}
	return nil
}

// deactivation completes a committed deactivation: it disables the Firebase account and reads the user.
func (s *ModerationService) deactivation(ctx context.Context, result moderation_repository.DeactivateResult) (moderation_model.Deactivation, error) {
	synced := s.syncFirebase(ctx, result.FirebaseUID, true)
	user, err := s.getUser(ctx, result.UserID)
	if err != nil {
		return moderation_model.Deactivation{}, err
	}
	return moderation_model.Deactivation{
		User: user, ReportID: result.ReportID, AcceptedReports: result.AcceptedCount, WithdrawnEvents: result.WithdrawnEvents,
		NotifiedUsers: result.NotifiedUsers, FirebaseSynced: synced,
	}, nil
}

// syncFirebase disables or enables the Firebase account after the database change is committed. It only logs the
// errors: the database is the source of truth and ResolveUserID already rejects the deactivated users.
func (s *ModerationService) syncFirebase(ctx context.Context, firebaseUID string, disable bool) bool {
	if s.accounts == nil || firebaseUID == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), firebaseTimeout)
	defer cancel()
	var err error
	if disable {
		err = s.accounts.DisableUser(ctx, firebaseUID)
	} else {
		err = s.accounts.EnableUser(ctx, firebaseUID)
	}
	if err != nil {
		slog.Error("could not sync the firebase account of a moderated user", "disable", disable, "error", err)
		return false
	}
	return true
}

func (s *ModerationService) getUser(ctx context.Context, uid pgtype.UUID) (moderation_model.User, error) {
	user, err := s.repository.GetUser(ctx, uid)
	if err != nil {
		return moderation_model.User{}, mapRepositoryError(err)
	}
	users := []moderation_model.User{user}
	s.resolveUserAvatars(ctx, users)
	return users[0], nil
}

func parseUserID(id string) (pgtype.UUID, error) {
	uid, err := user_model.ParseID(id)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("%w: %w", ErrInvalidUserID, err)
	}
	return uid, nil
}

func (s *ModerationService) resolveUserAvatars(ctx context.Context, users []moderation_model.User) {
	fields := make([]s3_client.AvatarField, 0, 2*len(users))
	for i := range users {
		fields = append(fields, s3_client.AvatarField{UserID: users[i].ID.String(), Picture: &users[i].ProfilePicture})
		if by := users[i].DeactivatedBy; by != nil {
			fields = append(fields, s3_client.AvatarField{UserID: by.ID.String(), Picture: &by.ProfilePicture})
		}
	}
	if err := s3_client.ResolveAvatars(ctx, s.avatars, fields); err != nil {
		slog.Warn("could not sign the profile pictures of the moderated users", "error", err)
	}
}
