package xp_repository

import (
	"context"

	"api-aprop/internal/models/xp_model"
)

type Repository interface {
	GetSummary(ctx context.Context, userID string) (xp_model.Summary, error)
	List(ctx context.Context, userID string, limit, offset int) ([]xp_model.Gain, int, error)
}
