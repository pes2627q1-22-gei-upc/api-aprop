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
		if len(got.Badges) != len(levels) {
			t.Fatalf("XP %d badges = %d, want %d", tc.xp, len(got.Badges), len(levels))
		}
	}
}

func TestCalculateLevel_ProfileContract(t *testing.T) {
	got := CalculateLevel(340, nil)
	if got.TotalXP != 340 || got.CurrentLevel.ID != 3 || got.CurrentLevel.Name != "Aventurer/a cultural" || got.CurrentLevel.XPRequired != 340 {
		t.Fatalf("summary = %#v", got)
	}
	if got.NextLevelThreshold == nil || *got.NextLevelThreshold != 500 {
		t.Fatalf("next = %v, want 500", got.NextLevelThreshold)
	}
	wantUnlocked := []bool{true, true, true, false, false}
	wantRequired := []int{0, 100, 340, 500, 1000}
	if len(got.Badges) != 5 {
		t.Fatalf("badges = %d, want 5", len(got.Badges))
	}
	for i, badge := range got.Badges {
		if badge.Level != i+1 || badge.RequiredExperience != wantRequired[i] || badge.Unlocked != wantUnlocked[i] {
			t.Fatalf("badge %d = %#v", i+1, badge)
		}
	}

	zero := CalculateLevel(0, nil)
	if zero.CurrentLevel.ID != 1 || zero.CurrentLevel.Name != "Curiós/a" || zero.CurrentLevel.XPRequired != 0 || zero.TotalXP != 0 {
		t.Fatalf("zero XP = %#v", zero)
	}
	if zero.NextLevelThreshold == nil || *zero.NextLevelThreshold != 100 || !zero.Badges[0].Unlocked || zero.Badges[1].Unlocked {
		t.Fatalf("zero XP badges = %#v", zero)
	}

	maxed := CalculateLevel(1000, ProvisionalLevels())
	if maxed.NextLevelThreshold != nil || maxed.CurrentLevel.ID != 5 || maxed.CurrentLevel.XPRequired != 1000 {
		t.Fatalf("max level = %#v", maxed)
	}
	for _, badge := range maxed.Badges {
		if !badge.Unlocked {
			t.Fatalf("badge %#v locked at max level", badge)
		}
	}

	mid := CalculateLevel(400, ProvisionalLevels())
	if mid.TotalXP != 400 || mid.CurrentLevel.Number != 3 || mid.CurrentLevel.XPRequired != 340 || mid.NextLevelThreshold == nil || *mid.NextLevelThreshold != 500 {
		t.Fatalf("400 XP = %#v", mid)
	}
}

func TestCalculateLevel_NonSequentialIDsUsePositionNumbers(t *testing.T) {
	// Deliberately unsorted with non-1..5 DB identity IDs (7..11).
	levels := []Level{
		{ID: 11, Name: "Ambaixador/a cultural", XPRequired: 1000},
		{ID: 7, Name: "Curiós/a", XPRequired: 0},
		{ID: 9, Name: "Aventurer/a cultural", XPRequired: 340},
		{ID: 8, Name: "Explorador/a", XPRequired: 100},
		{ID: 10, Name: "Descobridor/a cultural", XPRequired: 500},
	}

	for _, tc := range []struct {
		xp     int
		number int
		id     int
	}{
		{0, 1, 7},
		{99, 1, 7},
		{100, 2, 8},
		{340, 3, 9},
		{500, 4, 10},
		{1000, 5, 11},
	} {
		got := CalculateLevel(tc.xp, levels)
		if got.CurrentLevel.Number != tc.number || got.CurrentLevel.ID != tc.id {
			t.Fatalf("XP %d: current = %#v, want number=%d id=%d", tc.xp, got.CurrentLevel, tc.number, tc.id)
		}
		if len(got.Badges) != 5 {
			t.Fatalf("XP %d: badges = %d, want 5", tc.xp, len(got.Badges))
		}
		for i, badge := range got.Badges {
			if badge.Level != i+1 {
				t.Fatalf("XP %d: badge[%d].Level = %d, want %d", tc.xp, i, badge.Level, i+1)
			}
		}
	}
}

func TestAwardValidate(t *testing.T) {
	if err := (Award{Action: "event_rated", Points: 20}).Validate(); err != nil {
		t.Fatalf("valid award rejected: %v", err)
	}
	for _, a := range []Award{{Action: "event_rated", Points: 0}, {Action: "event_rated", Points: -1}, {Action: " ", Points: 10}} {
		if a.Validate() == nil {
			t.Fatalf("Award %+v accepted", a)
		}
	}
}

func TestAwardValidate(t *testing.T) {
	if err := (Award{Action: "event_rated", Points: 20}).Validate(); err != nil {
		t.Fatalf("valid award rejected: %v", err)
	}
	for _, a := range []Award{{Action: "event_rated", Points: 0}, {Action: "event_rated", Points: -1}, {Action: " ", Points: 10}} {
		if a.Validate() == nil {
			t.Fatalf("Award %+v accepted", a)
		}
	}
}
