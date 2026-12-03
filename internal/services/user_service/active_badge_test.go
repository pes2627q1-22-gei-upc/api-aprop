package user_service_test

import (
	"context"
	"errors"
	"testing"

	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/repositories/user_repository"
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

func (f *fakeXPService) AwardXP(_ context.Context, _, _ string, _ int) (bool, error) {
	return false, nil
}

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

		got, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(requested))
		if err != nil {
			t.Fatalf("level %d: unexpected error: %v", requested, err)
		}
		if got == nil || *got != requested {
			t.Fatalf("level %d: got %v, want %d", requested, got, requested)
		}
		if xp.calls != 1 || xp.gotUserID != testID(1).String() {
			t.Errorf("xp service calls=%d userID=%q", xp.calls, xp.gotUserID)
		}
		if repo.setActiveBadgeCalls != 1 || repo.gotActiveBadgeID != testID(1) || repo.gotActiveBadgeLevel == nil || *repo.gotActiveBadgeLevel != requested {
			t.Errorf("repo got calls=%d id=%v level=%v", repo.setActiveBadgeCalls, repo.gotActiveBadgeID, repo.gotActiveBadgeLevel)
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

	if _, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(3)); !errors.Is(err, user_service.ErrBadgeLocked) {
		t.Fatalf("level 3 with number 2 and id 11: err = %v, want ErrBadgeLocked", err)
	}
	got, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(2))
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

			got, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(tt.requested))
			if !errors.Is(err, user_service.ErrBadgeLocked) {
				t.Fatalf("err = %v, want ErrBadgeLocked", err)
			}
			if got != nil {
				t.Errorf("got = %v, want nil", got)
			}
			if xp.calls != 1 {
				t.Errorf("xp calls = %d, want 1", xp.calls)
			}
			if repo.setActiveBadgeCalls != 0 {
				t.Errorf("repo SetActiveBadge called %d times, want 0", repo.setActiveBadgeCalls)
			}
		})
	}
}

func TestSetActiveBadge_ClearWithNil(t *testing.T) {
	repo, xp, svc := newActiveBadgeFixture(1)
	repo.usersByID[testID(1)].ActiveBadge = intPtr(1)

	got, err := svc.SetActiveBadge(context.Background(), testID(1).String(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("got = %v, want nil", *got)
	}
	if xp.calls != 0 {
		t.Errorf("clearing badge should not query xp service, got %d calls", xp.calls)
	}
	if repo.setActiveBadgeCalls != 1 || repo.gotActiveBadgeLevel != nil {
		t.Errorf("repo calls=%d level=%v, want 1 and nil", repo.setActiveBadgeCalls, repo.gotActiveBadgeLevel)
	}
	if repo.usersByID[testID(1)].ActiveBadge != nil {
		t.Errorf("persisted active badge = %v, want nil", repo.usersByID[testID(1)].ActiveBadge)
	}
}

func TestSetActiveBadge_InvalidLevelRange(t *testing.T) {
	for _, bad := range []int{-5, 0, 6, 99} {
		repo, xp, svc := newActiveBadgeFixture(5)

		got, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(bad))
		if !errors.Is(err, user_service.ErrInvalidInput) {
			t.Fatalf("level %d: err = %v, want ErrInvalidInput", bad, err)
		}
		if got != nil {
			t.Errorf("level %d: got = %v, want nil", bad, got)
		}
		if xp.calls != 0 || repo.setActiveBadgeCalls != 0 {
			t.Errorf("level %d: xp=%d repo=%d, want 0", bad, xp.calls, repo.setActiveBadgeCalls)
		}
	}
}

func TestSetActiveBadge_Errors(t *testing.T) {
	t.Run("unauthenticated requester", func(t *testing.T) {
		_, _, svc := newActiveBadgeFixture(3)
		if _, err := svc.SetActiveBadge(context.Background(), "", intPtr(1)); !errors.Is(err, user_service.ErrUnauthorized) {
			t.Fatalf("err = %v, want ErrUnauthorized", err)
		}
	})

	t.Run("user not found", func(t *testing.T) {
		_, _, svc := newActiveBadgeFixture(3)
		if _, err := svc.SetActiveBadge(context.Background(), "unknown", intPtr(1)); !errors.Is(err, user_service.ErrUserNotFound) {
			t.Fatalf("err = %v, want ErrUserNotFound", err)
		}
	})

	t.Run("xp service error propagates", func(t *testing.T) {
		repo, xp, svc := newActiveBadgeFixture(3)
		xp.err = errDatabase
		if _, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(2)); !errors.Is(err, errDatabase) {
			t.Fatalf("err = %v, want errDatabase", err)
		}
		if repo.setActiveBadgeCalls != 0 {
			t.Errorf("repo called %d times, want 0", repo.setActiveBadgeCalls)
		}
	})

	t.Run("xp service not configured", func(t *testing.T) {
		repo := newMockUserRepo()
		repo.addUser(user_model.User{ID: testID(1), Username: "alice"}, true)
		svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)
		if _, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(1)); err == nil {
			t.Fatal("expected error when xp service is nil")
		}
		// Clearing with nil still succeeds without xp service.
		if got, err := svc.SetActiveBadge(context.Background(), testID(1).String(), nil); err != nil || got != nil {
			t.Fatalf("clear without xp service: got=%v err=%v", got, err)
		}
	})

	t.Run("repo user not found maps to ErrUserNotFound", func(t *testing.T) {
		repo, _, svc := newActiveBadgeFixture(3)
		repo.setActiveBadgeErr = user_repository.ErrUserNotFound
		if _, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(2)); !errors.Is(err, user_service.ErrUserNotFound) {
			t.Fatalf("err = %v, want ErrUserNotFound", err)
		}
	})

	t.Run("repo database error propagates", func(t *testing.T) {
		repo, _, svc := newActiveBadgeFixture(3)
		repo.setActiveBadgeErr = errDatabase
		if _, err := svc.SetActiveBadge(context.Background(), testID(1).String(), intPtr(2)); !errors.Is(err, errDatabase) {
			t.Fatalf("err = %v, want errDatabase", err)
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
