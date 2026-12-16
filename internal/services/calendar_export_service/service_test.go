package calendar_export_service

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"api-aprop/internal/clients/google_calendar_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/signup_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/repositories/signup_repository"
)

const validUserID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"

type fakeSignups struct {
	pending  []event_model.Event
	skipped  int
	listErr  error
	countErr error
	markErr  error
	marked   []int
}

var _ signup_repository.Repository = (*fakeSignups)(nil)

func (f *fakeSignups) Create(context.Context, string, int) (bool, error) { return false, nil }
func (f *fakeSignups) Delete(context.Context, string, int) (bool, error) { return false, nil }
func (f *fakeSignups) ListUserEvents(context.Context, string, signup_model.DateRange) ([]event_model.Event, error) {
	return nil, nil
}
func (f *fakeSignups) ListUserAttendedEvents(context.Context, string, string, signup_model.DateRange) ([]event_model.Event, error) {
	return nil, nil
}
func (f *fakeSignups) CountSignUps(context.Context, int) (int, error) { return 0, nil }
func (f *fakeSignups) SetAttendance(context.Context, string, int, *bool, *xp_model.Award) (bool, error) {
	return false, nil
}
func (f *fakeSignups) IsSignedUp(context.Context, string, int) (bool, error) { return false, nil }
func (f *fakeSignups) GetAttendance(context.Context, string, int) (*bool, error) {
	return nil, nil
}
func (f *fakeSignups) ListPendingGoogleExport(context.Context, string) ([]event_model.Event, error) {
	return f.pending, f.listErr
}
func (f *fakeSignups) CountExportedGoogle(context.Context, string) (int, error) {
	return f.skipped, f.countErr
}
func (f *fakeSignups) MarkExportedGoogle(_ context.Context, _ string, eventID int) error {
	if f.markErr != nil {
		return f.markErr
	}
	f.marked = append(f.marked, eventID)
	return nil
}

func TestExportToGoogle(t *testing.T) {
	start := time.Date(2027, 1, 19, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 1, 21, 0, 0, 0, 0, time.UTC)
	repo := &fakeSignups{
		skipped: 3,
		pending: []event_model.Event{
			{ID: 1, Title: "Concert", Description: "A la fresca", Place: "Sala", Address: "Carrer 1", Municipality: "Barcelona", StartDate: &start, EndDate: &end},
			{ID: 2, Title: "Taller", StartDate: &start},
		},
	}
	fake := &google_calendar_client.Fake{}
	service := New(repo, fake)
	service.now = func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) }
	got, err := service.ExportToGoogle(context.Background(), validUserID, " ya29.token ")
	if err != nil {
		t.Fatalf("ExportToGoogle: %v", err)
	}
	if got.Exported != 2 || got.Skipped != 3 {
		t.Fatalf("result = %+v", got)
	}
	if len(fake.Events) != 2 || fake.Tokens[0] != "ya29.token" || fake.Tokens[1] != "ya29.token" {
		t.Fatalf("calls = %+v tokens = %v", fake.Events, fake.Tokens)
	}
	if fake.Events[0].ID != deterministicEventID(validUserID, 1) || len(fake.Events[0].ID) < 5 || len(fake.Events[0].ID) > 1024 || !regexp.MustCompile(`^[0-9a-v]+$`).MatchString(fake.Events[0].ID) {
		t.Fatalf("event id = %q", fake.Events[0].ID)
	}
	if fake.Events[0].Summary != "Concert" || fake.Events[0].Location != "Sala, Carrer 1, Barcelona" || !fake.Events[0].EndDate.Equal(end) {
		t.Fatalf("first event = %+v", fake.Events[0])
	}
	if len(repo.marked) != 2 || repo.marked[0] != 1 || repo.marked[1] != 2 {
		t.Fatalf("marked = %v", repo.marked)
	}
}

func TestExportStopsWhenGoogleFails(t *testing.T) {
	day := time.Date(2027, 1, 19, 0, 0, 0, 0, time.UTC)
	repo := &fakeSignups{pending: []event_model.Event{{ID: 1, Title: "A", StartDate: &day}, {ID: 2, Title: "B", StartDate: &day}}}
	fake := &google_calendar_client.Fake{FailAfter: 2, Err: errors.New("google down")}
	service := New(repo, fake)
	service.now = func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) }
	got, err := service.ExportToGoogle(context.Background(), validUserID, "tok")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(repo.marked) != 1 || repo.marked[0] != 1 {
		t.Fatalf("marked = %v", repo.marked)
	}
	if len(fake.Events) != 2 {
		t.Fatalf("google calls = %d", len(fake.Events))
	}
	if got.Exported != 1 || got.Skipped != 0 || got.Failed != 1 {
		t.Fatalf("result = %+v", got)
	}
}

func TestExportFirstGoogleFailureReturnsError(t *testing.T) {
	day := time.Date(2027, 1, 19, 0, 0, 0, 0, time.UTC)
	repo := &fakeSignups{pending: []event_model.Event{{ID: 1, StartDate: &day}}}
	fake := &google_calendar_client.Fake{Err: errors.New("google down")}
	service := New(repo, fake)
	service.now = func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) }
	_, err := service.ExportToGoogle(context.Background(), validUserID, "tok")
	if !errors.Is(err, ErrGoogleCalendar) {
		t.Fatalf("err = %v", err)
	}
	if len(repo.marked) != 0 {
		t.Fatalf("marked = %v", repo.marked)
	}
}

func TestExportDoesNotCallGoogleWhenNothingIsPending(t *testing.T) {
	repo := &fakeSignups{skipped: 4}
	fake := &google_calendar_client.Fake{Err: errors.New("should not be called")}
	service := New(repo, fake)
	service.now = func() time.Time { return time.Date(2026, 12, 1, 23, 30, 0, 0, time.UTC) }
	got, err := service.ExportToGoogle(context.Background(), validUserID, "tok")
	if err != nil {
		t.Fatal(err)
	}
	if got.Exported != 0 || got.Skipped != 4 {
		t.Fatalf("result = %+v", got)
	}
	if len(fake.Events) != 0 {
		t.Fatalf("google calls = %d", len(fake.Events))
	}
}

func TestExportInvalidUser(t *testing.T) {
	_, err := New(&fakeSignups{}, &google_calendar_client.Fake{}).ExportToGoogle(context.Background(), "nope", "tok")
	if !errors.Is(err, user_model.ErrInvalidID) {
		t.Fatalf("err = %v", err)
	}
}

func TestExportMarkFailureIsNotAGoogleError(t *testing.T) {
	day := time.Date(2027, 1, 19, 0, 0, 0, 0, time.UTC)
	repo := &fakeSignups{pending: []event_model.Event{{ID: 7, Title: "A", StartDate: &day}}, markErr: errors.New("db down")}
	fake := &google_calendar_client.Fake{}
	_, err := New(repo, fake).ExportToGoogle(context.Background(), validUserID, "tok")
	if err == nil || errors.Is(err, ErrGoogleCalendar) {
		t.Fatalf("err = %v", err)
	}
	if len(fake.Events) != 1 {
		t.Fatalf("google calls = %d", len(fake.Events))
	}
}

func TestExportSkipsMissingAndExpiredDates(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	dayplus1 := day.AddDate(0, 0, 1)
	repo := &fakeSignups{pending: []event_model.Event{{ID: 1}, {ID: 2, StartDate: &day}, {ID: 3, StartDate: &day, EndDate: &dayplus1}}}
	fake := &google_calendar_client.Fake{}
	service := New(repo, fake)
	service.now = func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) }
	got, err := service.ExportToGoogle(context.Background(), validUserID, "tok")
	if err != nil {
		t.Fatal(err)
	}
	if got.Skipped != 2 || got.Exported != 1 || len(fake.Events) != 1 || fake.Events[0].ID == "" {
		t.Fatalf("result=%+v events=%+v", got, fake.Events)
	}
}

func TestExportTreatsGoogleConflictAsSkipped(t *testing.T) {
	day := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	repo := &fakeSignups{pending: []event_model.Event{{ID: 7, StartDate: &day}}}
	fake := &google_calendar_client.Fake{Err: google_calendar_client.ErrAlreadyExists}
	service := New(repo, fake)
	service.now = func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) }
	got, err := service.ExportToGoogle(context.Background(), validUserID, "tok")
	if err != nil {
		t.Fatal(err)
	}
	if got.Skipped != 1 || got.Exported != 0 || len(repo.marked) != 1 || repo.marked[0] != 7 {
		t.Fatalf("result=%+v marked=%v", got, repo.marked)
	}
}
