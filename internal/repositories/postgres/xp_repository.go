package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/repositories/postgres/sqlc"
	"api-aprop/internal/repositories/xp_repository"
)

// XPRepository stores XP gains in Postgres using the sqlc generated queries.
type XPRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ xp_repository.Repository = (*XPRepository)(nil)

func NewXPRepository(pool *pgxpool.Pool) *XPRepository {
	return &XPRepository{pool: pool, queries: sqlc.New(pool)}
}

func (r *XPRepository) Award(ctx context.Context, userID, action string, points int, at time.Time) (bool, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return false, err
	}
	awarded := false
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var err error
		awarded, err = awardXPTx(ctx, tx, uid, xp_model.Award{Action: action, Points: points}, at)
		return err
	})
	if err != nil {
		return false, err
	}
	return awarded, nil
}

// awardXPTx writes a gain and updates the denormalized XP/level values within the caller's transaction.
func awardXPTx(ctx context.Context, tx pgx.Tx, uid pgtype.UUID, award xp_model.Award, date time.Time) (bool, error) {
	q := sqlc.New(tx)
	if err := q.LockUserXP(ctx, uid.String()); err != nil {
		return false, fmt.Errorf("lock user XP: %w", err)
	}
	params := sqlc.InsertXPGainParams{
		UserID:   uid,
		Action:   award.Action,
		GainDate: pgtype.Date{Time: time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC), Valid: true},
		Points:   int32(award.Points),
	}
	if award.EntityID != nil {
		params.EntityID = pgtype.Int4{Int32: int32(*award.EntityID), Valid: true}
	}
	_, err := q.InsertXPGain(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("insert XP gain: %w", err)
	}
	total, err := q.SumUserXP(ctx, uid)
	if err != nil {
		return false, fmt.Errorf("sum XP gains: %w", err)
	}
	levelID, err := q.GetLevelIDForXP(ctx, total)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := q.UpdateUserXP(ctx, sqlc.UpdateUserXPParams{Experience: total, UserID: uid}); err != nil {
			return false, fmt.Errorf("update user XP: %w", err)
		}
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("resolve XP level: %w", err)
	}
	if err := q.UpsertUserLevel(ctx, sqlc.UpsertUserLevelParams{UserID: uid, LevelID: levelID}); err != nil {
		return false, fmt.Errorf("update user level: %w", err)
	}
	if err := q.UpdateUserXPAndLevel(ctx, sqlc.UpdateUserXPAndLevelParams{Experience: total, LevelID: levelID, UserID: uid}); err != nil {
		return false, fmt.Errorf("update user XP: %w", err)
	}
	return true, nil
}

func (r *XPRepository) GetSummary(ctx context.Context, userID string) (xp_model.Summary, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return xp_model.Summary{}, err
	}
	total, err := r.queries.SumUserXP(ctx, uid)
	if err != nil {
		return xp_model.Summary{}, fmt.Errorf("sum user XP: %w", err)
	}
	rows, err := r.queries.ListLevelsByXP(ctx)
	if err != nil {
		return xp_model.Summary{}, fmt.Errorf("get user XP: %w", err)
	}
	levels := make([]xp_model.Level, 0, len(rows))
	for _, row := range rows {
		levels = append(levels, xp_model.Level{ID: int(row.ID), Name: row.Name, XPRequired: int(row.Experiencerequired)})
	}
	return xp_model.CalculateLevel(int(total), levels), nil
}

func (r *XPRepository) List(ctx context.Context, userID string, limit, offset int) ([]xp_model.Gain, int, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountUserXPGains(ctx, uid)
	if err != nil {
		return nil, 0, fmt.Errorf("count XP gains: %w", err)
	}
	rows, err := r.queries.ListUserXPGains(ctx, sqlc.ListUserXPGainsParams{UserID: uid, PageLimit: int32(limit), PageOffset: int32(offset)})
	if err != nil {
		return nil, 0, fmt.Errorf("list XP gains: %w", err)
	}
	out := make([]xp_model.Gain, 0, len(rows))
	for _, row := range rows {
		out = append(out, xp_model.Gain{ID: row.ID, Action: row.Action, Points: int(row.Points), Date: row.Date.Time})
	}
	return out, int(total), nil
}
