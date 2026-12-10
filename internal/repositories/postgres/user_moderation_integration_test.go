package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/repositories/moderation_repository"
)

func eventState(t *testing.T, pool *pgxpool.Pool, id int) (state, review string, byDeactivation bool) {
	t.Helper()
	if err := pool.QueryRow(context.Background(),
		"SELECT State::text, ReviewStatus, WithdrawnByDeactivation FROM UnofficialEvents WHERE ID = $1", id,
	).Scan(&state, &review, &byDeactivation); err != nil {
		t.Fatal(err)
	}
	return state, review, byDeactivation
}

func reportState(t *testing.T, repo *ReportRepository, id int) report_model.Report {
	t.Helper()
	report, err := repo.GetReport(context.Background(), id)
	if err != nil {
		t.Fatalf("GetReport(%d): %v", id, err)
	}
	return report
}

// Moderation of users (US #338, #42) and resolution of reports (US #44): R6, R7, R14 and R15.
func TestModerationRepository_Users_Integration(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	repo := NewModerationRepository(pool)
	reports := NewReportRepository(pool)
	auth := NewAuthRepository(pool)

	moderator := createTestUser(t, pool, "moderadora")
	creator := createTestUser(t, pool, "creador")
	attendee := createTestUser(t, pool, "assistent")
	reporter := createTestUser(t, pool, "denunciant")
	if _, err := pool.Exec(ctx, "UPDATE Users SET IsAdmin = true WHERE ID = $1", moderator); err != nil {
		t.Fatal(err)
	}
	activeID := createTestEvent(t, pool, "Concert", creator)
	cancelledID := createTestEvent(t, pool, "Taller", creator)
	withdrawnID := createTestEvent(t, pool, "Festa", creator)
	if _, err := pool.Exec(ctx, "UPDATE UnofficialEvents SET State = 'Cancelled' WHERE ID = $1", cancelledID); err != nil {
		t.Fatal(err)
	}
	for _, event := range []int{activeID, cancelledID} {
		if _, err := pool.Exec(ctx, "INSERT INTO SignUp (UserID, Event, SignUpDate) VALUES ($1, $2, now())", attendee, event); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := repo.WithdrawEvent(ctx, withdrawnID, moderator, "spam", nil); err != nil {
		t.Fatal(err)
	}
	userReport, err := reports.CreateUserReport(ctx, reporter, creator, "insults al xat")
	if err != nil {
		t.Fatal(err)
	}
	eventReport, err := reports.CreateEventReport(ctx, reporter, activeID, "contingut fals")
	if err != nil {
		t.Fatal(err)
	}

	// Users list: search, state and the most reported first
	users, total, err := repo.ListUsers(ctx, moderation_model.UserFilter{OnlyReported: true, PageSize: 10})
	if err != nil || total != 1 || len(users) != 1 || users[0].ID != creator {
		t.Fatalf("reported users = %+v, total %d, %v", users, total, err)
	}
	if got := users[0]; got.PendingReports != 1 || got.UnofficialEvents != 3 || got.AccountState != moderation_model.AccountActive ||
		got.Email != "creador@aprop.cat" || got.IsAdmin || got.DeactivatedAt != nil {
		t.Fatalf("reported user = %+v", got)
	}
	if _, total, _ := repo.ListUsers(ctx, moderation_model.UserFilter{Query: "denun", PageSize: 10}); total != 1 {
		t.Fatalf("search: total = %d, want 1", total)
	}
	if _, total, _ := repo.ListUsers(ctx, moderation_model.UserFilter{AccountState: moderation_model.AccountActive, PageSize: 10}); total != 4 {
		t.Fatalf("active users: total = %d, want 4", total)
	}
	if mod, err := repo.GetUser(ctx, moderator); err != nil || !mod.IsAdmin {
		t.Fatalf("GetUser(moderator) = %+v, %v", mod, err)
	}
	if _, err := repo.GetUser(ctx, pgtype.UUID{Bytes: [16]byte{1}, Valid: true}); !errors.Is(err, moderation_repository.ErrUserNotFound) {
		t.Fatalf("unknown user: err = %v", err)
	}

	// A failing check aborts without changes
	blocked := errors.New("R14")
	var seen moderation_model.UserTarget
	_, err = repo.DeactivateUser(ctx, creator, moderator, "insults", func(target moderation_model.UserTarget) error { seen = target; return blocked })
	if !errors.Is(err, blocked) || seen.FirebaseUID != "firebase-creador" || seen.AccountState != moderation_model.AccountActive || seen.IsAdmin {
		t.Fatalf("DeactivateUser with failing check: err = %v, target %+v", err, seen)
	}
	if got, _ := repo.GetUser(ctx, creator); got.AccountState != moderation_model.AccountActive {
		t.Fatal("a failed check deactivated the user")
	}

	// Deactivation: ex officio report (R6), pending reports accepted (R15), events withdrawn (R7) and attendees notified
	before := countNotifications(t, pool, attendee)
	result, err := repo.DeactivateUser(ctx, creator, moderator, "insults reiterats", nil)
	if err != nil {
		t.Fatalf("DeactivateUser: %v", err)
	}
	if result.UserID != creator || result.AcceptedCount != 1 || result.WithdrawnEvents != 2 || result.NotifiedUsers != 1 || result.FirebaseUID != "firebase-creador" {
		t.Fatalf("deactivation = %+v", result)
	}
	if after := countNotifications(t, pool, attendee); after != before+1 {
		t.Fatalf("attendee notifications = %d, want %d (only the active event)", after, before+1)
	}
	exOfficio := reportState(t, reports, result.ReportID)
	if !exOfficio.ExOfficio || exOfficio.State != report_model.StateAccepted || exOfficio.Type != report_model.TypeUser ||
		exOfficio.ReportedUser == nil || exOfficio.ReportedUser.ID != creator || exOfficio.ResolvedBy == nil {
		t.Fatalf("ex officio report = %+v", exOfficio)
	}
	if got := reportState(t, reports, userReport); got.State != report_model.StateAccepted || got.Resolution == nil || *got.Resolution != "Compte desactivat: insults reiterats" {
		t.Fatalf("pending user report = %+v", got)
	}
	if got := reportState(t, reports, eventReport); got.State != report_model.StatePending {
		t.Fatalf("the event reports are not resolved by a deactivation: %+v", got)
	}
	deactivated, err := repo.GetUser(ctx, creator)
	if err != nil || deactivated.AccountState != moderation_model.AccountDeactivated || deactivated.DeactivatedAt == nil ||
		deactivated.DeactivatedBy == nil || deactivated.DeactivatedBy.ID != moderator || *deactivated.DeactivationReason != "insults reiterats" ||
		deactivated.AcceptedReports != 2 || deactivated.PendingReports != 0 {
		t.Fatalf("deactivated user = %+v, %v", deactivated, err)
	}
	for _, id := range []int{activeID, cancelledID} {
		if state, review, byDeactivation := eventState(t, pool, id); state != event_model.UnofficialStateWithdrawn || review != moderation_model.ReviewWithdrawn || !byDeactivation {
			t.Fatalf("event %d after deactivation: %s %s %v", id, state, review, byDeactivation)
		}
	}
	if _, _, byDeactivation := eventState(t, pool, withdrawnID); byDeactivation {
		t.Fatal("an event withdrawn before was marked as withdrawn by the deactivation")
	}
	if _, state, err := auth.GetAccountState(ctx, "firebase-creador"); err != nil || state != moderation_model.AccountDeactivated {
		t.Fatalf("GetAccountState = %q, %v", state, err)
	}
	if events, total, _, _ := repo.ListUnofficialEvents(ctx, moderation_model.EventFilter{Creator: creator, PageSize: 10}); total != 3 || !events[0].WithdrawnByDeactivation && !events[1].WithdrawnByDeactivation {
		t.Fatalf("events of the creator: total %d, %+v", total, events)
	}

	// Reactivation: the account is active again and the events withdrawn by the deactivation are restored
	reactivated, err := repo.ReactivateUser(ctx, creator, moderator, nil)
	if err != nil || reactivated.RestoredEvents != 2 || reactivated.FirebaseUID != "firebase-creador" {
		t.Fatalf("ReactivateUser = %+v, %v", reactivated, err)
	}
	if state, review, byDeactivation := eventState(t, pool, activeID); state != event_model.UnofficialStateActive || review != moderation_model.ReviewPending || byDeactivation {
		t.Fatalf("active event after reactivation: %s %s %v", state, review, byDeactivation)
	}
	if state, _, _ := eventState(t, pool, cancelledID); state != event_model.UnofficialStateCancelled {
		t.Fatalf("cancelled event after reactivation: %s", state)
	}
	if state, _, _ := eventState(t, pool, withdrawnID); state != event_model.UnofficialStateWithdrawn {
		t.Fatalf("the event withdrawn by a moderator was restored: %s", state)
	}
	if got, _ := repo.GetUser(ctx, creator); got.AccountState != moderation_model.AccountActive || got.DeactivatedAt != nil || got.DeactivationReason != nil {
		t.Fatalf("reactivated user = %+v", got)
	}

	// Resolving: the target and the report reach the check, locked
	var target moderation_model.ReportTarget
	if _, err := repo.ResolveReport(ctx, eventReport, moderator, moderation_model.DecisionAccept, "x", func(rt moderation_model.ReportTarget) error {
		target = rt
		return blocked
	}); !errors.Is(err, blocked) {
		t.Fatalf("ResolveReport with failing check: err = %v", err)
	}
	if target.Type != report_model.TypeEvent || target.State != report_model.StatePending || target.EventCreator != creator || target.EventState != event_model.UnofficialStateActive {
		t.Fatalf("report target = %+v", target)
	}

	// Accepting an event report withdraws the event with that report as the justification (no ex officio report)
	resolved, err := repo.ResolveReport(ctx, eventReport, moderator, moderation_model.DecisionAccept, "informació falsa", nil)
	if err != nil || resolved.Withdrawal == nil || resolved.Withdrawal.ReportID != eventReport || resolved.Withdrawal.EventID != activeID || resolved.Deactivation != nil {
		t.Fatalf("ResolveReport(event) = %+v, %v", resolved, err)
	}
	if got := reportState(t, reports, eventReport); got.State != report_model.StateAccepted || got.ExOfficio || *got.Resolution != "informació falsa" {
		t.Fatalf("accepted event report = %+v", got)
	}
	if state, _, _ := eventState(t, pool, activeID); state != event_model.UnofficialStateWithdrawn {
		t.Fatalf("event after accepting its report: %s", state)
	}

	// Rejecting does not change the user; accepting a user report deactivates them with that report (R6)
	rejected, err := reports.CreateUserReport(ctx, reporter, creator, "no m'agrada")
	if err != nil {
		t.Fatal(err)
	}
	if resolved, err := repo.ResolveReport(ctx, rejected, moderator, moderation_model.DecisionReject, "no és motiu de denúncia", nil); err != nil || resolved.Deactivation != nil {
		t.Fatalf("ResolveReport(reject) = %+v, %v", resolved, err)
	}
	if got := reportState(t, reports, rejected); got.State != report_model.StateRejected || got.DateResolved == nil {
		t.Fatalf("rejected report = %+v", got)
	}
	if got, _ := repo.GetUser(ctx, creator); got.AccountState != moderation_model.AccountActive {
		t.Fatal("rejecting a report deactivated the user")
	}
	accepted, err := reports.CreateUserReport(ctx, attendee, creator, "amenaces")
	if err != nil {
		t.Fatal(err)
	}
	resolved, err = repo.ResolveReport(ctx, accepted, moderator, moderation_model.DecisionAccept, "amenaces confirmades", nil)
	if err != nil || resolved.Deactivation == nil || resolved.Deactivation.ReportID != accepted || resolved.Deactivation.UserID != creator {
		t.Fatalf("ResolveReport(user) = %+v, %v", resolved, err)
	}
	if got, _ := repo.GetUser(ctx, creator); got.AccountState != moderation_model.AccountDeactivated || *got.DeactivationReason != "amenaces confirmades" {
		t.Fatalf("user after accepting the report = %+v", got)
	}
	var exOfficioReports int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM Reports WHERE ReportedUser = $1 AND ExOfficio", creator).Scan(&exOfficioReports); err != nil || exOfficioReports != 1 {
		t.Fatalf("ex officio user reports = %d, %v; want only the first deactivation", exOfficioReports, err)
	}

	// An event withdrawn by the deactivation whose report is accepted stays withdrawn after a reactivation (R7, R15)
	if state, _, byDeactivation := eventState(t, pool, cancelledID); state != event_model.UnofficialStateWithdrawn || !byDeactivation {
		t.Fatalf("event of the deactivated creator: %s, by deactivation %v", state, byDeactivation)
	}
	withdrawnReport, err := reports.CreateEventReport(ctx, reporter, cancelledID, "contingut il·lícit")
	if err != nil {
		t.Fatal(err)
	}
	if resolved, err := repo.ResolveReport(ctx, withdrawnReport, moderator, moderation_model.DecisionAccept, "confirmat", nil); err != nil || resolved.Withdrawal != nil {
		t.Fatalf("ResolveReport(withdrawn event) = %+v, %v", resolved, err)
	}
	if state, _, byDeactivation := eventState(t, pool, cancelledID); state != event_model.UnofficialStateWithdrawn || byDeactivation {
		t.Fatalf("event after accepting its report: %s, by deactivation %v", state, byDeactivation)
	}
	if _, err := repo.ReactivateUser(ctx, creator, moderator, nil); err != nil {
		t.Fatalf("ReactivateUser: %v", err)
	}
	if state, _, _ := eventState(t, pool, cancelledID); state != event_model.UnofficialStateWithdrawn {
		t.Fatalf("the event withdrawn by an accepted report came back on reactivation: %s", state)
	}

	// The resolved report reaches the check as not pending (R15); unknown reports are not found
	var state string
	_, _ = repo.ResolveReport(ctx, rejected, moderator, moderation_model.DecisionAccept, "x", func(rt moderation_model.ReportTarget) error {
		state = rt.State
		return blocked
	})
	if state != report_model.StateRejected {
		t.Fatalf("state of a resolved report = %q", state)
	}
	if _, err := repo.ResolveReport(ctx, 999999, moderator, moderation_model.DecisionReject, "x", nil); !errors.Is(err, moderation_repository.ErrReportNotFound) {
		t.Fatalf("unknown report: err = %v", err)
	}
}
