package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/moderation_repository"
	"api-aprop/internal/repositories/postgres/sqlc"
)

// Moderation of the users from the admin webapp (US #338, #42) and resolution of the reports (US #44).

func (r *ModerationRepository) ListUsers(ctx context.Context, filter moderation_model.UserFilter) ([]moderation_model.User, int64, error) {
	pattern := pgtype.Text{}
	if filter.Query != "" {
		pattern = pgtype.Text{String: likeEscaper.Replace(filter.Query), Valid: true}
	}
	rows, err := r.queries.ListUsersForModeration(ctx, sqlc.ListUsersForModerationParams{
		AccountState: optionalText(filter.AccountState),
		Pattern:      pattern,
		OnlyReported: filter.OnlyReported,
		PageSize:     int32(filter.PageSize),
		PageOffset:   int32(filter.PageNum * filter.PageSize),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list users for moderation: %w", err)
	}
	total, err := r.queries.CountUsersForModeration(ctx, sqlc.CountUsersForModerationParams{
		AccountState: optionalText(filter.AccountState),
		Pattern:      pattern,
		OnlyReported: filter.OnlyReported,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count users for moderation: %w", err)
	}
	users := make([]moderation_model.User, len(rows))
	for i, row := range rows {
		users[i] = toModerationUser(row)
	}
	return users, total, nil
}

func (r *ModerationRepository) GetUser(ctx context.Context, id pgtype.UUID) (moderation_model.User, error) {
	rows, err := r.queries.ListUsersForModeration(ctx, sqlc.ListUsersForModerationParams{ID: id, PageSize: 1})
	if err != nil {
		return moderation_model.User{}, fmt.Errorf("get user %s: %w", id.String(), err)
	}
	if len(rows) == 0 {
		return moderation_model.User{}, fmt.Errorf("user %s: %w", id.String(), moderation_repository.ErrUserNotFound)
	}
	return toModerationUser(rows[0]), nil
}

func (r *ModerationRepository) DeactivateUser(ctx context.Context, id, admin pgtype.UUID, reason string, check moderation_repository.UserCheckFunc) (moderation_repository.DeactivateResult, error) {
	var result moderation_repository.DeactivateResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		target, err := lockUser(ctx, q, id)
		if err != nil {
			return err
		}
		if check != nil {
			if err := check(target); err != nil {
				return err
			}
		}
		result, err = deactivateUserTx(ctx, q, target, admin, reason, 0)
		return err
	})
	if err != nil {
		return moderation_repository.DeactivateResult{}, err
	}
	return result, nil
}

func (r *ModerationRepository) ReactivateUser(ctx context.Context, id, admin pgtype.UUID, check moderation_repository.UserCheckFunc) (moderation_repository.ReactivateResult, error) {
	var result moderation_repository.ReactivateResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		target, err := lockUser(ctx, q, id)
		if err != nil {
			return err
		}
		if check != nil {
			if err := check(target); err != nil {
				return err
			}
		}
		if err := q.ReactivateUser(ctx, id); err != nil {
			return fmt.Errorf("reactivate user %s: %w", id.String(), err)
		}
		restored, err := q.RestoreEventsOfReactivatedUser(ctx, id)
		if err != nil {
			return fmt.Errorf("restore the events of user %s: %w", id.String(), err)
		}
		result = moderation_repository.ReactivateResult{RestoredEvents: restored, FirebaseUID: target.FirebaseUID}
		return nil
	})
	if err != nil {
		return moderation_repository.ReactivateResult{}, err
	}
	return result, nil
}

func (r *ModerationRepository) ResolveReport(ctx context.Context, id int, admin pgtype.UUID, decision, resolution string, check moderation_repository.ReportCheckFunc) (moderation_repository.ResolveResult, error) {
	var result moderation_repository.ResolveResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		reported, err := q.GetReportTarget(ctx, int32(id))
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("report %d: %w", id, moderation_repository.ErrReportNotFound)
		}
		if err != nil {
			return fmt.Errorf("get the target of report %d: %w", id, err)
		}

		// The target first, then the report: the same order as DeactivateUser and WithdrawEvent
		var target moderation_model.ReportTarget
		switch reported.Type {
		case report_model.TypeUser:
			if target.ReportedUser, err = lockUser(ctx, q, reported.Reporteduser); err != nil {
				return err
			}
		case report_model.TypeEvent:
			event, err := q.LockUnofficialEventForReview(ctx, reported.Reportedevent.Int32)
			if err != nil {
				return fmt.Errorf("lock event %d of report %d: %w", reported.Reportedevent.Int32, id, err)
			}
			target.EventState = event.State
		}
		locked, err := q.LockReportForResolution(ctx, int32(id))
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("report %d: %w", id, moderation_repository.ErrReportNotFound)
		}
		if err != nil {
			return fmt.Errorf("lock report %d: %w", id, err)
		}
		target.Type, target.State, target.EventCreator = locked.Type, locked.State, locked.EventCreator
		if check != nil {
			if err := check(target); err != nil {
				return err
			}
		}

		state := report_model.StateRejected
		if decision == moderation_model.DecisionAccept {
			state = report_model.StateAccepted
		}
		if err := q.ResolveReport(ctx, sqlc.ResolveReportParams{State: state, Admin: admin, Resolution: resolution, ID: int32(id)}); err != nil {
			return fmt.Errorf("resolve report %d: %w", id, err)
		}
		if state != report_model.StateAccepted {
			return nil
		}
		switch {
		case target.Type == report_model.TypeUser && target.ReportedUser.AccountState != moderation_model.AccountDeactivated:
			deactivation, err := deactivateUserTx(ctx, q, target.ReportedUser, admin, resolution, id)
			if err != nil {
				return err
			}
			result.Deactivation = &deactivation
		case target.Type == report_model.TypeEvent && target.EventState != event_model.UnofficialStateWithdrawn:
			withdrawal, err := withdrawEventTx(ctx, q, int(reported.Reportedevent.Int32), admin, resolution, id)
			if err != nil {
				return err
			}
			result.Withdrawal = &withdrawal
		case target.Type == report_model.TypeEvent:
			// Already withdrawn: if it was by the deactivation of its creator, it must not come back on a reactivation
			if _, err := q.ConfirmWithdrawalByDeactivation(ctx, sqlc.ConfirmWithdrawalByDeactivationParams{
				Admin: admin, EventID: reported.Reportedevent.Int32,
			}); err != nil {
				return fmt.Errorf("confirm the withdrawal of event %d: %w", reported.Reportedevent.Int32, err)
			}
		}
		return nil
	})
	if err != nil {
		return moderation_repository.ResolveResult{}, err
	}
	return result, nil
}

// deactivateUserTx deactivates a locked user, accepting the pending reports about them (R6, R15), and withdraws their
// unofficial events (R7), notifying the users signed up to the ones that were active. The deactivation is justified by
// reportID, the accepted report being resolved, or by an ex officio report when reportID is 0.
func deactivateUserTx(ctx context.Context, q *sqlc.Queries, user moderation_model.UserTarget, admin pgtype.UUID, reason string, reportID int) (moderation_repository.DeactivateResult, error) {
	result := moderation_repository.DeactivateResult{UserID: user.ID, ReportID: reportID, FirebaseUID: user.FirebaseUID}
	resolution := "Compte desactivat: " + reason
	if reportID == 0 {
		exOfficio, err := q.CreateExOfficioUserReport(ctx, sqlc.CreateExOfficioUserReportParams{
			Admin: admin, UserID: user.ID, Reason: reason, Resolution: resolution,
		})
		if err != nil {
			return result, fmt.Errorf("create ex officio report of user %s: %w", user.ID.String(), err)
		}
		result.ReportID = int(exOfficio)
	}
	var err error
	if result.AcceptedCount, err = q.AcceptPendingUserReports(ctx, sqlc.AcceptPendingUserReportsParams{
		Admin: admin, UserID: user.ID, Resolution: resolution,
	}); err != nil {
		return result, fmt.Errorf("accept the reports of user %s: %w", user.ID.String(), err)
	}
	if err := q.DeactivateUser(ctx, sqlc.DeactivateUserParams{Admin: admin, Reason: reason, ID: user.ID}); err != nil {
		return result, fmt.Errorf("deactivate user %s: %w", user.ID.String(), err)
	}
	withdrawn, err := q.WithdrawEventsOfDeactivatedUser(ctx, sqlc.WithdrawEventsOfDeactivatedUserParams{Admin: admin, UserID: user.ID})
	if err != nil {
		return result, fmt.Errorf("withdraw the events of user %s: %w", user.ID.String(), err)
	}
	result.WithdrawnEvents = len(withdrawn)
	for _, event := range withdrawn {
		// A cancelled event was already notified as cancelled
		if event.PreviousState != event_model.UnofficialStateActive {
			continue
		}
		notified, err := q.CreateWithdrawalNotifications(ctx, event.ID)
		if err != nil {
			return result, fmt.Errorf("notify the withdrawal of event %d: %w", event.ID, err)
		}
		result.NotifiedUsers += notified
	}
	return result, nil
}

// lockUser locks a user until the end of the transaction.
func lockUser(ctx context.Context, q *sqlc.Queries, id pgtype.UUID) (moderation_model.UserTarget, error) {
	row, err := q.LockUserForModeration(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return moderation_model.UserTarget{}, fmt.Errorf("user %s: %w", id.String(), moderation_repository.ErrUserNotFound)
	}
	if err != nil {
		return moderation_model.UserTarget{}, fmt.Errorf("lock user %s: %w", id.String(), err)
	}
	return moderation_model.UserTarget{ID: id, FirebaseUID: row.Firebaseuid, AccountState: row.AccountState, IsAdmin: row.Isadmin}, nil
}

func toModerationUser(row sqlc.ListUsersForModerationRow) moderation_model.User {
	user := moderation_model.User{
		UserSummary: user_model.UserSummary{
			ID: row.ID, Username: row.Username, Name: row.Name.String, ProfilePicture: row.Profilepicture.String,
		},
		Email:            row.Email.String,
		AccountState:     row.AccountState,
		IsAdmin:          row.Isadmin,
		DateRegistered:   row.Dateregistered.Time,
		PendingReports:   int(row.PendingReports),
		AcceptedReports:  int(row.AcceptedReports),
		UnofficialEvents: int(row.UnofficialEvents),
		DeactivatedBy:    userSummary(row.Deactivatedby, row.DeactivatorUsername, row.DeactivatorName, row.DeactivatorPicture),
		DeactivatedAt:    optionalTime(row.Deactivatedat),
	}
	if row.Deactivationreason.Valid {
		reason := row.Deactivationreason.String
		user.DeactivationReason = &reason
	}
	return user
}
