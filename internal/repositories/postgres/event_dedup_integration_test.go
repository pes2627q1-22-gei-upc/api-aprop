package postgres

import (
	"context"
	"fmt"
	"io/fs"
	"slices"
	"testing"
	"time"

	"api-aprop/internal/models/event_model"
	"api-aprop/migrations"
)

func TestCreateOrReplace_UpsertsByCodeAndLocation(t *testing.T) {
	pool := newIntegrationDB(t)
	repo := NewEventRepository(pool)

	futureStart := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	futureEnd := futureStart.Add(4 * time.Hour)

	original := event_model.Event{
		Code:         2026083100010,
		Title:        "El pessebre de Pau Casals",
		Description:  "Primera versió",
		Place:        "Palau de la Música Catalana",
		Municipality: "agenda:ubicacions/barcelona/barcelones/barcelona",
		Categories:   []string{"Música"},
		StartDate:    &futureStart,
		EndDate:      &futureEnd,
	}

	created, err := repo.CreateOrReplace(original)
	if err != nil {
		t.Fatalf("first CreateOrReplace: %v", err)
	}

	// Simulate Gencat updating title, description, schedule, and end date for the same code+location.
	updatedInput := original
	updatedInput.Title = "El pessebre de Pau Casals (actualitzat)"
	updatedInput.Description = "Descripció actualitzada per Gencat"
	updatedInput.Schedule = "20:00 h"
	tmp := futureEnd.Add(2 * time.Hour)
	updatedInput.EndDate = &tmp

	updated, err := repo.CreateOrReplace(updatedInput)
	if err != nil {
		t.Fatalf("second CreateOrReplace: %v", err)
	}
	if updated.ID != created.ID {
		t.Fatalf("CreateOrReplace inserted duplicate id=%d instead of updating id=%d", updated.ID, created.ID)
	}
	if updated.Title != updatedInput.Title || updated.Description != updatedInput.Description {
		t.Errorf("updated fields not persisted: %+v", updated)
	}

	// Multi-venue event with the same code but distinct places should create one row per venue,
	// and re-ingesting must update those rows in place.
	venueA := event_model.Event{
		Code:         2026120100046,
		Title:        "9è Festival Reteena",
		Description:  "Festival de cinema",
		Place:        "Cinemes Girona",
		Municipality: "agenda:ubicacions/barcelona/barcelones/barcelona",
		Categories:   []string{"Cinema"},
		StartDate:    &futureStart,
		EndDate:      &futureEnd,
	}
	venueB := venueA
	venueB.Place = "Filmoteca de Catalunya"

	createdA, err := repo.CreateOrReplace(venueA)
	if err != nil {
		t.Fatalf("create venueA: %v", err)
	}
	createdB, err := repo.CreateOrReplace(venueB)
	if err != nil {
		t.Fatalf("create venueB: %v", err)
	}
	if createdA.ID == createdB.ID {
		t.Fatalf("distinct venues collapsed into the same row id=%d", createdA.ID)
	}

	venueB.Description = "Festival de cinema (actualitzat)"
	updatedB, err := repo.CreateOrReplace(venueB)
	if err != nil {
		t.Fatalf("re-ingest venueB: %v", err)
	}
	if updatedB.ID != createdB.ID {
		t.Fatalf("re-ingesting venueB created duplicate id=%d, want %d", updatedB.ID, createdB.ID)
	}
}

func TestPaginationDeterminismAndCodeDeduplication(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	repo := NewEventRepository(pool)

	userID := createTestUser(t, pool, "dedup_user")
	creatorID := createTestUser(t, pool, "dedup_creator")

	sameStart := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	sameEnd := sameStart.Add(6 * time.Hour)

	// Insert 3 venues sharing the same official code.
	var multiVenueIDs []int
	for i, place := range []string{"Cinemes Girona", "Filmoteca", "CCCB"} {
		ev, err := repo.CreateOrReplace(event_model.Event{
			Code:         2026120100046,
			Title:        "9è Festival Reteena",
			Description:  "Festival audiovisual jove",
			Place:        place,
			Municipality: "agenda:ubicacions/barcelona/barcelones/barcelona",
			Categories:   []string{"Cinema"},
			StartDate:    &sameStart,
			EndDate:      &sameEnd,
		})
		if err != nil {
			t.Fatalf("insert venue %d: %v", i, err)
		}
		multiVenueIDs = append(multiVenueIDs, ev.ID)
	}

	// Insert 5 distinct single-venue official events with identical enddate and 0 signups to test tie-breaking.
	for i := 0; i < 5; i++ {
		if _, err := repo.CreateOrReplace(event_model.Event{
			Code:         2026120190001 + int64(i),
			Title:        fmt.Sprintf("Concert Tie %d", i),
			Description:  "Activitat cultural festival",
			Place:        fmt.Sprintf("Sala %d", i),
			Municipality: "Barcelona",
			Categories:   []string{"Música"},
			StartDate:    &sameStart,
			EndDate:      &sameEnd,
		}); err != nil {
			t.Fatalf("insert tied official event %d: %v", i, err)
		}
	}

	// Insert 2 unofficial events (oe.code IS NULL): neither must ever be collapsed.
	for i := 0; i < 2; i++ {
		now := time.Now().UTC()
		if _, err := repo.Create(event_model.Event{
			Title:       fmt.Sprintf("Quedada festival %d", i),
			Description: "Activitat comunitària",
			Categories:  []string{"Música"},
			StartDate:   &sameStart,
			EndDate:     &sameEnd,
			Creator:     creatorID,
			DateCreated: &now,
		}, false, nil); err != nil {
			t.Fatalf("insert unofficial event %d: %v", i, err)
		}
	}

	// 1. GetPopular pagination across pages of size 2 must be deterministic with zero duplicates
	//    and exactly 1 entry for the 3-venue code (total = 1 + 5 + 2 = 8 unique events).
	seenIDs := make(map[int]bool)
	seenCodes := make(map[int64]bool)
	var allPopular []int
	for page := 0; page < 5; page++ {
		items, err := repo.GetPopular(2, page)
		if err != nil {
			t.Fatalf("GetPopular page %d: %v", page, err)
		}
		for _, ev := range items {
			if seenIDs[ev.ID] {
				t.Fatalf("GetPopular returned duplicate event id=%d across pages", ev.ID)
			}
			seenIDs[ev.ID] = true
			if ev.Code > 0 {
				if seenCodes[ev.Code] {
					t.Fatalf("GetPopular returned duplicate official code=%d (id=%d)", ev.Code, ev.ID)
				}
				seenCodes[ev.Code] = true
			}
			allPopular = append(allPopular, ev.ID)
		}
	}
	if len(allPopular) != 8 {
		t.Fatalf("GetPopular total unique events = %d, want 8 (ids=%v)", len(allPopular), allPopular)
	}

	// 2. GetPopular with excludeIDs must exclude both the passed ID and sibling venues sharing its code,
	//    still returning a full page.
	excluded, err := repo.GetPopular(5, 0, multiVenueIDs[0])
	if err != nil {
		t.Fatalf("GetPopular with excludeIDs: %v", err)
	}
	if len(excluded) != 5 {
		t.Fatalf("GetPopular(5, 0, exclude) returned %d events, want 5", len(excluded))
	}
	for _, ev := range excluded {
		if slices.Contains(multiVenueIDs, ev.ID) || ev.Code == 2026120100046 {
			t.Fatalf("excluded code/venue still appeared in GetPopular: id=%d code=%d", ev.ID, ev.Code)
		}
	}

	// 3. List must deduplicate multi-venue official codes and keep both unofficial events.
	listed, err := repo.List(map[string]any{"pageSize": 20, "pageNum": 0, "filterCategory": 0})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(listed) != 8 {
		t.Fatalf("List returned %d events, want 8", len(listed))
	}

	// 4. ListRecommended must deduplicate multi-venue official codes.
	recommended, err := repo.ListRecommended(ctx, userID, 20, 0)
	if err != nil {
		t.Fatalf("ListRecommended: %v", err)
	}
	if len(recommended) != 8 {
		t.Fatalf("ListRecommended returned %d events, want 8", len(recommended))
	}

	// 5. Search must deduplicate multi-venue official codes and report matching Total.
	searchRes, err := repo.Search(ctx, "festival", "ca", 0, 20)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	// Matches: 1 deduplicated Reteena + 5 tied official events ("festival" in description) + 2 unofficial events = 8.
	if searchRes.Total != 8 || len(searchRes.Events) != 8 {
		t.Fatalf("Search total=%d len=%d, want 8 and 8", searchRes.Total, len(searchRes.Events))
	}
}

func TestMigration000046_RemovesOnlyUnreferencedExactDuplicates(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	repo := NewEventRepository(pool)
	userID := createTestUser(t, pool, "mig45_user")

	futureStart := time.Now().UTC().Add(72 * time.Hour).Truncate(time.Second)
	futureEnd := futureStart.Add(2 * time.Hour)

	// Force two exact (code, place, municipality) duplicates using repo.Create directly.
	dup := event_model.Event{
		Code:         2026083100010,
		Title:        "El pessebre de Pau Casals",
		Description:  "Versió antiga",
		Place:        "Palau de la Música Catalana",
		Municipality: "Barcelona",
		Categories:   []string{"Música"},
		StartDate:    &futureStart,
		EndDate:      &futureEnd,
	}
	oldRow, err := repo.Create(dup, true, nil)
	if err != nil {
		t.Fatalf("create oldRow: %v", err)
	}
	dup.Description = "Versió nova"
	newRow, err := repo.Create(dup, true, nil)
	if err != nil {
		t.Fatalf("create newRow: %v", err)
	}

	// Two unreferenced copies of another code: the migration must keep the lowest id,
	// which is the row FindOfficialEventByCodeAndLocation updates on the next ingest.
	unreferenced := event_model.Event{
		Code:         2026102800060,
		Title:        "Mostra Gastronòmica de les Garrigues",
		Description:  "Còpia antiga",
		Place:        "Les Borges Blanques",
		Municipality: "Les Garrigues",
		Categories:   []string{"Gastronomia"},
		StartDate:    &futureStart,
		EndDate:      &futureEnd,
	}
	keptRow, err := repo.Create(unreferenced, true, nil)
	if err != nil {
		t.Fatalf("create keptRow: %v", err)
	}
	unreferenced.Description = "Còpia nova sense referències"
	droppedRow, err := repo.Create(unreferenced, true, nil)
	if err != nil {
		t.Fatalf("create droppedRow: %v", err)
	}

	// Sign the user up to oldRow so oldRow has a user reference and MUST be preserved,
	// while unreferenced newRow is deleted.
	if _, err := NewSignUpRepository(pool).Create(ctx, userID.String(), oldRow.ID); err != nil {
		t.Fatalf("signup to oldRow: %v", err)
	}

	migSQL, err := fs.ReadFile(migrations.EmbedFS, "000046_deduplicate_official_events.up.sql")
	if err != nil {
		t.Fatalf("read migration 000046: %v", err)
	}
	// Run twice to verify idempotency.
	for run := 1; run <= 2; run++ {
		if _, err := pool.Exec(ctx, string(migSQL)); err != nil {
			t.Fatalf("migration 000046 run %d: %v", run, err)
		}
	}

	if exists, err := repo.EventExists(oldRow.ID); err != nil || !exists {
		t.Fatalf("referenced oldRow id=%d exists=%v err=%v, want true", oldRow.ID, exists, err)
	}
	if exists, err := repo.EventExists(newRow.ID); err != nil || exists {
		t.Fatalf("unreferenced duplicate newRow id=%d exists=%v err=%v, want false", newRow.ID, exists, err)
	}
	if exists, err := repo.EventExists(keptRow.ID); err != nil || !exists {
		t.Fatalf("lowest unreferenced id=%d exists=%v err=%v, want true", keptRow.ID, exists, err)
	}
	if exists, err := repo.EventExists(droppedRow.ID); err != nil || exists {
		t.Fatalf("higher unreferenced id=%d exists=%v err=%v, want false", droppedRow.ID, exists, err)
	}
}
