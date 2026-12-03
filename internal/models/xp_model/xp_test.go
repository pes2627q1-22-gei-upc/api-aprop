package xp_model

import "testing"

func TestCalculateLevel(t *testing.T) {
	levels := []Level{
		{ID: 1, Name: "curious", XPRequired: 0},
		{ID: 2, Name: "explorer", XPRequired: 100},
		{ID: 3, Name: "adventurer", XPRequired: 340},
		{ID: 4, Name: "discoverer", XPRequired: 500},
		{ID: 5, Name: "ambassador", XPRequired: 1000},
	}
	for _, tc := range []struct{ xp, id, next int }{
		{0, 1, 100}, {99, 1, 100}, {100, 2, 340}, {339, 2, 340},
		{340, 3, 500}, {1000, 5, 0},
	} {
		got := CalculateLevel(tc.xp, levels)
		if got.TotalXP != tc.xp || got.CurrentLevel.ID != tc.id {
			t.Fatalf("XP %d level = %#v", tc.xp, got)
		}
		if tc.next == 0 && got.NextLevelThreshold != nil {
			t.Fatalf("XP %d next = %v, want nil", tc.xp, *got.NextLevelThreshold)
		}
		if tc.next != 0 && (got.NextLevelThreshold == nil || *got.NextLevelThreshold != tc.next) {
			t.Fatalf("XP %d next = %v, want %d", tc.xp, got.NextLevelThreshold, tc.next)
		}
	}
}
