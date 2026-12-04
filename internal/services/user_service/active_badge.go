package user_service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

const (
	minBadgeLevel = 1
	maxBadgeLevel = 5
)

// OptionalInt tells an absent JSON field (Set=false) from an explicit null (Set=true, Value=nil), which clears it.
type OptionalInt struct {
	Set   bool
	Value *int
}

func (o *OptionalInt) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Value = nil
		return nil
	}
	var v int
	if err := json.Unmarshal(b, &v); err != nil {
		return fmt.Errorf("must be an integer between %d and %d or null", minBadgeLevel, maxBadgeLevel)
	}
	o.Value = &v
	return nil
}

// validateActiveBadge checks a requested active badge (US #67, Taiga #217): nil clears it; otherwise it must be in 1..5
// and unlocked by the user's position-based level (CurrentLevel.Number), not levels.id.
// DP-054 (resolta): ActiveBadge stores that position number. Levels never drop because XP is never removed, so a selected badge stays valid.
func (s *userService) validateActiveBadge(ctx context.Context, userID string, level *int) error {
	if level == nil {
		return nil
	}
	if *level < minBadgeLevel || *level > maxBadgeLevel {
		return fmt.Errorf("%w: active-badge must be between %d and %d", ErrInvalidInput, minBadgeLevel, maxBadgeLevel)
	}
	if s.xp == nil {
		return fmt.Errorf("set active badge: xp service is not configured")
	}
	summary, err := s.xp.GetUserXP(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user xp: %w", err)
	}
	if current := summary.CurrentLevel.Number; current < *level {
		return fmt.Errorf("%w: level %d requires unlocking (current level %d)", ErrBadgeLocked, *level, current)
	}
	return nil
}
