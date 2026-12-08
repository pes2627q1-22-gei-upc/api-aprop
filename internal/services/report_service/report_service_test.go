package report_service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/report_repository"
)

const (
	reporterID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	reportedID = "7c9e6679-7425-40de-944b-e07fc1f90ae7"
)

type fakeRepository struct {
	userExists  bool
	event       report_repository.ReportableEvent
	eventErr    error
	createErr   error
	created     int
	gotReason   string
	gotFilter   report_model.Filter
	listReports []report_model.Report
	listErr     error
}

func (f *fakeRepository) CreateUserReport(_ context.Context, _, _ pgtype.UUID, reason string) (int, error) {
	f.created++
	f.gotReason = reason
	return 7, f.createErr
}

func (f *fakeRepository) CreateEventReport(_ context.Context, _ pgtype.UUID, _ int, reason string) (int, error) {
	f.created++
	f.gotReason = reason
	return 8, f.createErr
}

func (f *fakeRepository) GetReportableEvent(context.Context, int) (report_repository.ReportableEvent, error) {
	return f.event, f.eventErr
}

func (f *fakeRepository) UserExists(context.Context, pgtype.UUID) (bool, error) {
	return f.userExists, nil
}

func (f *fakeRepository) ListReports(_ context.Context, filter report_model.Filter) ([]report_model.Report, int64, error) {
	f.gotFilter = filter
	return f.listReports, int64(len(f.listReports)), f.listErr
}

func (f *fakeRepository) GetReport(_ context.Context, id int) (report_model.Report, error) {
	return report_model.Report{ID: id, State: report_model.StatePending}, nil
}

func mustID(t *testing.T, id string) pgtype.UUID {
	t.Helper()
	uid, err := user_model.ParseID(id)
	if err != nil {
		t.Fatal(err)
	}
	return uid
}

func TestR14_NoSelfReport(t *testing.T) {
	repo := &fakeRepository{userExists: true}
	_, err := NewReportService(repo).ReportUser(context.Background(), reporterID, reporterID, "spam")
	if !errors.Is(err, ErrSelfReport) || repo.created != 0 {
		t.Fatalf("err = %v, created = %d; want ErrSelfReport and nothing stored", err, repo.created)
	}
}

func TestR14_NoReportOfOwnEvent(t *testing.T) {
	repo := &fakeRepository{event: report_repository.ReportableEvent{IsUnofficial: true, Creator: mustID(t, reporterID), State: event_model.UnofficialStateActive}}
	_, err := NewReportService(repo).ReportEvent(context.Background(), reporterID, 3, "spam")
	if !errors.Is(err, ErrOwnEvent) || repo.created != 0 {
		t.Fatalf("err = %v, created = %d; want ErrOwnEvent and nothing stored", err, repo.created)
	}
}

func TestReportUser(t *testing.T) {
	cases := []struct {
		name       string
		reporter   string
		reported   string
		reason     string
		userExists bool
		createErr  error
		wantErr    error
	}{
		{"pending report", reporterID, reportedID, "  insults al xat  ", true, nil, nil},
		{"empty reason", reporterID, reportedID, "   ", true, nil, ErrInvalidReason},
		{"reason too long", reporterID, reportedID, strings.Repeat("a", MaxReasonLength+1), true, nil, ErrInvalidReason},
		{"invalid reported id", reporterID, "bob", "spam", true, nil, ErrInvalidUserID},
		{"unknown user", reporterID, reportedID, "spam", false, nil, ErrUserNotFound},
		{"pending duplicate", reporterID, reportedID, "spam", true, report_repository.ErrAlreadyReported, ErrAlreadyReported},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &fakeRepository{userExists: c.userExists, createErr: c.createErr}
			got, err := NewReportService(repo).ReportUser(context.Background(), c.reporter, c.reported, c.reason)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if c.wantErr == nil && (got.ID != 7 || repo.gotReason != "insults al xat") {
				t.Fatalf("report = %+v, stored reason %q", got, repo.gotReason)
			}
		})
	}
}

func TestReportEvent(t *testing.T) {
	other := mustID(t, reportedID)
	cases := []struct {
		name     string
		eventID  int
		event    report_repository.ReportableEvent
		eventErr error
		wantErr  error
	}{
		{"unofficial event", 3, report_repository.ReportableEvent{IsUnofficial: true, Creator: other, State: event_model.UnofficialStateActive}, nil, nil},
		{"cancelled event can be reported", 3, report_repository.ReportableEvent{IsUnofficial: true, Creator: other, State: event_model.UnofficialStateCancelled}, nil, nil},
		{"official or external event", 3, report_repository.ReportableEvent{IsUnofficial: false}, nil, ErrNotReportable},
		{"withdrawn event", 3, report_repository.ReportableEvent{IsUnofficial: true, Creator: other, State: event_model.UnofficialStateWithdrawn}, nil, ErrNotReportable},
		{"unknown event", 3, report_repository.ReportableEvent{}, report_repository.ErrEventNotFound, ErrEventNotFound},
		{"invalid event id", 0, report_repository.ReportableEvent{}, nil, ErrInvalidEventID},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &fakeRepository{event: c.event, eventErr: c.eventErr}
			got, err := NewReportService(repo).ReportEvent(context.Background(), reporterID, c.eventID, "contingut il·lícit")
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if c.wantErr == nil && got.ID != 8 {
				t.Fatalf("report = %+v", got)
			}
			if c.wantErr != nil && repo.created != 0 {
				t.Fatal("a rejected report was stored")
			}
		})
	}
}

func TestListReports(t *testing.T) {
	repo := &fakeRepository{}
	page, err := NewReportService(repo).ListReports(context.Background(), report_model.Filter{State: report_model.StatePending})
	if err != nil {
		t.Fatal(err)
	}
	if page.PageSize != DefaultPageSize || repo.gotFilter.PageSize != DefaultPageSize || page.Reports == nil {
		t.Fatalf("page = %+v, filter = %+v", page, repo.gotFilter)
	}

	for _, filter := range []report_model.Filter{
		{PageSize: MaxPageSize + 1},
		{PageNum: -1},
		{State: "Closed"},
		{Type: "Message"},
	} {
		if _, err := NewReportService(repo).ListReports(context.Background(), filter); !errors.Is(err, ErrInvalidFilter) {
			t.Fatalf("filter %+v: err = %v, want ErrInvalidFilter", filter, err)
		}
	}
}

func TestParseStateAndType(t *testing.T) {
	if got, ok := ParseState("accepted"); !ok || got != report_model.StateAccepted {
		t.Fatalf("ParseState = %q, %v", got, ok)
	}
	if got, ok := ParseType("EVENT"); !ok || got != report_model.TypeEvent {
		t.Fatalf("ParseType = %q, %v", got, ok)
	}
	if _, ok := ParseState("closed"); ok {
		t.Fatal("unknown state accepted")
	}
}
