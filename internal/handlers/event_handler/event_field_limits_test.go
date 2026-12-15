package event_handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/services/event_service"
)

// recordingEventRepo stores the events the handler accepts and ignores the rest of the repository.
type recordingEventRepo struct {
	stored  event_model.Event
	creates int
	updates int
}

func (r *recordingEventRepo) Create(e event_model.Event, _ bool, _ *xp_model.Award) (event_model.Event, error) {
	r.creates++
	e.ID = 42
	return e, nil
}

func (r *recordingEventRepo) CreateOrReplace(e event_model.Event) (event_model.Event, error) {
	return e, nil
}

func (r *recordingEventRepo) Update(id int, e event_model.Event, _ bool) (event_model.Event, error) {
	r.updates++
	e.ID = id
	return e, nil
}

func (r *recordingEventRepo) UpdateImage(context.Context, int, string) error { return nil }
func (r *recordingEventRepo) Delete(context.Context, int) error              { return nil }

func (r *recordingEventRepo) Get(id int) (event_model.Event, error) {
	e := r.stored
	e.ID = id
	return e, nil
}

func (r *recordingEventRepo) List(map[string]any) ([]event_model.Event, error) { return nil, nil }

func (r *recordingEventRepo) ListRecommended(context.Context, pgtype.UUID, int, int) ([]event_model.Event, error) {
	return nil, nil
}

func (r *recordingEventRepo) GetPopular(int, int, ...int) ([]event_model.Event, error) {
	return nil, nil
}

func (r *recordingEventRepo) Search(context.Context, string, string, int, int) (event_model.SearchResult, error) {
	return event_model.SearchResult{}, nil
}

func (r *recordingEventRepo) GetCategories() ([]event_model.Category, error) { return nil, nil }

func (r *recordingEventRepo) GetCategory(int) (event_model.Category, error) {
	return event_model.Category{}, nil
}

func (r *recordingEventRepo) ListMapEvents(context.Context, event_model.MapFilter) ([]event_model.MapEvent, error) {
	return nil, nil
}

func (r *recordingEventRepo) EventExists(int) (bool, error) { return true, nil }

func (r *recordingEventRepo) GetUnofficialState(context.Context, int) (string, error) {
	return event_model.UnofficialStateActive, nil
}

func (r *recordingEventRepo) GetReceivedRatings(int) ([]event_model.ReceivedRating, error) {
	return nil, nil
}

func (r *recordingEventRepo) Cancel(context.Context, int) (int64, error) { return 0, nil }

func (r *recordingEventRepo) CreateAstronomical(string, event_model.Event) (int, error) {
	return 0, nil
}

func TestEventFieldLimitsHandler(t *testing.T) {
	start := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)
	runes := func(char string, n int) string { return strings.Repeat(char, n) }
	title80 := runes("à", event_model.MaxTitleRunes)

	tests := []struct {
		name    string
		body    map[string]any
		wantOK  bool
		snippet string
	}{
		{
			name:   "title of 80 runes",
			body:   map[string]any{"title": title80, "description": "Descripció", "categories": []string{"Música"}, "start-date": start},
			wantOK: true,
		},
		{
			name:    "title of 81 runes",
			body:    map[string]any{"title": runes("à", event_model.MaxTitleRunes+1), "description": "Descripció", "categories": []string{"Música"}, "start-date": start},
			snippet: "title",
		},
		{
			name:    "title of 300 runes",
			body:    map[string]any{"title": runes("a", 300), "description": "Descripció", "categories": []string{"Música"}, "start-date": start},
			snippet: "title",
		},
		{
			name:    "whitespace title",
			body:    map[string]any{"title": "   ", "description": "Descripció", "categories": []string{"Música"}, "start-date": start},
			snippet: "title is required",
		},
		{
			name:   "description of 1000 runes",
			body:   map[string]any{"title": "Títol", "description": runes("ç", event_model.MaxDescriptionRunes), "categories": []string{"Música"}, "start-date": start},
			wantOK: true,
		},
		{
			name:    "description of 1001 runes",
			body:    map[string]any{"title": "Títol", "description": runes("ç", event_model.MaxDescriptionRunes+1), "categories": []string{"Música"}, "start-date": start},
			snippet: "description",
		},
		{
			name:   "place of 200 runes",
			body:   map[string]any{"title": "Títol", "description": "Descripció", "place": runes("í", event_model.MaxPlaceRunes), "categories": []string{"Música"}, "start-date": start},
			wantOK: true,
		},
		{
			name:    "place of 201 runes",
			body:    map[string]any{"title": "Títol", "description": "Descripció", "place": runes("í", event_model.MaxPlaceRunes+1), "categories": []string{"Música"}, "start-date": start},
			snippet: "place",
		},
		{
			name:   "address of 200 runes",
			body:   map[string]any{"title": "Títol", "description": "Descripció", "address": runes("é", event_model.MaxAddressRunes), "categories": []string{"Música"}, "start-date": start},
			wantOK: true,
		},
		{
			name:    "address of 201 runes",
			body:    map[string]any{"title": "Títol", "description": "Descripció", "address": runes("é", event_model.MaxAddressRunes+1), "categories": []string{"Música"}, "start-date": start},
			snippet: "address",
		},
		{
			name:   "schedule at the limit",
			body:   map[string]any{"title": "Títol", "description": "Descripció", "schedule": runes("ò", event_model.MaxScheduleRunes), "categories": []string{"Música"}, "start-date": start},
			wantOK: true,
		},
		{
			name:    "schedule over the limit",
			body:    map[string]any{"title": "Títol", "description": "Descripció", "schedule": runes("ò", event_model.MaxScheduleRunes+1), "categories": []string{"Música"}, "start-date": start},
			snippet: "schedule",
		},
		{
			name:    "four categories",
			body:    map[string]any{"title": "Títol", "description": "Descripció", "categories": []string{"a", "b", "c", "d"}, "start-date": start},
			snippet: "categor",
		},
		{
			name:    "activity url without a scheme",
			body:    map[string]any{"title": "Títol", "description": "Descripció", "categories": []string{"Música"}, "activity-url": "exemple.cat", "start-date": start},
			snippet: "activity-url",
		},
		{
			name:   "https activity url",
			body:   map[string]any{"title": "Títol", "description": "Descripció", "categories": []string{"Música"}, "activity-url": "https://exemple.cat/sala", "start-date": start},
			wantOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(tt.body)
			if err != nil {
				t.Fatal(err)
			}
			repo := newRecordingRepo(t)
			svc := event_service.NewEventService(repo, nil, nil, nil, nil)

			post := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(string(raw)))
			post.Header.Set("Content-Type", "application/json")
			post.Header.Set(requester.UserIDHeader, validUserID)
			created := serve(svc, post)
			wantCreate := http.StatusBadRequest
			if tt.wantOK {
				wantCreate = http.StatusCreated
			}
			if created.Code != wantCreate {
				t.Fatalf("POST status = %d, want %d (body %s)", created.Code, wantCreate, created.Body.String())
			}
			if tt.wantOK {
				var saved event_model.Event
				if err := json.Unmarshal(created.Body.Bytes(), &saved); err != nil {
					t.Fatal(err)
				}
				if title, _ := tt.body["title"].(string); utf8.RuneCountInString(saved.Title) != utf8.RuneCountInString(strings.TrimSpace(title)) {
					t.Fatalf("saved title runes = %d", utf8.RuneCountInString(saved.Title))
				}
				if schedule, _ := tt.body["schedule"].(string); strings.TrimSpace(schedule) != "" && saved.Schedule != strings.TrimSpace(schedule) {
					t.Fatalf("saved schedule = %q, want %q", saved.Schedule, strings.TrimSpace(schedule))
				}
				if repo.creates != 1 {
					t.Fatalf("creates = %d, want 1", repo.creates)
				}
			} else if !strings.Contains(created.Body.String(), tt.snippet) {
				t.Fatalf("POST body %s, want snippet %q", created.Body.String(), tt.snippet)
			} else if repo.creates != 0 {
				t.Fatalf("creates = %d, want 0", repo.creates)
			}

			put := httptest.NewRequest(http.MethodPut, "/events/7", strings.NewReader(string(raw)))
			put.Header.Set("Content-Type", "application/json")
			put.Header.Set(requester.UserIDHeader, validUserID)
			updated := serve(svc, put)
			wantUpdate := http.StatusBadRequest
			if tt.wantOK {
				wantUpdate = http.StatusOK
			}
			if updated.Code != wantUpdate {
				t.Fatalf("PUT status = %d, want %d (body %s)", updated.Code, wantUpdate, updated.Body.String())
			}
			if tt.wantOK && repo.updates != 1 {
				t.Fatalf("updates = %d, want 1", repo.updates)
			}
			if !tt.wantOK && repo.updates != 0 {
				t.Fatalf("updates = %d, want 0", repo.updates)
			}
		})
	}
}

func newRecordingRepo(t *testing.T) *recordingEventRepo {
	t.Helper()
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return &recordingEventRepo{stored: event_model.Event{
		Creator:     creator,
		DateCreated: &now,
		Title:       "Taller",
	}}
}
