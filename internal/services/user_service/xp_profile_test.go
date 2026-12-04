package user_service_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/services/user_service"
)

type fakeXP struct {
	summary xp_model.Summary
	err     error
	gotUser string
}

func (f *fakeXP) AwardXP(context.Context, string, string, int) (bool, error) {
	return false, nil
}
func (f *fakeXP) GetUserXP(_ context.Context, userID string) (xp_model.Summary, error) {
	f.gotUser = userID
	return f.summary, f.err
}
func (f *fakeXP) ListXPGains(context.Context, string, int, int) (xp_model.Page, error) {
	return xp_model.Page{}, nil
}

func TestGetUserProfile_NoXPRowsAreLevelOne(t *testing.T) {
	repo := newMockUserRepo()
	storedLevel := 4
	alice := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Experience:  500,
		Level:       &storedLevel,
		Settings:    1,
	}
	bob := user_model.User{
		ID:          testID(2),
		FirebaseUID: "fb-bob",
		Username:    "bob",
		Experience:  80,
		Settings:    1,
	}
	repo.addUser(alice, true)
	repo.addUser(bob, true)
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	for _, tc := range []struct{ target, requester string }{
		{"me", "fb-alice"},
		{"bob", "fb-alice"},
	} {
		profile, err := svc.GetUserProfile(context.Background(), tc.target, tc.requester)
		if err != nil {
			t.Fatalf("%s: %v", tc.target, err)
		}
		if profile.Experience != 0 || profile.Level != 1 || profile.LevelName != "Curiós/a" || profile.CurrentLevelExperience != 0 {
			t.Fatalf("%s profile = %+v, want level 1 and 0 XP", tc.target, profile)
		}
		if profile.NextLevelExperience == nil || *profile.NextLevelExperience != 100 {
			t.Fatalf("%s next = %v, want 100", tc.target, profile.NextLevelExperience)
		}
		if len(profile.Badges) != 5 || !profile.Badges[0].Unlocked || profile.Badges[1].Unlocked {
			t.Fatalf("%s badges = %+v", tc.target, profile.Badges)
		}
	}
}

func TestGetUserProfile_XPFromService(t *testing.T) {
	repo := newMockUserRepo()
	storedLevel := 1
	alice := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Email:       "alice@example.com",
		Experience:  9,
		Level:       &storedLevel,
		Settings:    1,
	}
	bob := user_model.User{
		ID:          testID(2),
		FirebaseUID: "fb-bob",
		Username:    "bob",
		Experience:  1,
		Settings:    1,
	}
	repo.addUser(alice, true)
	repo.addUser(bob, true)
	xp := &fakeXP{summary: xp_model.CalculateLevel(340, nil)}
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil).WithXPService(xp)

	mine, err := svc.GetUserProfile(context.Background(), "me", "fb-alice")
	if err != nil {
		t.Fatal(err)
	}
	if xp.gotUser != alice.ID.String() {
		t.Fatalf("xp user = %q, want %q", xp.gotUser, alice.ID.String())
	}
	if mine.Experience != 340 || mine.Level != 3 || mine.LevelName != "Aventurer/a cultural" || mine.CurrentLevelExperience != 340 {
		t.Fatalf("own profile XP = %+v", mine)
	}
	if mine.NextLevelExperience == nil || *mine.NextLevelExperience != 500 {
		t.Fatalf("next = %v, want 500", mine.NextLevelExperience)
	}
	if len(mine.Badges) != 5 || !mine.Badges[2].Unlocked || mine.Badges[3].Unlocked || mine.Badges[2].RequiredExperience != 340 {
		t.Fatalf("badges = %+v", mine.Badges)
	}
	if mine.Email != "alice@example.com" {
		t.Fatalf("email = %q", mine.Email)
	}

	xp.summary = xp_model.CalculateLevel(400, nil)
	between, err := svc.GetUserProfile(context.Background(), "bob", "fb-alice")
	if err != nil {
		t.Fatal(err)
	}
	if xp.gotUser != bob.ID.String() {
		t.Fatalf("xp user = %q, want %q", xp.gotUser, bob.ID.String())
	}
	if between.Experience != 400 || between.Level != 3 || between.CurrentLevelExperience != 340 || between.NextLevelExperience == nil || *between.NextLevelExperience != 500 {
		t.Fatalf("400 XP profile = %+v", between)
	}
	if between.Email != "" {
		t.Fatalf("other profile leaked email %q", between.Email)
	}

	xp.summary = xp_model.CalculateLevel(0, nil)
	zero, err := svc.GetUserProfile(context.Background(), "bob", "")
	if err != nil {
		t.Fatal(err)
	}
	if zero.Experience != 0 || zero.Level != 1 || zero.LevelName != "Curiós/a" || len(zero.Badges) != 5 || !zero.Badges[0].Unlocked {
		t.Fatalf("zero XP profile = %+v", zero)
	}

	xp.summary = xp_model.CalculateLevel(1000, nil)
	maxed, err := svc.GetUserProfile(context.Background(), bob.ID.String(), "")
	if err != nil {
		t.Fatal(err)
	}
	if maxed.Level != 5 || maxed.LevelName != "Ambaixador/a cultural" || maxed.Experience != 1000 || maxed.CurrentLevelExperience != 1000 || maxed.NextLevelExperience != nil {
		t.Fatalf("max profile = %+v", maxed)
	}
	for _, badge := range maxed.Badges {
		if !badge.Unlocked {
			t.Fatalf("badge %+v locked at max level", badge)
		}
	}
}

func TestGetUserProfile_PositionLevelNumberIgnoresDBIDs(t *testing.T) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice", Settings: 1}, true)
	levels := []xp_model.Level{
		{ID: 7, Name: "Curiós/a", XPRequired: 0},
		{ID: 8, Name: "Explorador/a", XPRequired: 100},
		{ID: 9, Name: "Aventurer/a cultural", XPRequired: 340},
		{ID: 10, Name: "Descobridor/a cultural", XPRequired: 500},
		{ID: 11, Name: "Ambaixador/a cultural", XPRequired: 1000},
	}
	var svc = user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil).
		WithXPService(&fakeXP{summary: xp_model.CalculateLevel(340, levels)})

	profile, err := svc.GetUserProfile(context.Background(), "me", "fb-alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile.Level != 3 || profile.LevelName != "Aventurer/a cultural" || profile.Experience != 340 {
		t.Fatalf("profile XP = %+v, want level 3", profile)
	}
	if len(profile.Badges) != 5 {
		t.Fatalf("badges = %d, want 5", len(profile.Badges))
	}
	for i, badge := range profile.Badges {
		if badge.Level != i+1 {
			t.Fatalf("badge[%d].Level = %d, want %d", i, badge.Level, i+1)
		}
	}
}

func TestGetUserProfile_XPErrorFallsBackToLevelOne(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	repo := newMockUserRepo()
	repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice", Settings: 1}, true)
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil).WithXPService(&fakeXP{err: errDatabase})

	profile, err := svc.GetUserProfile(context.Background(), "me", "fb-alice")
	if err != nil {
		t.Fatalf("expected fallback profile without error, got %v", err)
	}
	if profile.Username != "alice" || profile.Experience != 0 || profile.Level != 1 || profile.LevelName != "Curiós/a" || profile.CurrentLevelExperience != 0 {
		t.Fatalf("fallback profile = %+v, want alice at level 1 and 0 XP", profile)
	}
	if profile.NextLevelExperience == nil || *profile.NextLevelExperience != 100 {
		t.Fatalf("next = %v, want 100", profile.NextLevelExperience)
	}
	if len(profile.Badges) != 5 || !profile.Badges[0].Unlocked || profile.Badges[1].Unlocked {
		t.Fatalf("badges = %+v", profile.Badges)
	}
	if !strings.Contains(logs.String(), "WARN") {
		t.Fatalf("expected WARN log on XP lookup failure, got %q", logs.String())
	}
}
