package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/signup_model"
	"api-aprop/internal/repositories/postgres/sqlc"
)

// TestEventListings_ReturnCreatorName checks against PostgreSQL that the event listings fill creator-name
// for unofficial events (issue #391): the name, the username when there is no name, and null for official ones.
func TestEventListings_ReturnCreatorName(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	events := NewEventRepository(pool)
	signups := NewSignUpRepository(pool)

	named := createTestUser(t, pool, "creadora391")
	if _, err := sqlc.New(pool).UpdateUserProfile(ctx, sqlc.UpdateUserProfileParams{
		ID:   named,
		Name: toText("Marta Puig"),
	}); err != nil {
		t.Fatalf("set name: %v", err)
	}
	unnamed := createTestUser(t, pool, "sensenom391")
	attendee := createTestUser(t, pool, "assistent391")

	start := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	end := start.Add(3 * time.Hour)
	now := time.Now().UTC()
	create := func(title string, creator pgtype.UUID) int {
		t.Helper()
		e := event_model.Event{
			Title:       title,
			Description: "Descripció de " + title,
			StartDate:   &start,
			EndDate:     &end,
			Creator:     creator,
			DateCreated: &now,
			Categories:  []string{"Música"},
		}
		official := !creator.Valid
		if official {
			e.Code = time.Now().UnixNano()
		}
		created, err := events.Create(e, official, nil)
		if err != nil {
			t.Fatalf("create event %s: %v", title, err)
		}
		return created.ID
	}
	// The official event goes first: it creates the category that the unofficial events need
	officialID := create("Concert oficial creador391", pgtype.UUID{})
	namedID := create("Concert amb nom creador391", named)
	unnamedID := create("Concert sense nom creador391", unnamed)

	want := map[int]*string{
		officialID: nil,
		namedID:    valuePtr("Marta Puig"),
		unnamedID:  valuePtr("sensenom391"),
	}
	check := func(t *testing.T, got []event_model.Event) {
		t.Helper()
		seen := 0
		for _, e := range got {
			wantName, ok := want[e.ID]
			if !ok {
				continue
			}
			seen++
			if (e.CreatorName == nil) != (wantName == nil) || (wantName != nil && *e.CreatorName != *wantName) {
				t.Errorf("event %d creator-name = %v, want %v", e.ID, optionalValue(e.CreatorName), optionalValue(wantName))
			}
			if e.CreatorReliability != nil {
				t.Errorf("event %d creator-reliability = %v, want null (no ratings)", e.ID, *e.CreatorReliability)
			}
		}
		if seen != len(want) {
			t.Errorf("listing returned %d of the %d test events", seen, len(want))
		}
	}

	attendeeID := attendee.String()
	for _, id := range []int{officialID, namedID, unnamedID} {
		if _, err := signups.Create(ctx, attendeeID, id); err != nil {
			t.Fatalf("sign up to %d: %v", id, err)
		}
	}

	t.Run("GET /users/{userId}/signups", func(t *testing.T) {
		got, err := signups.ListUserEvents(ctx, attendeeID, signup_model.DateRange{})
		if err != nil {
			t.Fatalf("ListUserEvents: %v", err)
		}
		check(t, got)
	})
	t.Run("GET /users/{userId}/attended", func(t *testing.T) {
		attended := true
		for id := range want {
			if _, err := signups.SetAttendance(ctx, attendeeID, id, &attended, nil); err != nil {
				t.Fatalf("set attendance to %d: %v", id, err)
			}
		}
		got, err := signups.ListUserAttendedEvents(ctx, attendeeID, attendeeID, signup_model.DateRange{})
		if err != nil {
			t.Fatalf("ListUserAttendedEvents: %v", err)
		}
		check(t, got)
	})
	t.Run("GET /events/recommended", func(t *testing.T) {
		// Recommendations leave out the events the user is signed up to, so another user asks for them
		got, err := events.ListRecommended(ctx, createTestUser(t, pool, "recomanat391"), 50, 0)
		if err != nil {
			t.Fatalf("ListRecommended: %v", err)
		}
		check(t, got)
	})
	t.Run("GET /events/popular", func(t *testing.T) {
		got, err := events.GetPopular(50, 0)
		if err != nil {
			t.Fatalf("GetPopular: %v", err)
		}
		check(t, got)
	})
	t.Run("GET /events", func(t *testing.T) {
		got, err := events.List(map[string]any{"pageSize": 50, "pageNum": 0, "filterCategory": 0})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		check(t, got)
	})
	t.Run("GET /events/search", func(t *testing.T) {
		got, err := events.Search(ctx, "creador391", "ca", 0, 50)
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		check(t, got.Events)
	})
	t.Run("GET /events/{id}", func(t *testing.T) {
		for id := range want {
			got, err := events.Get(id)
			if err != nil {
				t.Fatalf("Get(%d): %v", id, err)
			}
			wantName := want[id]
			if (got.CreatorName == nil) != (wantName == nil) || (wantName != nil && *got.CreatorName != *wantName) {
				t.Errorf("event %d creator-name = %v, want %v", id, optionalValue(got.CreatorName), optionalValue(wantName))
			}
		}
	})
	t.Run("GET /users/{id}/created-events", func(t *testing.T) {
		got, err := NewUserRepository(pool).ListCreatedEvents(ctx, named)
		if err != nil {
			t.Fatalf("ListCreatedEvents: %v", err)
		}
		if len(got) != 1 || got[0].CreatorName == nil || *got[0].CreatorName != "Marta Puig" {
			t.Errorf("created events = %+v, want one event with creator-name Marta Puig", got)
		}
	})
}
