package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/report_model"
	"api-aprop/internal/repositories/report_repository"
)

func TestReportRepository_Integration(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	repo := NewReportRepository(pool)

	reporter := createTestUser(t, pool, "denunciant")
	reported := createTestUser(t, pool, "denunciat")
	eventID := createTestEvent(t, pool, "Festa no oficial", reported)
	officialID := createTestEvent(t, pool, "Festa oficial", pgtype.UUID{})

	userReport, err := repo.CreateUserReport(ctx, reporter, reported, "insults")
	if err != nil {
		t.Fatalf("CreateUserReport: %v", err)
	}
	if _, err := repo.CreateUserReport(ctx, reporter, reported, "un altre cop"); !errors.Is(err, report_repository.ErrAlreadyReported) {
		t.Fatalf("second pending report: err = %v, want ErrAlreadyReported", err)
	}
	if _, err := repo.CreateUserReport(ctx, reporter, reporter, "jo mateix"); err == nil {
		t.Fatal("R14: the database accepted a self report")
	}
	var unknown pgtype.UUID
	_ = unknown.Scan("00000000-0000-0000-0000-000000000001")
	if _, err := repo.CreateUserReport(ctx, reporter, unknown, "fantasma"); !errors.Is(err, report_repository.ErrUserNotFound) {
		t.Fatalf("unknown user: err = %v, want ErrUserNotFound", err)
	}

	eventReport, err := repo.CreateEventReport(ctx, reporter, eventID, "contingut il·lícit")
	if err != nil {
		t.Fatalf("CreateEventReport: %v", err)
	}
	if _, err := repo.CreateEventReport(ctx, reporter, officialID, "oficial"); !errors.Is(err, report_repository.ErrEventNotFound) {
		t.Fatalf("official event: err = %v, want ErrEventNotFound", err)
	}

	target, err := repo.GetReportableEvent(ctx, eventID)
	if err != nil || !target.IsUnofficial || target.Creator != reported || target.State != "Active" {
		t.Fatalf("GetReportableEvent(unofficial) = %+v, %v", target, err)
	}
	if target, err := repo.GetReportableEvent(ctx, officialID); err != nil || target.IsUnofficial {
		t.Fatalf("GetReportableEvent(official) = %+v, %v", target, err)
	}
	if _, err := repo.GetReportableEvent(ctx, 999999); !errors.Is(err, report_repository.ErrEventNotFound) {
		t.Fatalf("GetReportableEvent(unknown): err = %v", err)
	}

	got, err := repo.GetReport(ctx, eventReport)
	if err != nil {
		t.Fatalf("GetReport: %v", err)
	}
	if got.Type != report_model.TypeEvent || got.State != report_model.StatePending || got.Reporter == nil || got.Reporter.Username != "denunciant" ||
		got.ReportedEvent == nil || got.ReportedEvent.Title != "Festa no oficial" || got.ReportedEvent.Creator == nil ||
		got.ReportedEvent.Creator.Username != "denunciat" || got.ReportedUser != nil || got.ResolvedBy != nil || got.DateResolved != nil {
		t.Fatalf("event report = %+v", got)
	}
	got, err = repo.GetReport(ctx, userReport)
	if err != nil || got.ReportedUser == nil || got.ReportedUser.Username != "denunciat" || got.ReportedUser.AccountState != "Active" {
		t.Fatalf("user report = %+v, %v", got, err)
	}
	if _, err := repo.GetReport(ctx, 999999); !errors.Is(err, report_repository.ErrReportNotFound) {
		t.Fatalf("GetReport(unknown): err = %v", err)
	}

	cases := []struct {
		name   string
		filter report_model.Filter
		want   int64
	}{
		{"all", report_model.Filter{}, 2},
		{"pending", report_model.Filter{State: report_model.StatePending}, 2},
		{"accepted", report_model.Filter{State: report_model.StateAccepted}, 0},
		{"users", report_model.Filter{Type: report_model.TypeUser}, 1},
		{"one event", report_model.Filter{EventID: eventID}, 1},
		{"involving the reported user and their events", report_model.Filter{InvolvedUser: reported}, 2},
		{"involving the reporter", report_model.Filter{InvolvedUser: reporter}, 0},
	}
	for _, c := range cases {
		c.filter.PageSize = 1
		reports, total, err := repo.ListReports(ctx, c.filter)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if total != c.want || int64(len(reports)) != min(c.want, 1) {
			t.Fatalf("%s: total = %d, page = %d, want total %d", c.name, total, len(reports), c.want)
		}
	}

	// R15: a resolved report needs its resolution date
	if _, err := pool.Exec(ctx, "UPDATE Reports SET State = 'Accepted' WHERE ID = $1", userReport); err == nil {
		t.Fatal("R15: the database accepted a resolved report without resolution date")
	}
}
