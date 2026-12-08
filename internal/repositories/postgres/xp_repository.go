package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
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

func createLevelNotification(
    ctx context.Context,
    tx pgx.Tx,
    uid pgtype.UUID,
    levelID int32,
) error {
    sp, err := tx.Begin(ctx)
    if err != nil {
        return fmt.Errorf("create notification savepoint: %w", err)
    }

    committed := false
    defer func() {
        if !committed {
            _ = sp.Rollback(ctx)
        }
    }()

    q := sqlc.New(sp)

    levels, err := q.ListLevelsByXP(ctx)
    if err != nil {
        return err
    }

    idx := slices.IndexFunc(levels, func(r sqlc.Level) bool {
        return r.ID == levelID
    })
    if idx == -1 {
        return fmt.Errorf("level %d not found", levelID)
    }

    nottype, err := q.GetNotificationTypeByName(ctx, "Nivell")
    if err != nil {
        return err
    }

    user, err := q.GetUserByUUID(ctx, uid)
    if err != nil {
        return err
    }

    settingsrow, err := q.GetSettings(ctx, user.Settings)
    if err != nil {
        return err
    }

    enabled := slices.IndexFunc(settingsrow, func(s sqlc.GetSettingsRow) bool {
        return s.Notificationtype == nottype
    }) != -1

    if enabled {
        _, err = q.CreateNotification(ctx, sqlc.CreateNotificationParams{
            Userid: uid,
            Type:   int32(nottype),
            Text:   fmt.Sprintf(`Has assolit el nivell "%s". Enhorabona!`, levels[idx].Name),
        })
        if err != nil {
            return err
        }
    }

    if err := sp.Commit(ctx); err != nil {
        return fmt.Errorf("commit notification savepoint: %w", err)
    }

    committed = true
    return nil
}

// awardXPTx writes a gain and updates the denormalized XP/level values within the caller's transaction.
func awardXPTx(ctx context.Context, tx pgx.Tx, uid pgtype.UUID, award xp_model.Award, date time.Time) (bool, error) {
	if err := award.Validate(); err != nil {
		return false, err
	}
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
	total, err := q.SumUserXP(ctx, uid)
	if err != nil {
		return false, fmt.Errorf("sum XP gains: %w", err)
	}
	oldlevelID, err := q.GetLevelIDForXP(ctx, total)
	if err != nil {
		return false, fmt.Errorf("resolve XP level: %w", err)
	}

	points, err := q.InsertXPGain(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("insert XP gain: %w", err)
	}
	total += points
	levelID, err := q.GetLevelIDForXP(ctx, total)
	if err != nil {
		return false, fmt.Errorf("resolve XP level: %w", err)
	}

	if err := q.UpsertUserLevel(ctx, sqlc.UpsertUserLevelParams{UserID: uid, LevelID: levelID}); err != nil {
		return false, fmt.Errorf("update user level: %w", err)
	}
	if err := q.UpdateUserXPAndLevel(ctx, sqlc.UpdateUserXPAndLevelParams{Experience: total, LevelID: levelID, UserID: uid}); err != nil {
		return false, fmt.Errorf("update user XP: %w", err)
	}

	if levelID != oldlevelID {
		_ = createLevelNotification(ctx, tx, uid, int32(levelID))
	}
	return true, nil
}

func (r *XPRepository) GetSummary(ctx context.Context, userID string) (xp_model.Summary, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return xp_model.Summary{}, err
	}
	// users.experience is the materialized total kept by awardXPTx; it is not recomputed from xp_gains here.
	total, err := r.queries.GetUserExperience(ctx, uid)
	if err != nil {
		return xp_model.Summary{}, fmt.Errorf("get user experience: %w", err)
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
