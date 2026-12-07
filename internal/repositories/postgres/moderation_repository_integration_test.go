package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/models/notification_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/repositories/moderation_repository"
)

func countNotifications(t *testing.T, pool *pgxpool.Pool, user pgtype.UUID) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM Notifications WHERE UserID = $1", user).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func reviewStatus(t *testing.T, repo *ModerationRepository, id int) moderation_model.UnofficialEvent {
	t.Helper()
	event, err := repo.GetUnofficialEvent(context.Background(), id)
	if err != nil {
		t.Fatalf("GetUnofficialEvent(%d): %v", id, err)
	}
	return event
}

func TestModerationRepository_Events_Integration(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	repo := NewModerationRepository(pool)
	events := NewEventRepository(pool)
	reports := NewReportRepository(pool)

	creator := createTestUser(t, pool, "creadora")
	moderator := createTestUser(t, pool, "moderador")
	attendee := createTestUser(t, pool, "assistent")
	eventID := createTestEvent(t, pool, "Concert al parc", creator)
	officialID := createTestEvent(t, pool, "Concert oficial", pgtype.UUID{})
	if _, err := pool.Exec(ctx, "INSERT INTO SignUp (UserID, Event, SignUpDate) VALUES ($1, $2, now())", attendee, eventID); err != nil {
		t.Fatalf("sign up: %v", err)
	}
	if _, err := reports.CreateEventReport(ctx, attendee, eventID, "imatge inapropiada"); err != nil {
		t.Fatalf("report: %v", err)
	}

	// Backlog: new events start Pending
	list, total, pending, err := repo.ListUnofficialEvents(ctx, moderation_model.EventFilter{ReviewStatus: moderation_model.ReviewPending, PageSize: 10})
	if err != nil || total != 1 || pending != 1 || len(list) != 1 {
		t.Fatalf("backlog = %+v, total %d, pending %d, %v", list, total, pending, err)
	}
	if got := list[0]; got.ID != eventID || got.PendingReports != 1 || got.Creator.Username != "creadora" ||
		got.Creator.Email != "creadora@aprop.cat" || got.Creator.AccountState != "Active" || got.State != event_model.UnofficialStateActive {
		t.Fatalf("backlog item = %+v", got)
	}
	if _, total, _, _ := repo.ListUnofficialEvents(ctx, moderation_model.EventFilter{Query: "creador", PageSize: 10}); total != 1 {
		t.Fatalf("search by creator username: total = %d", total)
	}
	if _, total, _, _ := repo.ListUnofficialEvents(ctx, moderation_model.EventFilter{Query: "res_", PageSize: 10}); total != 0 {
		t.Fatalf("LIKE wildcards are not escaped: total = %d", total)
	}

	// A failing check aborts without changes
	blocked := errors.New("R14")
	if err := repo.ApproveEvent(ctx, eventID, moderator, func(moderation_model.ReviewTarget) error { return blocked }); !errors.Is(err, blocked) {
		t.Fatalf("ApproveEvent with failing check: err = %v", err)
	}
	if got := reviewStatus(t, repo, eventID); got.ReviewStatus != moderation_model.ReviewPending {
		t.Fatalf("a failed check changed the event: %+v", got)
	}

	var seen moderation_model.ReviewTarget
	if err := repo.ApproveEvent(ctx, eventID, moderator, func(target moderation_model.ReviewTarget) error { seen = target; return nil }); err != nil {
		t.Fatalf("ApproveEvent: %v", err)
	}
	if seen.Creator != creator || seen.State != event_model.UnofficialStateActive || seen.ReviewStatus != moderation_model.ReviewPending {
		t.Fatalf("check saw %+v", seen)
	}
	got := reviewStatus(t, repo, eventID)
	if got.ReviewStatus != moderation_model.ReviewApproved || got.ReviewedBy == nil || got.ReviewedBy.Username != "moderador" || got.ReviewedAt == nil {
		t.Fatalf("approved event = %+v", got)
	}

	// Editing other fields keeps it approved; editing the title sends it back to the backlog
	stored, err := events.Get(eventID)
	if err != nil {
		t.Fatal(err)
	}
	stored.Schedule = "De 18 a 20 h"
	if _, err := events.Update(eventID, stored, false); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := reviewStatus(t, repo, eventID); got.ReviewStatus != moderation_model.ReviewApproved {
		t.Fatalf("an edit of the schedule reset the review: %+v", got)
	}
	stored.Title = "Concert al parc (nou)"
	if _, err := events.Update(eventID, stored, false); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := reviewStatus(t, repo, eventID); got.ReviewStatus != moderation_model.ReviewPending || got.ReviewedBy != nil {
		t.Fatalf("an edit of the title kept the review: %+v", got)
	}
	if err := repo.ApproveEvent(ctx, eventID, moderator, nil); err != nil {
		t.Fatal(err)
	}
	if err := events.UpdateImage(ctx, eventID, "https://img.aprop.cat/nova.jpg"); err != nil {
		t.Fatalf("UpdateImage: %v", err)
	}
	if got := reviewStatus(t, repo, eventID); got.ReviewStatus != moderation_model.ReviewPending {
		t.Fatalf("a new image kept the review: %+v", got)
	}

	// Withdrawal: ex officio report, pending report accepted, event withdrawn and users notified
	attendeeBefore, creatorBefore := countNotifications(t, pool, attendee), countNotifications(t, pool, creator)
	result, err := repo.WithdrawEvent(ctx, eventID, moderator, "contingut sexual", nil)
	if err != nil {
		t.Fatalf("WithdrawEvent: %v", err)
	}
	if result.ReportID == 0 || result.AcceptedCount != 1 || result.NotifiedUsers != 1 {
		t.Fatalf("withdrawal = %+v", result)
	}
	if countNotifications(t, pool, attendee) != attendeeBefore+1 || countNotifications(t, pool, creator) != creatorBefore+1 {
		t.Fatal("the attendee and the creator were not notified once")
	}
	var creatorType string
	if err := pool.QueryRow(context.Background(),
		`SELECT nt.Name FROM Notifications n JOIN NotificationTypes nt ON nt.ID = n.Type
		 WHERE n.UserID = $1 ORDER BY n.NotificationDate DESC LIMIT 1`, creator).Scan(&creatorType); err != nil {
		t.Fatalf("read the creator notification: %v", err)
	}
	if creatorType != notification_model.AdminTypeName {
		t.Fatalf("creator notification type = %q, want %q", creatorType, notification_model.AdminTypeName)
	}
	got = reviewStatus(t, repo, eventID)
	if got.State != event_model.UnofficialStateWithdrawn || got.ReviewStatus != moderation_model.ReviewWithdrawn || got.PendingReports != 0 {
		t.Fatalf("withdrawn event = %+v", got)
	}
	exOfficio, err := reports.GetReport(ctx, result.ReportID)
	if err != nil {
		t.Fatal(err)
	}
	if !exOfficio.ExOfficio || exOfficio.State != report_model.StateAccepted || exOfficio.ResolvedBy == nil ||
		exOfficio.ResolvedBy.Username != "moderador" || exOfficio.DateResolved == nil || exOfficio.Reason != "contingut sexual" {
		t.Fatalf("ex officio report = %+v", exOfficio)
	}
	accepted, total, err := reports.ListReports(ctx, report_model.Filter{EventID: eventID, State: report_model.StateAccepted, PageSize: 10})
	if err != nil || total != 2 || len(accepted) != 2 {
		t.Fatalf("accepted reports of the event = %d, %v", total, err)
	}

	// Official and missing events
	if err := repo.ApproveEvent(ctx, officialID, moderator, nil); !errors.Is(err, moderation_repository.ErrNotUnofficial) {
		t.Fatalf("official event: err = %v", err)
	}
	if _, err := repo.WithdrawEvent(ctx, 999999, moderator, "x", nil); !errors.Is(err, moderation_repository.ErrEventNotFound) {
		t.Fatalf("missing event: err = %v", err)
	}
	if _, err := repo.GetUnofficialEvent(ctx, officialID); !errors.Is(err, moderation_repository.ErrNotUnofficial) {
		t.Fatalf("GetUnofficialEvent(official): err = %v", err)
	}
}
