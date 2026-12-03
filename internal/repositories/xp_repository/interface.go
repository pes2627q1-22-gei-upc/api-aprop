package xp_repository

import (
	"context"
	"time"

	"api-aprop/internal/models/xp_model"
)

type Repository interface {
	Award(ctx context.Context, userID, action string, points int, at time.Time) (bool, error)
	GetSummary(ctx context.Context, userID string) (xp_model.Summary, error)
	List(ctx context.Context, userID string, limit, offset int) ([]xp_model.Gain, int, error)
}
