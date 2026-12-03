package xp_service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/repositories/xp_repository"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type XPService struct {
	repo     xp_repository.Repository
	now      func() time.Time
	location *time.Location
}

var _ Service = (*XPService)(nil)

func New(repo xp_repository.Repository, locations ...*time.Location) *XPService {
	location := time.Local
	if len(locations) > 0 && locations[0] != nil {
		location = locations[0]
	} else if madrid, err := time.LoadLocation("Europe/Madrid"); err == nil {
		location = madrid
	}
	return &XPService{repo: repo, now: time.Now, location: location}
}

func (s *XPService) AwardXP(ctx context.Context, userID, action string, points int) (bool, error) {
	uid, err := user_model.NormalizeID(userID)
	if err != nil {
		return false, err
	}
	action = strings.TrimSpace(action)
	if action == "" {
		return false, fmt.Errorf("award XP: action must not be empty")
	}
	if points <= 0 {
		return false, fmt.Errorf("award XP: points must be positive")
	}
	return s.repo.Award(ctx, uid, action, points, s.now().In(s.location))
}

func (s *XPService) GetUserXP(ctx context.Context, userID string) (xp_model.Summary, error) {
	uid, err := user_model.NormalizeID(userID)
	if err != nil {
		return xp_model.Summary{}, err
	}
	return s.repo.GetSummary(ctx, uid)
}

func (s *XPService) ListXPGains(ctx context.Context, userID string, pageNum, pageSize int) (xp_model.Page, error) {
	uid, err := user_model.NormalizeID(userID)
	if err != nil {
		return xp_model.Page{}, err
	}
	if pageSize == 0 {
		pageSize = DefaultPageSize
	}
	if pageNum < 0 || pageSize < 1 || pageSize > MaxPageSize || pageNum > math.MaxInt/pageSize {
		return xp_model.Page{}, fmt.Errorf("list XP gains: invalid pagination")
	}
	gains, total, err := s.repo.List(ctx, uid, pageSize, pageNum*pageSize)
	if err != nil {
		return xp_model.Page{}, err
	}
	if gains == nil {
		gains = []xp_model.Gain{}
	}
	return xp_model.Page{Gains: gains, PageNum: pageNum, PageSize: pageSize, Total: total}, nil
}
