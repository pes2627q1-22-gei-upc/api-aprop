package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/repositories/moderation_repository"
	"api-aprop/internal/services/text_moderation_service"
)

// Alerts of illicit content (US #306, #307): text check, priority list, image scan and reset with a new image.
func TestModerationRepository_ContentAlerts_Integration(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	repo := NewModerationRepository(pool)
	events := NewEventRepository(pool)

	creator := createTestUser(t, pool, "creadora")
	moderator := createTestUser(t, pool, "moderador")
	cleanID := createTestEvent(t, pool, "Concert al parc", creator)
	drugsID := createTestEvent(t, pool, "Festa", creator)
	if _, err := pool.Exec(ctx, "UPDATE Events SET Description = 'Venda de cocaïna' WHERE ID = $1", drugsID); err != nil {
		t.Fatal(err)
	}
	official := createTestEvent(t, pool, "Concert oficial", pgtype.UUID{})

	// Before the check: no alerts nor scores
	got := reviewStatus(t, repo, drugsID)
	if got.TextWarning || got.TextRiskScore != nil || got.TextCheckedAt != nil || got.ImageScanned {
		t.Fatalf("unchecked event = %+v", got.ContentAlerts)
	}

	// Backfill checks every unofficial event once
	moderatorSvc := text_moderation_service.NewModerator(text_moderation_service.NewLexicalChecker(), repo)
	checked, err := moderatorSvc.Backfill(ctx)
	if err != nil || checked != 2 {
		t.Fatalf("Backfill = %d, %v; want the 2 unofficial events", checked, err)
	}
	if again, _ := moderatorSvc.Backfill(ctx); again != 0 {
		t.Fatalf("second Backfill checked %d events, want 0", again)
	}

	// Editing other fields keeps the check; a new title or description has to be checked again, even if the check
	// after the commit fails (the backfill picks it up)
	edited, err := events.Get(cleanID)
	if err != nil {
		t.Fatal(err)
	}
	edited.Schedule = "De 18 a 20 h"
	if _, err := events.Update(cleanID, edited, false); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if again, _ := moderatorSvc.Backfill(ctx); again != 0 {
		t.Fatalf("an edit of the schedule reset the text check: Backfill checked %d", again)
	}
	edited.Description = "Concert de rock"
	if _, err := events.Update(cleanID, edited, false); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if reviewStatus(t, repo, cleanID).TextCheckedAt != nil {
		t.Fatal("an edit of the description kept TextCheckedAt")
	}
	if again, err := moderatorSvc.Backfill(ctx); err != nil || again != 1 {
		t.Fatalf("Backfill after the edit = %d, %v; want 1", again, err)
	}
	got = reviewStatus(t, repo, drugsID)
	if !got.TextWarning || got.TextWarningReason == "" || got.TextRiskScore == nil || *got.TextRiskScore < 0.5 || got.TextCheckedAt == nil {
		t.Fatalf("flagged event = %+v", got.ContentAlerts)
	}
	if clean := reviewStatus(t, repo, cleanID); clean.TextWarning || clean.TextRiskScore == nil || *clean.TextRiskScore != 0 || clean.TextCheckedAt == nil {
		t.Fatalf("clean event = %+v", clean.ContentAlerts)
	}

	// Priority list: only the events with an alert
	list, total, _, err := repo.ListUnofficialEvents(ctx, moderation_model.EventFilter{OnlyFlagged: true, PageSize: 10})
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != drugsID {
		t.Fatalf("flagged list = %+v, total %d, %v", list, total, err)
	}
	notScanned := false
	if _, total, _, _ := repo.ListUnofficialEvents(ctx, moderation_model.EventFilter{ImageScanned: &notScanned, PageSize: 10}); total != 2 {
		t.Fatalf("events without image scan: total = %d, want 2", total)
	}

	// Image scan: only stored for the current image of the event
	const image = "https://img.aprop.cat/concert.jpg"
	if err := events.UpdateImage(ctx, cleanID, image); err != nil {
		t.Fatal(err)
	}
	porn := moderation_model.ImageModeration{Warning: true, Label: moderation_model.ImageClassPorn, Score: 0.93}
	if err := repo.SetImageModeration(ctx, cleanID, moderator, "https://img.aprop.cat/una-altra.jpg", porn, nil); !errors.Is(err, moderation_repository.ErrImageChanged) {
		t.Fatalf("scan of another image: err = %v, want ErrImageChanged", err)
	}
	blocked := errors.New("R14")
	if err := repo.SetImageModeration(ctx, cleanID, moderator, image, porn, func(moderation_model.ReviewTarget) error { return blocked }); !errors.Is(err, blocked) {
		t.Fatalf("failing check: err = %v", err)
	}
	if err := repo.SetImageModeration(ctx, official, moderator, image, porn, nil); !errors.Is(err, moderation_repository.ErrNotUnofficial) {
		t.Fatalf("official event: err = %v, want ErrNotUnofficial", err)
	}
	if err := repo.SetImageModeration(ctx, cleanID, moderator, image, porn, nil); err != nil {
		t.Fatalf("SetImageModeration: %v", err)
	}
	got = reviewStatus(t, repo, cleanID)
	if !got.ImageScanned || !got.ImageWarning || got.ImageWarningLabel != "Porn" || got.ImageRiskScore == nil || *got.ImageRiskScore < 0.92 || got.ImageScannedAt == nil {
		t.Fatalf("scanned event = %+v", got.ContentAlerts)
	}

	// The image alert (0.93) goes before the text alert (0.8) in the priority list
	list, _, _, _ = repo.ListUnofficialEvents(ctx, moderation_model.EventFilter{OnlyFlagged: true, PageSize: 10})
	if len(list) != 2 || list[0].ID != cleanID || list[1].ID != drugsID {
		t.Fatalf("priority order = %v, want [%d %d]", eventIDs(list), cleanID, drugsID)
	}

	// The same image keeps the scan; a new one has to be scanned again
	if err := events.UpdateImage(ctx, cleanID, image); err != nil {
		t.Fatal(err)
	}
	if got := reviewStatus(t, repo, cleanID); !got.ImageScanned {
		t.Fatal("uploading the same image cleared the scan")
	}
	stored, err := events.Get(cleanID)
	if err != nil {
		t.Fatal(err)
	}
	stored.Images = "https://img.aprop.cat/nova.jpg"
	if _, err := events.Update(cleanID, stored, false); err != nil {
		t.Fatal(err)
	}
	if got := reviewStatus(t, repo, cleanID); got.ImageScanned || got.ImageWarning || got.ImageWarningLabel != "" || got.ImageRiskScore != nil {
		t.Fatalf("a new image kept the scan: %+v", got.ContentAlerts)
	}

	// Editing the text stores the new check
	if err := moderatorSvc.Moderate(ctx, drugsID, "Festa", "Música i ball"); err != nil {
		t.Fatal(err)
	}
	if got := reviewStatus(t, repo, drugsID); got.TextWarning || got.TextWarningReason != "" || *got.TextRiskScore != 0 {
		t.Fatalf("checked again = %+v", got.ContentAlerts)
	}
}

func eventIDs(events []moderation_model.UnofficialEvent) []int {
	ids := make([]int, len(events))
	for i, e := range events {
		ids[i] = e.ID
	}
	return ids
}
