package event_service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/event_model"
)

func TestUnofficialEventFieldLimits(t *testing.T) {
	if event_model.MaxScheduleRunes != 17+3+event_model.MaxScheduleNoteRunes {
		t.Fatalf("schedule limit = %d, want clock + separator + note", event_model.MaxScheduleRunes)
	}

	future := time.Now().UTC().Add(48 * time.Hour)
	base := event_model.Event{
		Title:       "Títol",
		Description: "Descripció",
		Categories:  []string{"Música"},
		StartDate:   &future,
	}
	with := func(change func(*event_model.Event)) event_model.Event {
		e := base
		if change != nil {
			change(&e)
		}
		return e
	}
	runes := func(char string, n int) string { return strings.Repeat(char, n) }

	accentedTitle := runes("à", event_model.MaxTitleRunes)
	if got, bytes := utf8.RuneCountInString(accentedTitle), len(accentedTitle); got != 80 || bytes != 160 {
		t.Fatalf("fixture à×80 = %d runes, %d bytes", got, bytes)
	}

	tests := []struct {
		name      string
		event     event_model.Event
		wantErr   error
		wantTitle string
	}{
		{name: "title of 80 runes", event: with(func(e *event_model.Event) { e.Title = accentedTitle })},
		{name: "title of 80 four-byte runes", event: with(func(e *event_model.Event) { e.Title = runes("𝄞", event_model.MaxTitleRunes) })},
		{
			name:      "surrounding spaces do not count",
			event:     with(func(e *event_model.Event) { e.Title = "  " + accentedTitle + "\n" }),
			wantTitle: accentedTitle,
		},
		{name: "title of 81 runes", event: with(func(e *event_model.Event) { e.Title = runes("à", event_model.MaxTitleRunes+1) }), wantErr: ErrEventFieldTooLong},
		{name: "title of 300 runes", event: with(func(e *event_model.Event) { e.Title = runes("a", 300) }), wantErr: ErrEventFieldTooLong},
		{name: "whitespace title", event: with(func(e *event_model.Event) { e.Title = " \t\n " }), wantErr: ErrInvalidEventTitle},
		{name: "description of 1000 runes", event: with(func(e *event_model.Event) { e.Description = runes("ç", event_model.MaxDescriptionRunes) })},
		{name: "description of 1001 runes", event: with(func(e *event_model.Event) { e.Description = runes("ç", event_model.MaxDescriptionRunes+1) }), wantErr: ErrEventFieldTooLong},
		{name: "whitespace description", event: with(func(e *event_model.Event) { e.Description = "   " }), wantErr: ErrInvalidEventDescription},
		{name: "address of 200 runes", event: with(func(e *event_model.Event) { e.Address = runes("é", event_model.MaxAddressRunes) })},
		{name: "address of 201 runes", event: with(func(e *event_model.Event) { e.Address = runes("é", event_model.MaxAddressRunes+1) }), wantErr: ErrEventFieldTooLong},
		{name: "place of 200 runes", event: with(func(e *event_model.Event) { e.Place = runes("í", event_model.MaxPlaceRunes) })},
		{name: "place of 201 runes", event: with(func(e *event_model.Event) { e.Place = runes("í", event_model.MaxPlaceRunes+1) }), wantErr: ErrEventFieldTooLong},
		{name: "schedule at the limit", event: with(func(e *event_model.Event) { e.Schedule = runes("ò", event_model.MaxScheduleRunes) })},
		{name: "schedule over the limit", event: with(func(e *event_model.Event) { e.Schedule = runes("ò", event_model.MaxScheduleRunes+1) }), wantErr: ErrEventFieldTooLong},
		{name: "three categories", event: with(func(e *event_model.Event) { e.Categories = []string{"a", "b", "c"} })},
		{name: "four categories", event: with(func(e *event_model.Event) { e.Categories = []string{"a", "b", "c", "d"} }), wantErr: ErrTooManyCategories},
		{name: "https activity url", event: with(func(e *event_model.Event) { e.ActivityURL = "https://exemple.cat/sala" })},
		{name: "empty activity url", event: with(func(e *event_model.Event) { e.ActivityURL = "   " })},
		{name: "activity url without a scheme", event: with(func(e *event_model.Event) { e.ActivityURL = "exemple.cat" }), wantErr: ErrInvalidActivityURL},
		{name: "ftp activity url", event: with(func(e *event_model.Event) { e.ActivityURL = "ftp://exemple.cat/fitxer" }), wantErr: ErrInvalidActivityURL},
	}

	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	stored := event_model.Event{ID: 7, Creator: creator, DateCreated: &now}

	for _, tt := range tests {
		t.Run("create/"+tt.name, func(t *testing.T) {
			repo := &fakeEventRepository{}
			svc := NewEventService(repo, nil, nil, nil, nil)
			created, err := svc.CreateUnofficialEvent(context.Background(), validUserID, tt.event)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if repo.created.Title != "" {
					t.Fatalf("repository stored %q", repo.created.Title)
				}
				return
			}
			wantTitle := tt.wantTitle
			if wantTitle == "" {
				wantTitle = strings.TrimSpace(tt.event.Title)
			}
			if created.Title != wantTitle || repo.created.Title != wantTitle {
				t.Fatalf("stored title = %q, want %q", created.Title, wantTitle)
			}
		})

		t.Run("update/"+tt.name, func(t *testing.T) {
			repo := &fakeEventRepository{getEvent: stored}
			svc := NewEventService(repo, nil, nil, nil, nil)
			_, err := svc.UpdateUnofficialEvent(context.Background(), 7, tt.event)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && repo.updateCalls != 0 {
				t.Fatalf("repository updates = %d, want 0", repo.updateCalls)
			}
			if tt.wantErr == nil && repo.updateCalls != 1 {
				t.Fatalf("repository updates = %d, want 1", repo.updateCalls)
			}
		})
	}
}
