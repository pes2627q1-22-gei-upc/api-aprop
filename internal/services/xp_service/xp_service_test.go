package xp_service

import (
	"context"
	"errors"
	"math"
	"strings"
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
	repo := &fakeRepository{gains: []xp_model.Gain{{Action: "interest_test_completed", Points: 10}}, total: 3}
	svc := New(repo)
	page, err := svc.ListXPGains(context.Background(), testUserID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if repo.limit != 2 || repo.offset != 2 || page.Total != 3 || page.PageNum != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	if _, err := svc.ListXPGains(context.Background(), testUserID, math.MaxInt32/2, 2); err != nil {
		t.Fatalf("ListXPGains at MaxInt32 boundary failed: %v", err)
	}
	for _, tc := range []struct {
		pageNum  int
		pageSize int
	}{
		{pageNum: -1, pageSize: 20},
		{pageNum: 0, pageSize: -1},
		{pageNum: 0, pageSize: MaxPageSize + 1},
		{pageNum: math.MaxInt32/2 + 1, pageSize: 2},
		{pageNum: math.MaxInt32, pageSize: 2},
	} {
		if _, err := svc.ListXPGains(context.Background(), testUserID, tc.pageNum, tc.pageSize); !errors.Is(err, ErrInvalidPagination) {
			t.Errorf("ListXPGains(%d, %d) err = %v, want ErrInvalidPagination", tc.pageNum, tc.pageSize, err)
		}
	}
}

func TestListXPGainsMapsStoredActionsToPublicNames(t *testing.T) {
	day := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	stored := []xp_model.Gain{
		{ID: 1, Action: "interest_test_completed", Points: xp_model.PointsInterestTestCompleted, Date: day},
		{ID: 2, Action: "attendance_confirmed", Points: xp_model.PointsAttendanceConfirmed, Date: day},
		{ID: 3, Action: "event_rated", Points: xp_model.PointsEventRated, Date: day},
		{ID: 4, Action: "event_created", Points: xp_model.PointsEventCreated, Date: day},
		{ID: 5, Action: "attendance_confirmed:42", Points: xp_model.PointsAttendanceConfirmed, Date: day},
		{ID: 6, Action: "event_rated:17", Points: xp_model.PointsEventRated, Date: day},
		{ID: 7, Action: "event_created:99", Points: xp_model.PointsEventCreated, Date: day},
		{ID: 8, Action: "custom_bonus", Points: 5, Date: day},
		{ID: 9, Action: "unknown_action:123", Points: 5, Date: day},
		{ID: 10, Action: "", Points: 5, Date: day},
	}
	want := []string{
		PublicActionInterestTest,
		PublicActionAttendance,
		PublicActionRating,
		PublicActionEventCreation,
		PublicActionAttendance,
		PublicActionRating,
		PublicActionEventCreation,
		PublicActionOther,
		PublicActionOther,
		PublicActionOther,
	}
	repo := &fakeRepository{gains: stored, total: len(stored)}
	page, err := New(repo).ListXPGains(context.Background(), testUserID, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Gains) != len(want) {
		t.Fatalf("got %d gains, want %d", len(page.Gains), len(want))
	}
	for i, gain := range page.Gains {
		if gain.Action != want[i] {
			t.Errorf("gain[%d] (%q) mapped to %q, want %q", i, stored[i].Action, gain.Action, want[i])
		}
		if strings.Contains(gain.Action, ":") {
			t.Errorf("gain[%d] exposed entity id in action %q", i, gain.Action)
		}
	}
	if stored[0].Action != "interest_test_completed" {
		t.Errorf("ListXPGains mutated repository slice: stored[0].Action = %q", stored[0].Action)
	}
}

func TestListXPGainsDefaultPageSizeAndEmptyResults(t *testing.T) {
	repo := &fakeRepository{gains: nil}
	page, err := New(repo).ListXPGains(context.Background(), testUserID, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if repo.limit != DefaultPageSize || repo.offset != 0 || page.PageSize != DefaultPageSize || page.PageNum != 0 {
		t.Fatalf("unexpected default page: %+v, repo limit/offset = %d/%d", page, repo.limit, repo.offset)
	}
	if page.Gains == nil {
		t.Fatal("empty gains should be a non-nil slice")
	}
}

func TestAwardXPPropagatesRepositoryError(t *testing.T) {
	want := errors.New("database unavailable")
	svc := New(&fakeRepository{err: want})
	if _, err := svc.AwardXP(context.Background(), testUserID, "event_created:3", 30); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}
