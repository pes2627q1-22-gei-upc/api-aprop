package xp_service

import (
	"context"
	"errors"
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

	PublicActionInterestTest  = "interest-test"
	PublicActionAttendance    = "attendance"
	PublicActionRating        = "rating"
	PublicActionEventCreation = "event-creation"
	PublicActionOther         = "other"
)

var ErrInvalidPagination = errors.New("invalid pagination")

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
	if pageNum < 0 || pageSize < 1 || pageSize > MaxPageSize || pageNum > math.MaxInt32/pageSize {
		return xp_model.Page{}, fmt.Errorf("%w: pageNum must be at least 0 and pageSize between 1 and %d", ErrInvalidPagination, MaxPageSize)
	}
	gains, total, err := s.repo.List(ctx, uid, pageSize, pageNum*pageSize)
	if err != nil {
		return xp_model.Page{}, err
	}
	mapped := make([]xp_model.Gain, len(gains))
	for i, gain := range gains {
		gain.Action = publicAction(gain.Action)
		mapped[i] = gain
	}
	return xp_model.Page{Gains: mapped, PageNum: pageNum, PageSize: pageSize, Total: total}, nil
}

// publicAction maps stored xp_gains.action keys to public API enum values without exposing entity IDs.
func publicAction(stored string) string {
	key, _, _ := strings.Cut(strings.TrimSpace(stored), ":")
	switch key {
	case "interest_test_completed":
		return PublicActionInterestTest
	case "attendance_confirmed":
		return PublicActionAttendance
	case "event_rated":
		return PublicActionRating
	case "event_created":
		return PublicActionEventCreation
	default:
		return PublicActionOther
	}
}
