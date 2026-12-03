package user_service

import (
	"context"
	"errors"
	"fmt"

	"api-aprop/internal/repositories/user_repository"
)

const (
	minBadgeLevel = 1
	maxBadgeLevel = 5
)

// SetActiveBadge updates the active profile badge of the authenticated user (US #67, Taiga #217).
// Passing nil clears the active badge. Non-nil levels must be in 1..5 and unlocked by the user's
// position-based level (CurrentLevel.Number), not levels.id.
// DP-054 (resolta): ActiveBadge stores that position number. Levels never drop because XP is never removed, so a selected badge stays valid.
func (s *userService) SetActiveBadge(ctx context.Context, requesterID string, level *int) (*int, error) {
	if requesterID == "" {
		return nil, ErrUnauthorized
	}
	if level != nil && (*level < minBadgeLevel || *level > maxBadgeLevel) {
		return nil, fmt.Errorf("%w: level must be between %d and %d", ErrInvalidInput, minBadgeLevel, maxBadgeLevel)
	}

	user, err := s.findUser(ctx, requesterID)
	if err != nil {
		return nil, err
	}

	if level != nil {
		if s.xp == nil {
			return nil, fmt.Errorf("set active badge: xp service is not configured")
		}
		summary, err := s.xp.GetUserXP(ctx, user.ID.String())
		if err != nil {
			return nil, fmt.Errorf("get user xp: %w", err)
		}
		current := summary.CurrentLevel.Number
		if current < *level {
			return nil, fmt.Errorf("%w: level %d requires unlocking (current level %d)", ErrBadgeLocked, *level, current)
		}
	}

	if err := s.userRepo.SetActiveBadge(ctx, user.ID, level); err != nil {
		if errors.Is(err, user_repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	selected, err := s.userRepo.GetActiveBadge(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return selected, nil
}
