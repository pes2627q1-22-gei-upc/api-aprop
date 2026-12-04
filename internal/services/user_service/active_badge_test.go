package user_service_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/services/user_service"
	"api-aprop/internal/services/xp_service"
)

type fakeXPService struct {
	summaries map[string]xp_model.Summary
	err       error
	calls     int
	gotUserID string
}

var _ xp_service.Service = (*fakeXPService)(nil)

func (f *fakeXPService) GetUserXP(_ context.Context, userID string) (xp_model.Summary, error) {
	f.calls++
	f.gotUserID = userID
	if f.err != nil {
		return xp_model.Summary{}, f.err
	}
	return f.summaries[userID], nil
}

func (f *fakeXPService) ListXPGains(_ context.Context, _ string, _, _ int) (xp_model.Page, error) {
	return xp_model.Page{}, nil
}

func intPtr(v int) *int { return &v }

// setBadge sends PATCH /users/me {"active-badge": level} through the service and returns the resulting badge.
func setBadge(svc *user_service.UserService, requester string, level *int) (*int, error) {
	p, err := svc.UpdateProfile(context.Background(), requester, user_service.UpdateProfileInput{ActiveBadge: user_service.OptionalInt{Set: true, Value: level}})
	return p.ActiveBadge, err
}

func newActiveBadgeFixture(currentLevel int) (*mockUserRepo, *fakeXPService, *user_service.UserService) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Name:        "Alice",
		Level:       intPtr(currentLevel),
	}, true)
	xp := &fakeXPService{
		summaries: map[string]xp_model.Summary{
			testID(1).String(): {
				// Non-sequential level ids must not affect the badge check (DP-054).
				CurrentLevel: xp_model.Level{ID: 100 + currentLevel, Number: currentLevel},
			},
		},
	}
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil).WithXPService(xp)
	return repo, xp, svc
}

func TestSetActiveBadge_UnlockedLevelsSucceed(t *testing.T) {
	for _, requested := range []int{1, 2, 3} {
		repo, xp, svc := newActiveBadgeFixture(3)

		got, err := setBadge(svc, testID(1).String(), intPtr(requested))
		if err != nil {
			t.Fatalf("level %d: unexpected error: %v", requested, err)
		}
		if got == nil || *got != requested {
			t.Fatalf("level %d: got %v, want %d", requested, got, requested)
		}
		// one call validates the badge, one builds the returned profile
		if xp.calls != 2 || xp.gotUserID != testID(1).String() {
			t.Errorf("xp service calls=%d userID=%q", xp.calls, xp.gotUserID)
		}
		if repo.updateProfileBadgeCalls != 1 {
			t.Errorf("repo badge updates = %d, want 1", repo.updateProfileBadgeCalls)
		}
		if stored := repo.usersByID[testID(1)].ActiveBadge; stored == nil || *stored != requested {
			t.Errorf("persisted active badge = %v, want %d", stored, requested)
		}
	}
}

func TestSetActiveBadge_UsesPositionNumberNotLevelID(t *testing.T) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{ID: testID(1), Username: "alice"}, true)
	xp := &fakeXPService{
		summaries: map[string]xp_model.Summary{
			testID(1).String(): {CurrentLevel: xp_model.Level{ID: 11, Number: 2}},
		},
	}
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil).WithXPService(xp)

	if _, err := setBadge(svc, testID(1).String(), intPtr(3)); !errors.Is(err, user_service.ErrBadgeLocked) {
		t.Fatalf("level 3 with number 2 and id 11: err = %v, want ErrBadgeLocked", err)
	}
	got, err := setBadge(svc, testID(1).String(), intPtr(2))
	if err != nil || got == nil || *got != 2 {
		t.Fatalf("level 2: got %v err %v, want 2", got, err)
	}
}

func TestGetUserProfile_KeepsBadgeWhenLevelDrops(t *testing.T) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		ActiveBadge: intPtr(4),
		Settings:    1,
	}, true)
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil).WithXPService(&fakeXPService{
		summaries: map[string]xp_model.Summary{
			testID(1).String(): {CurrentLevel: xp_model.Level{ID: 9, Number: 2}},
		},
	})

	p, err := svc.GetUserProfile(context.Background(), "me", testID(1).String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Level != 2 || p.ActiveBadge == nil || *p.ActiveBadge != 4 {
		t.Fatalf("profile level=%d badge=%v, want level 2 and badge 4", p.Level, p.ActiveBadge)
	}
}

func TestSetActiveBadge_LockedLevelForbidden(t *testing.T) {
	tests := []struct {
		name         string
		currentLevel int
		requested    int
	}{
		{"level 1 requesting 2", 1, 2},
		{"level 3 requesting 4", 3, 4},
		{"level 3 requesting 5", 3, 5},
		{"level 0 requesting 1", 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, xp, svc := newActiveBadgeFixture(tt.currentLevel)

			got, err := setBadge(svc, testID(1).String(), intPtr(tt.requested))
			if !errors.Is(err, user_service.ErrBadgeLocked) {
				t.Fatalf("err = %v, want ErrBadgeLocked", err)
			}
			if got != nil {
				t.Errorf("got = %v, want nil", got)
			}
			if xp.calls != 1 {
				t.Errorf("xp calls = %d, want 1", xp.calls)
			}
			if repo.updateProfileBadgeCalls != 0 {
				t.Errorf("repo SetActiveBadge called %d times, want 0", repo.updateProfileBadgeCalls)
			}
		})
	}
}

func TestSetActiveBadge_ClearWithNil(t *testing.T) {
	repo, xp, svc := newActiveBadgeFixture(1)
	repo.usersByID[testID(1)].ActiveBadge = intPtr(1)

	got, err := setBadge(svc, testID(1).String(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("got = %v, want nil", *got)
	}
	if xp.calls != 1 { // only the returned profile; clearing needs no unlock check
		t.Errorf("clearing badge: xp calls = %d, want 1", xp.calls)
	}
	if repo.updateProfileBadgeCalls != 1 {
		t.Errorf("repo badge updates = %d, want 1", repo.updateProfileBadgeCalls)
	}
	if repo.usersByID[testID(1)].ActiveBadge != nil {
		t.Errorf("persisted active badge = %v, want nil", repo.usersByID[testID(1)].ActiveBadge)
	}
}

func TestSetActiveBadge_InvalidLevelRange(t *testing.T) {
	for _, bad := range []int{-5, 0, 6, 99} {
		repo, xp, svc := newActiveBadgeFixture(5)

		got, err := setBadge(svc, testID(1).String(), intPtr(bad))
		if !errors.Is(err, user_service.ErrInvalidInput) {
			t.Fatalf("level %d: err = %v, want ErrInvalidInput", bad, err)
		}
		if got != nil {
			t.Errorf("level %d: got = %v, want nil", bad, got)
		}
		if xp.calls != 0 || repo.updateProfileBadgeCalls != 0 {
			t.Errorf("level %d: xp=%d repo=%d, want 0", bad, xp.calls, repo.updateProfileBadgeCalls)
		}
	}
}

func TestSetActiveBadge_Errors(t *testing.T) {
	t.Run("unauthenticated requester", func(t *testing.T) {
		_, _, svc := newActiveBadgeFixture(3)
		if _, err := setBadge(svc, "", intPtr(1)); !errors.Is(err, user_service.ErrUnauthorized) {
			t.Fatalf("err = %v, want ErrUnauthorized", err)
		}
	})

	t.Run("user not found", func(t *testing.T) {
		_, _, svc := newActiveBadgeFixture(3)
		if _, err := setBadge(svc, "unknown", intPtr(1)); !errors.Is(err, user_service.ErrUserNotFound) {
			t.Fatalf("err = %v, want ErrUserNotFound", err)
		}
	})

	t.Run("xp service error propagates", func(t *testing.T) {
		repo, xp, svc := newActiveBadgeFixture(3)
		xp.err = errDatabase
		if _, err := setBadge(svc, testID(1).String(), intPtr(2)); !errors.Is(err, errDatabase) {
			t.Fatalf("err = %v, want errDatabase", err)
		}
		if repo.updateProfileBadgeCalls != 0 {
			t.Errorf("repo called %d times, want 0", repo.updateProfileBadgeCalls)
		}
	})

	t.Run("xp service not configured", func(t *testing.T) {
		repo := newMockUserRepo()
		repo.addUser(user_model.User{ID: testID(1), Username: "alice"}, true)
		svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)
		if _, err := setBadge(svc, testID(1).String(), intPtr(1)); err == nil {
			t.Fatal("expected error when xp service is nil")
		}
		// Clearing with nil still succeeds without xp service.
		if got, err := setBadge(svc, testID(1).String(), nil); err != nil || got != nil {
			t.Fatalf("clear without xp service: got=%v err=%v", got, err)
		}
	})
}

func TestGetUserProfile_IncludesActiveBadge(t *testing.T) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Name:        "Alice",
		ActiveBadge: intPtr(3),
	}, true)
	repo.addUser(user_model.User{
		ID:          testID(2),
		FirebaseUID: "fb-bob",
		Username:    "bob",
		Name:        "Bob",
		ActiveBadge: nil,
	}, true)
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	t.Run("own profile with active badge", func(t *testing.T) {
		p, err := svc.GetUserProfile(context.Background(), "me", testID(1).String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.ActiveBadge == nil || *p.ActiveBadge != 3 {
			t.Errorf("ActiveBadge = %v, want 3", p.ActiveBadge)
		}
	})

	t.Run("other profile with active badge", func(t *testing.T) {
		p, err := svc.GetUserProfile(context.Background(), testID(1).String(), testID(2).String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.ActiveBadge == nil || *p.ActiveBadge != 3 {
			t.Errorf("ActiveBadge = %v, want 3", p.ActiveBadge)
		}
	})

	t.Run("profile without active badge returns nil", func(t *testing.T) {
		p, err := svc.GetUserProfile(context.Background(), testID(2).String(), testID(1).String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.ActiveBadge != nil {
			t.Errorf("ActiveBadge = %v, want nil", *p.ActiveBadge)
		}
	})
}

func TestUpdateProfile_AbsentActiveBadgeKeepsIt(t *testing.T) {
	bio := "hi"
	repo, xp, svc := newActiveBadgeFixture(3)
	repo.usersByID[testID(1)].ActiveBadge = intPtr(2)

	p, err := svc.UpdateProfile(context.Background(), testID(1).String(), user_service.UpdateProfileInput{Biography: &bio})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ActiveBadge == nil || *p.ActiveBadge != 2 || repo.updateProfileBadgeCalls != 0 || xp.calls != 1 {
		t.Fatalf("badge=%v updates=%d xpCalls=%d, want badge kept, 0 updates", p.ActiveBadge, repo.updateProfileBadgeCalls, xp.calls)
	}
}

func TestOptionalInt_UnmarshalJSON(t *testing.T) {
	var in user_service.UpdateProfileInput
	for body, want := range map[string]struct {
		set bool
		val *int
	}{`{}`: {false, nil}, `{"active-badge":null}`: {true, nil}, `{"active-badge":3}`: {true, intPtr(3)}} {
		in = user_service.UpdateProfileInput{}
		if err := json.Unmarshal([]byte(body), &in); err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		if in.ActiveBadge.Set != want.set || (in.ActiveBadge.Value == nil) != (want.val == nil) || (want.val != nil && *in.ActiveBadge.Value != *want.val) {
			t.Fatalf("%s: got %+v", body, in.ActiveBadge)
		}
	}
	if err := json.Unmarshal([]byte(`{"active-badge":"x"}`), &in); err == nil {
		t.Fatal("expected error for non-integer badge")
	}
}
