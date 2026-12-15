package event_service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/event_model"
)

type fakeTextModerator struct {
	calls  []event_model.Event
	err    error
	panics bool
}

func (f *fakeTextModerator) Moderate(ctx context.Context, id int, title, description string) error {
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("the check must have a timeout")
	}
	f.calls = append(f.calls, event_model.Event{ID: id, Title: title, Description: description})
	if f.panics {
		panic("checker bug")
	}
	return f.err
}

func TestCreateUnofficialEventChecksTheText(t *testing.T) {
	for _, moderator := range []*fakeTextModerator{{}, {err: errors.New("db down")}, {panics: true}} {
		repo := &fakeEventRepository{created: event_model.Event{ID: 42}}
		svc := NewEventService(repo, nil, nil, nil, nil).WithTextModerator(moderator)
		e := event_model.Event{Title: "Festa", Description: "Venda de cocaïna", Categories: []string{"Music"}, StartDate: ptr(time.Now().UTC().Add(24 * time.Hour))}
		// A failure of the check never fails the creation: it only alerts the moderators
		created, err := svc.CreateUnofficialEvent(context.Background(), validUserID, e)
		if err != nil || created.ID != 42 {
			t.Fatalf("CreateUnofficialEvent = %+v, %v", created, err)
		}
		if len(moderator.calls) != 1 || moderator.calls[0].ID != 42 || moderator.calls[0].Description != "Venda de cocaïna" {
			t.Fatalf("checked %+v, want event 42 with its text", moderator.calls)
		}
	}
}

func TestUpdateUnofficialEventChecksTheNewText(t *testing.T) {
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	repo := &fakeEventRepository{getEvent: event_model.Event{ID: 7, Title: "Taller", Creator: creator, DateCreated: ptr(time.Now().UTC().Add(-time.Hour))}}
	moderator := &fakeTextModerator{}
	svc := NewEventService(repo, nil, nil, nil, nil).WithTextModerator(moderator)
	changes := event_model.Event{Title: "Taller nou", Description: "Nova descripció", Categories: []string{"Teatre"}, StartDate: ptr(time.Now().UTC().Add(24 * time.Hour))}
	if _, err := svc.UpdateUnofficialEvent(context.Background(), 7, changes); err != nil {
		t.Fatal(err)
	}
	if len(moderator.calls) != 1 || moderator.calls[0].ID != 7 || moderator.calls[0].Title != "Taller nou" {
		t.Fatalf("checked %+v, want event 7 with the new text", moderator.calls)
	}

	// A failed update is not checked
	repo.updateErr = errors.New("db down")
	if _, err := svc.UpdateUnofficialEvent(context.Background(), 7, changes); err == nil {
		t.Fatal("want the update error")
	}
	if len(moderator.calls) != 1 {
		t.Fatalf("checked %d times, want 1", len(moderator.calls))
	}
}
