package xp_service

import (
	"context"

	"api-aprop/internal/models/xp_model"
)

type Service interface {
	AwardXP(ctx context.Context, userID, action string, points int) (bool, error)
	GetUserXP(ctx context.Context, userID string) (xp_model.Summary, error)
	ListXPGains(ctx context.Context, userID string, pageNum, pageSize int) (xp_model.Page, error)
}
