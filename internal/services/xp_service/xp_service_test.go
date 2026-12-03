package xp_service

import (
	"context"
	"errors"
	"testing"
	"time"

	"api-aprop/internal/models/xp_model"
)

const testUserID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"

type fakeRepository struct {
	awarded bool
	err     error
	user    string
	action  string
	points  int
	at      time.Time
	summary xp_model.Summary
	gains   []xp_model.Gain
	total   int
	limit   int
	offset  int
}

func (f *fakeRepository) Award(_ context.Context, user, action string, points int, at time.Time) (bool, error) {
	f.user, f.action, f.points, f.at = user, action, points, at
	return f.awarded, f.err
}
func (f *fakeRepository) GetSummary(_ context.Context, _ string) (xp_model.Summary, error) {
	return f.summary, f.err
}
func (f *fakeRepository) List(_ context.Context, _ string, limit, offset int) ([]xp_model.Gain, int, error) {
	f.limit, f.offset = limit, offset
	return f.gains, f.total, f.err
}

func TestR9_PositiveXP(t *testing.T) {
	repo := &fakeRepository{}
	svc := New(repo)
	for _, points := range []int{0, -1} {
		if _, err := svc.AwardXP(context.Background(), testUserID, "event_rated:1", points); err == nil {
			t.Fatalf("AwardXP(%d) returned no error", points)
		}
	}
	if repo.action != "" {
		t.Fatal("repository called for invalid points")
	}
}

func TestAwardXPNormalizesAndPersists(t *testing.T) {
	repo := &fakeRepository{awarded: true}
	location := time.FixedZone("test-app-zone", 2*60*60)
	svc := New(repo, location)
	svc.now = func() time.Time { return time.Date(2026, 12, 2, 1, 0, 0, 0, time.FixedZone("test", 3600)) }
	awarded, err := svc.AwardXP(context.Background(), testUserID, " attendance ", 20)
	if err != nil || !awarded {
		t.Fatalf("AwardXP() = %v, %v", awarded, err)
	}
	if repo.user != testUserID || repo.action != "attendance" || repo.points != 20 || repo.at.Location() != location {
		t.Fatalf("unexpected persisted award: %#v", repo)
	}
}

func TestListXPGainsPagination(t *testing.T) {
	repo := &fakeRepository{gains: []xp_model.Gain{{Points: 10}}, total: 3}
	svc := New(repo)
	page, err := svc.ListXPGains(context.Background(), testUserID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if repo.limit != 2 || repo.offset != 2 || page.Total != 3 || page.PageNum != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	if _, err := svc.ListXPGains(context.Background(), testUserID, -1, 20); err == nil {
		t.Fatal("expected invalid pagination error")
	}
}

func TestAwardXPPropagatesRepositoryError(t *testing.T) {
	want := errors.New("database unavailable")
	svc := New(&fakeRepository{err: want})
	if _, err := svc.AwardXP(context.Background(), testUserID, "event_created:3", 30); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}
