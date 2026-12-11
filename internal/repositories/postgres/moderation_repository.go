package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/moderation_repository"
	"api-aprop/internal/repositories/postgres/sqlc"
)

// ModerationRepository stores the moderation of the unofficial events from the admin webapp (US #335, #43).
type ModerationRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ moderation_repository.Repository = (*ModerationRepository)(nil)

func NewModerationRepository(pool *pgxpool.Pool) *ModerationRepository {
	return &ModerationRepository{pool: pool, queries: sqlc.New(pool)}
}

func (r *ModerationRepository) ListUnofficialEvents(ctx context.Context, filter moderation_model.EventFilter) ([]moderation_model.UnofficialEvent, int64, int64, error) {
	pattern := pgtype.Text{}
	if filter.Query != "" {
		pattern = pgtype.Text{String: likeEscaper.Replace(filter.Query), Valid: true}
	}
	imageScanned := pgtype.Bool{}
	if filter.ImageScanned != nil {
		imageScanned = pgtype.Bool{Bool: *filter.ImageScanned, Valid: true}
	}
	rows, err := r.queries.ListUnofficialEventsForReview(ctx, sqlc.ListUnofficialEventsForReviewParams{
		ReviewStatus: optionalText(filter.ReviewStatus),
		Pattern:      pattern,
		OnlyFlagged:  filter.OnlyFlagged,
		ImageScanned: imageScanned,
		Creator:      filter.Creator,
		PageSize:     int32(filter.PageSize),
		PageOffset:   int32(filter.PageNum * filter.PageSize),
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("list unofficial events for review: %w", err)
	}
	total, err := r.queries.CountUnofficialEventsForReview(ctx, sqlc.CountUnofficialEventsForReviewParams{
		ReviewStatus: optionalText(filter.ReviewStatus),
		Pattern:      pattern,
		OnlyFlagged:  filter.OnlyFlagged,
		ImageScanned: imageScanned,
		Creator:      filter.Creator,
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("count unofficial events for review: %w", err)
	}
	pending, err := r.queries.CountPendingReviews(ctx)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("count pending reviews: %w", err)
	}
	events := make([]moderation_model.UnofficialEvent, len(rows))
	for i, row := range rows {
		events[i] = toModerationEvent(row)
	}
	return events, total, pending, nil
}

func (r *ModerationRepository) GetUnofficialEvent(ctx context.Context, id int) (moderation_model.UnofficialEvent, error) {
	rows, err := r.queries.ListUnofficialEventsForReview(ctx, sqlc.ListUnofficialEventsForReviewParams{ID: optionalInt(id), PageSize: 1})
	if err != nil {
		return moderation_model.UnofficialEvent{}, fmt.Errorf("get unofficial event %d: %w", id, err)
	}
	if len(rows) == 0 {
		return moderation_model.UnofficialEvent{}, r.missingUnofficialEvent(ctx, r.queries, id)
	}
	return toModerationEvent(rows[0]), nil
}

func (r *ModerationRepository) ApproveEvent(ctx context.Context, id int, admin pgtype.UUID, check moderation_repository.CheckFunc) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		if err := r.lockAndCheck(ctx, q, id, check); err != nil {
			return err
		}
		if err := q.ApproveUnofficialEvent(ctx, sqlc.ApproveUnofficialEventParams{ID: int32(id), Admin: admin}); err != nil {
			return fmt.Errorf("approve event %d: %w", id, err)
		}
		return nil
	})
}

func (r *ModerationRepository) WithdrawEvent(ctx context.Context, id int, admin pgtype.UUID, reason string, check moderation_repository.CheckFunc) (moderation_repository.WithdrawResult, error) {
	var result moderation_repository.WithdrawResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		if err := r.lockAndCheck(ctx, q, id, check); err != nil {
			return err
		}
		var err error
		result, err = withdrawEventTx(ctx, q, id, admin, reason, 0)
		return err
	})
	if err != nil {
		return moderation_repository.WithdrawResult{}, err
	}
	return result, nil
}

// withdrawEventTx withdraws a locked unofficial event, accepting the pending reports about it (R7, R15), and notifies
// the users signed up to it and its creator. The withdrawal is justified by reportID, the accepted report being
// resolved, or by an ex officio report when reportID is 0.
func withdrawEventTx(ctx context.Context, q *sqlc.Queries, id int, admin pgtype.UUID, reason string, reportID int) (moderation_repository.WithdrawResult, error) {
	result := moderation_repository.WithdrawResult{EventID: id, ReportID: reportID}
	resolution := "Esdeveniment retirat: " + reason
	var err error
	if reportID == 0 {
		exOfficio, err := q.CreateExOfficioEventReport(ctx, sqlc.CreateExOfficioEventReportParams{
			Admin: admin, EventID: int32(id), Reason: reason, Resolution: resolution,
		})
		if err != nil {
			return result, fmt.Errorf("create ex officio report of event %d: %w", id, err)
		}
		result.ReportID = int(exOfficio)
	}
	if result.AcceptedCount, err = q.AcceptPendingEventReports(ctx, sqlc.AcceptPendingEventReportsParams{
		Admin: admin, EventID: int32(id), Resolution: resolution,
	}); err != nil {
		return result, fmt.Errorf("accept the reports of event %d: %w", id, err)
	}
	if err := q.WithdrawUnofficialEvent(ctx, sqlc.WithdrawUnofficialEventParams{ID: int32(id), Admin: admin}); err != nil {
		return result, fmt.Errorf("withdraw event %d: %w", id, err)
	}
	if result.NotifiedUsers, err = q.CreateWithdrawalNotifications(ctx, int32(id)); err != nil {
		return result, fmt.Errorf("notify the withdrawal of event %d: %w", id, err)
	}
	if err := q.CreateWithdrawalCreatorNotification(ctx, sqlc.CreateWithdrawalCreatorNotificationParams{EventID: int32(id), Reason: reason}); err != nil {
		return result, fmt.Errorf("notify the creator of event %d: %w", id, err)
	}
	return result, nil
}

// lockAndCheck locks the unofficial event until the end of the transaction and runs the moderation rules on it.
func (r *ModerationRepository) lockAndCheck(ctx context.Context, q *sqlc.Queries, id int, check moderation_repository.CheckFunc) error {
	row, err := q.LockUnofficialEventForReview(ctx, int32(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return r.missingUnofficialEvent(ctx, q, id)
	}
	if err != nil {
		return fmt.Errorf("lock event %d: %w", id, err)
	}
	if check == nil {
		return nil
	}
	return check(moderation_model.ReviewTarget{Creator: row.Creator, State: row.State, ReviewStatus: row.Reviewstatus})
}

// missingUnofficialEvent tells apart an event that does not exist from an official or external one.
func (r *ModerationRepository) missingUnofficialEvent(ctx context.Context, q *sqlc.Queries, id int) error {
	exists, err := q.EventExists(ctx, int32(id))
	if err != nil {
		return fmt.Errorf("check event %d: %w", id, err)
	}
	if exists {
		return fmt.Errorf("event %d: %w", id, moderation_repository.ErrNotUnofficial)
	}
	return fmt.Errorf("event %d: %w", id, moderation_repository.ErrEventNotFound)
}

func toModerationEvent(row sqlc.ListUnofficialEventsForReviewRow) moderation_model.UnofficialEvent {
	event := moderation_model.UnofficialEvent{
		ID:           int(row.ID),
		Title:        row.Title,
		Description:  row.Description,
		Images:       row.Images,
		Place:        row.Place,
		Municipality: event_model.NormalizeMunicipality(row.Municipality),
		Address:      row.Address,
		StartDate:    row.Startdate.Time,
		DateCreated:  row.Datecreated.Time,
		State:        row.State,
		ReviewStatus: row.Reviewstatus,
		ReviewedBy:   userSummary(row.Reviewedby, row.ReviewerUsername, row.ReviewerName, row.ReviewerPicture),
		Creator: moderation_model.Creator{
			UserSummary: user_model.UserSummary{
				ID: row.Creator, Username: row.CreatorUsername, Name: row.CreatorName.String, ProfilePicture: row.CreatorPicture.String,
			},
			Email:        row.CreatorEmail.String,
			AccountState: row.CreatorAccountState,
		},
		PendingReports:          int(row.PendingReports),
		WithdrawnByDeactivation: row.Withdrawnbydeactivation,
		ContentAlerts: moderation_model.ContentAlerts{
			TextWarning:       row.Textwarning,
			TextWarningReason: row.Textwarningreason.String,
			TextRiskScore:     optionalScore(row.Textriskscore),
			TextCheckedAt:     optionalTime(row.Textcheckedat),
			ImageScanned:      row.Imagescanned,
			ImageWarning:      row.Imagewarning,
			ImageWarningLabel: row.Imagewarninglabel.String,
			ImageRiskScore:    optionalScore(row.Imageriskscore),
			ImageScannedAt:    optionalTime(row.Imagescannedat),
		},
	}
	if row.Enddate.Valid {
		end := row.Enddate.Time
		event.EndDate = &end
	}
	event.ReviewedAt = optionalTime(row.Reviewedat)
	return event
}

func (r *ModerationRepository) SetTextModeration(ctx context.Context, id int, result moderation_model.TextModeration) error {
	if err := r.queries.SetTextModeration(ctx, sqlc.SetTextModerationParams{
		Warning: result.Warning,
		Reason:  optionalText(result.Reason),
		Score:   pgtype.Float4{Float32: result.Score, Valid: true},
		ID:      int32(id),
	}); err != nil {
		return fmt.Errorf("set text moderation of event %d: %w", id, err)
	}
	return nil
}

func (r *ModerationRepository) ListUncheckedTexts(ctx context.Context, limit int) ([]moderation_model.EventText, error) {
	rows, err := r.queries.ListUncheckedTexts(ctx, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("list unchecked texts: %w", err)
	}
	texts := make([]moderation_model.EventText, len(rows))
	for i, row := range rows {
		texts[i] = moderation_model.EventText{ID: int(row.ID), Title: row.Title, Description: row.Description}
	}
	return texts, nil
}

func (r *ModerationRepository) SetImageModeration(ctx context.Context, id int, admin pgtype.UUID, image string, result moderation_model.ImageModeration, check moderation_repository.CheckFunc) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		if err := r.lockAndCheck(ctx, q, id, check); err != nil {
			return err
		}
		changed, err := q.SetImageModeration(ctx, sqlc.SetImageModerationParams{
			Warning: result.Warning,
			Label:   optionalText(result.Label),
			Score:   pgtype.Float4{Float32: result.Score, Valid: true},
			Admin:   admin,
			ID:      int32(id),
			Image:   image,
		})
		if err != nil {
			return fmt.Errorf("set image moderation of event %d: %w", id, err)
		}
		if changed == 0 {
			return fmt.Errorf("event %d: %w", id, moderation_repository.ErrImageChanged)
		}
		return nil
	})
}

func optionalScore(score pgtype.Float4) *float32 {
	if !score.Valid {
		return nil
	}
	value := score.Float32
	return &value
}

func optionalTime(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	value := t.Time
	return &value
}
