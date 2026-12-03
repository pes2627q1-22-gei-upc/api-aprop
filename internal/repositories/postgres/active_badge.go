package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/repositories/postgres/sqlc"
	"api-aprop/internal/repositories/user_repository"
)

func (r *UserRepository) GetActiveBadge(ctx context.Context, uid pgtype.UUID) (*int, error) {
	badge, err := r.queries.GetUserActiveBadge(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get active badge for %s: %w", uid, err)
	}
	if !badge.Valid {
		return nil, nil
	}
	lvl := int(badge.Int32)
	return &lvl, nil
}

func (r *UserRepository) SetActiveBadge(ctx context.Context, id pgtype.UUID, level *int) error {
	var badge pgtype.Int4
	if level != nil {
		badge = pgtype.Int4{Int32: int32(*level), Valid: true}
	}
	rows, err := r.queries.SetUserActiveBadge(ctx, sqlc.SetUserActiveBadgeParams{
		ActiveBadge: badge,
		ID:          id,
	})
	if err != nil {
		return fmt.Errorf("set active badge for %s: %w", id, err)
	}
	if rows == 0 {
		return user_repository.ErrUserNotFound
	}
	return nil
}
