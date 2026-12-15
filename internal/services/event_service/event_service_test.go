package event_service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/language_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/repositories/event_repository"
	"api-aprop/internal/repositories/user_repository"
)

const validUserID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"

type fakeEventRepository struct {
	mapEvents         []event_model.MapEvent
	mapErr            error
	mapCalls          int
	gotFilter         event_model.MapFilter
	created           event_model.Event
	gotAward          *xp_model.Award
	createErr         error
	getEvent          event_model.Event
	getErr            error
	updatedImg        string
	updateImgErr      error
	updated           event_model.Event
	updateErr         error
	updateCalls       int
	deleteErr         error
	deleteCalls       int
	listEvents        []event_model.Event
	listErr           error
	recommendedEvents []event_model.Event
	recommendedErr    error
	recommendedCalls  int
	gotRecUserID      pgtype.UUID
	gotRecPageSize    int
	gotRecPageOffset  int
	popularErr        error
	gotPopExcludeIDs  []int
	categoryErr       error
	// state is the state of the unofficial event; empty means Active
	state      string
	stateErr   error
	stateCalls int
	// Cancel
	notified       int64
	cancelErr      error
	cancelCalls    int
	gotSearchQuery string
	gotSearchLang  string
}

func (f *fakeEventRepository) EventExists(id int) (bool, error) { return false, nil }

func (r *fakeEventRepository) CreateAstronomical(string, event_model.Event) (int, error) {
	return 0, nil
}

func (f *fakeEventRepository) Cancel(_ context.Context, _ int) (int64, error) {
	f.cancelCalls++
	return f.notified, f.cancelErr
}

func (f *fakeEventRepository) GetUnofficialState(_ context.Context, _ int) (string, error) {
	f.stateCalls++
	if f.stateErr != nil {
		return "", f.stateErr
	}
	if f.state == "" {
		return event_model.UnofficialStateActive, nil
	}
	return f.state, nil
}

func (f *fakeEventRepository) Create(e event_model.Event, _ bool, award *xp_model.Award) (event_model.Event, error) {
	f.gotAward = award
	if f.created.ID != 0 {
		e.ID = f.created.ID
	}
	f.created = e
	return e, f.createErr
}

func (f *fakeEventRepository) CreateOrReplace(e event_model.Event) (event_model.Event, error) {
	return e, nil
}

func (f *fakeEventRepository) Update(_ int, e event_model.Event, _ bool) (event_model.Event, error) {
	f.updateCalls++
	f.updated = e
	return e, f.updateErr
}

func (f *fakeEventRepository) Delete(_ context.Context, _ int) error {
	f.deleteCalls++
	return f.deleteErr
}

func (f *fakeEventRepository) UpdateImage(_ context.Context, _ int, img string) error {
	f.updatedImg = img
	return f.updateImgErr
}

func (f *fakeEventRepository) Get(_ int) (event_model.Event, error) {
	return f.getEvent, f.getErr
}

func (f *fakeEventRepository) List(_ map[string]any) ([]event_model.Event, error) {
	return f.listEvents, f.listErr
}

func (f *fakeEventRepository) ListRecommended(_ context.Context, userID pgtype.UUID, pageSize, pageOffset int) ([]event_model.Event, error) {
	f.recommendedCalls++
	f.gotRecUserID = userID
	f.gotRecPageSize = pageSize
	f.gotRecPageOffset = pageOffset
	return f.recommendedEvents, f.recommendedErr
}

func (f *fakeEventRepository) GetPopular(_ int, _ int, excludeIDs ...int) ([]event_model.Event, error) {
	f.gotPopExcludeIDs = append([]int(nil), excludeIDs...)
	return nil, f.popularErr
}

func (f *fakeEventRepository) GetCategories() ([]event_model.Category, error) {
	return nil, nil
}

func (f *fakeEventRepository) GetCategory(_ int) (event_model.Category, error) {
	return event_model.Category{}, f.categoryErr
}

func (f *fakeEventRepository) ListMapEvents(_ context.Context, filter event_model.MapFilter) ([]event_model.MapEvent, error) {
	f.mapCalls++
	f.gotFilter = filter
	return f.mapEvents, f.mapErr
}

func (f *fakeEventRepository) Search(_ context.Context, query, lang string, pageNum, pageSize int) (event_model.SearchResult, error) {
	f.gotSearchQuery = query
	f.gotSearchLang = lang
	return event_model.SearchResult{
		Query:    query,
		Total:    1,
		PageNum:  pageNum,
		PageSize: pageSize,
		Events:   []event_model.Event{{ID: 1, Title: "Concert de Jazz"}},
	}, nil
}

func (f *fakeEventRepository) GetReceivedRatings(id int) ([]event_model.ReceivedRating, error) {
	return []event_model.ReceivedRating{}, nil
}

type mockS3Client struct {
	avatarURL string
	avatarErr error
	imageURL  string
	imageErr  error
}

func (m *mockS3Client) UploadAvatar(_ context.Context, _ string, _ string, _ string, _ io.Reader) (string, error) {
	return m.avatarURL, m.avatarErr
}

func (m *mockS3Client) UploadEventImage(_ context.Context, _ int, _ string, _ string, _ io.Reader) (string, error) {
	return m.imageURL, m.imageErr
}

func (m *mockS3Client) GetGenericImageURL(_ context.Context, category string) (string, error) {
	return "", nil
}

func (m *mockS3Client) DeleteAvatar(_ context.Context, _ string, _ string) error {
	return nil
}

func TestListMapEvents(t *testing.T) {
	_ = errors.New("db down")
	sample := []event_model.MapEvent{
		{
			Event:      event_model.Event{ID: 1, Title: "Concert", Latitude: 41.3874, Longitude: 2.1686},
			IsOfficial: true,
			HasFriends: true,
		},
	}

	tests := []struct {
		name      string
		filter    event_model.MapFilter
		repo      fakeEventRepository
		wantErr   error
		wantCalls int
	}{
		{
			name:      "valid box",
			filter:    event_model.MapFilter{MinLat: 41.0, MaxLat: 42.0, MinLng: 2.0, MaxLng: 3.0, UserID: validUserID},
			repo:      fakeEventRepository{mapEvents: sample},
			wantCalls: 1,
		},
		{
			name:      "invalid user id",
			filter:    event_model.MapFilter{MinLat: 41.0, MaxLat: 42.0, MinLng: 2.0, MaxLng: 3.0, UserID: "bad"},
			wantErr:   ErrInvalidUserID,
			wantCalls: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.repo
			svc := NewEventService(&repo, nil, nil, &mockS3Client{}, nil)
			got, err := svc.ListMapEvents(context.Background(), tt.filter)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if repo.mapCalls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", repo.mapCalls, tt.wantCalls)
			}
			if tt.wantErr == nil && len(got) != len(sample) {
				t.Errorf("got %d events, want %d", len(got), len(sample))
			}
		})
	}
}

func ptr(t time.Time) *time.Time { return &t }

func TestCreateUnofficialEvent(t *testing.T) {
	futureStart := time.Now().UTC().Add(24 * time.Hour)
	futureEnd := futureStart.Add(2 * time.Hour)
	pastStart := time.Now().UTC().Add(-24 * time.Hour)

	validEvent := event_model.Event{
		Title:       "Festa Major Popular",
		Description: "Activitats culturals i musicals",
		Categories:  []string{"Musica", "Festes"},
		StartDate:   &futureStart,
		EndDate:     &futureEnd,
		Latitude:    41.3851,
		Longitude:   2.1734,
	}

	tests := []struct {
		name    string
		userID  string
		event   event_model.Event
		wantErr error
	}{
		{
			name:   "valid unofficial event",
			userID: validUserID,
			event:  validEvent,
		},
		{
			name:    "blank title",
			userID:  validUserID,
			event:   event_model.Event{Title: "  ", Description: "Desc", Categories: []string{"C"}, StartDate: &futureStart},
			wantErr: ErrInvalidEventTitle,
		},
		{
			name:    "blank description",
			userID:  validUserID,
			event:   event_model.Event{Title: "Title", Description: "  ", Categories: []string{"C"}, StartDate: &futureStart},
			wantErr: ErrInvalidEventDescription,
		},
		{
			name:    "no categories",
			userID:  validUserID,
			event:   event_model.Event{Title: "Title", Description: "Desc", Categories: []string{}, StartDate: &futureStart},
			wantErr: ErrInvalidEventCategory,
		},
		{
			name:    "past start date violates R5",
			userID:  validUserID,
			event:   event_model.Event{Title: "Title", Description: "Desc", Categories: []string{"C"}, StartDate: &pastStart},
			wantErr: ErrInvalidEventDates,
		},
		{
			name:    "end date before start date violates R5",
			userID:  validUserID,
			event:   event_model.Event{Title: "Title", Description: "Desc", Categories: []string{"C"}, StartDate: &futureStart, EndDate: ptr(futureStart.AddDate(0, 0, -1))},
			wantErr: ErrInvalidEventDates,
		},
		{
			name:   "start date today at midnight is allowed",
			userID: validUserID,
			event: event_model.Event{
				Title: "Title", Description: "Desc", Categories: []string{"C"},
				StartDate: ptr(day(time.Now().UTC())),
			},
		},
		{
			name:    "end date on the start day before start time violates R5",
			userID:  validUserID,
			event:   event_model.Event{Title: "Title", Description: "Desc", Categories: []string{"C"}, StartDate: ptr(day(futureStart).Add(20 * time.Hour)), EndDate: ptr(day(futureStart).Add(10 * time.Hour))},
			wantErr: ErrInvalidEventDates,
		},
		{
			name:   "same day event with later end time preserves client schedule",
			userID: validUserID,
			event: event_model.Event{
				Title: "Title", Description: "Desc", Categories: []string{"C"},
				Schedule:  "  19.00 h · Obertura de portes a les 18.30 h  ",
				StartDate: ptr(day(futureStart).Add(18 * time.Hour)),
				EndDate: ptr(day(futureStart).Add(20*time.Hour + 30*time.Minute)),
			},
		},
		{
			name:   "equal start and end with empty schedule generates single time",
			userID: validUserID,
			event: event_model.Event{
				Title: "Title", Description: "Desc", Categories: []string{"C"},
				Schedule:  "   ",
				StartDate: ptr(day(futureStart).Add(18 * time.Hour)),
				EndDate: ptr(day(futureStart).Add(18 * time.Hour)),
			},
		},
		{
			name:    "invalid coordinates",
			userID:  validUserID,
			event:   event_model.Event{Title: "Title", Description: "Desc", Categories: []string{"C"}, StartDate: &futureStart, Latitude: 120},
			wantErr: ErrInvalidCoordinates,
		},
		{
			name:    "invalid user id",
			userID:  "not-uuid",
			event:   validEvent,
			wantErr: ErrInvalidUserID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := fakeEventRepository{}
			svc := NewEventService(&repo, nil, nil, &mockS3Client{}, nil)
			created, err := svc.CreateUnofficialEvent(context.Background(), tt.userID, tt.event)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if created.IsOfficial {
				t.Errorf("created event IsOfficial = true, want false")
			}
			if !created.Creator.Valid {
				t.Errorf("created event Creator.Valid = false, want true")
			}
			if created.DateCreated.IsZero() {
				t.Errorf("created event DateCreated is zero")
			}
			wantSchedule := strings.TrimSpace(tt.event.Schedule)
			if wantSchedule == "" {
				wantSchedule = formatUnofficialSchedule(tt.event.StartDate, tt.event.EndDate, language_model.Default)
			}
			if created.Schedule == "" || created.Schedule != wantSchedule {
				t.Errorf("created event Schedule = %q, want %q", created.Schedule, wantSchedule)
			}
			if repo.created.Schedule != wantSchedule {
				t.Errorf("repo created Schedule = %q, want %q", repo.created.Schedule, wantSchedule)
			}
		})
	}
}

func TestCreateUnofficialEventPassesAtomicXPAward(t *testing.T) {
	start := time.Now().UTC().Add(24 * time.Hour)
	repo := &fakeEventRepository{created: event_model.Event{ID: 99}}
	svc := NewEventService(repo, nil, nil, nil, nil)
	e := event_model.Event{Title: "Community event", Description: "A cultural event", Categories: []string{"Music"}, StartDate: &start}
	if _, err := svc.CreateUnofficialEvent(context.Background(), validUserID, e); err != nil {
		t.Fatal(err)
	}
	if repo.gotAward == nil || repo.gotAward.Action != "event_created" || repo.gotAward.Points != xp_model.PointsEventCreated {
		t.Fatalf("unexpected XP award: %+v", repo.gotAward)
	}
}

func TestUploadEventImage(t *testing.T) {
	tests := []struct {
		name        string
		eventID     int
		filename    string
		contentType string
		repo        fakeEventRepository
		s3Client    mockS3Client
		wantErr     error
		wantURL     string
	}{
		{
			name:        "successful poster upload",
			eventID:     10,
			filename:    "cartell.jpg",
			contentType: "image/jpeg",
			repo:        fakeEventRepository{getEvent: event_model.Event{ID: 10, Title: "Concert"}},
			s3Client:    mockS3Client{imageURL: "https://s3/events/10/poster.jpg"},
			wantURL:     "https://s3/events/10/poster.jpg",
		},
		{
			name:        "event not found",
			eventID:     99,
			filename:    "cartell.jpg",
			contentType: "image/jpeg",
			repo:        fakeEventRepository{getErr: event_repository.ErrEventNotFound},
			wantErr:     ErrEventNotFound,
		},
		{
			name:        "invalid content type",
			eventID:     10,
			filename:    "doc.pdf",
			contentType: "application/pdf",
			repo:        fakeEventRepository{getEvent: event_model.Event{ID: 10}},
			s3Client:    mockS3Client{imageErr: s3_client.ErrInvalidContentType},
			wantErr:     ErrInvalidContentType,
		},
		{
			name:        "storage not configured",
			eventID:     10,
			filename:    "cartell.jpg",
			contentType: "image/jpeg",
			repo:        fakeEventRepository{getEvent: event_model.Event{ID: 10}},
			s3Client:    mockS3Client{imageErr: s3_client.ErrStorageNotConfigured},
			wantErr:     ErrImageStorageUnavailable,
		},
		{
			name:        "storage error",
			eventID:     10,
			filename:    "cartell.jpg",
			contentType: "image/jpeg",
			repo:        fakeEventRepository{getEvent: event_model.Event{ID: 10}},
			s3Client:    mockS3Client{imageErr: s3_client.ErrUploadFailed},
			wantErr:     ErrImageUploadFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.repo
			s3 := tt.s3Client
			svc := NewEventService(&repo, nil, nil, &s3, nil)

			url, err := svc.UploadEventImage(context.Background(), tt.eventID, tt.filename, tt.contentType, strings.NewReader("image-bytes"))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if url != "" || repo.updatedImg != "" {
					t.Errorf("url = %q, repo updatedImg = %q; the event must keep its image when the upload fails", url, repo.updatedImg)
				}
				return
			}
			if url != tt.wantURL {
				t.Errorf("url = %q, want %q", url, tt.wantURL)
			}
			if repo.updatedImg != tt.wantURL {
				t.Errorf("repo updatedImg = %q, want %q", repo.updatedImg, tt.wantURL)
			}
		})
	}
}

func TestSearchEvents(t *testing.T) {
	repo := &fakeEventRepository{}
	svc := NewEventService(repo, nil, nil, nil, nil)

	// Empty query returns 0 total
	res, err := svc.SearchEvents(context.Background(), "", "ca", 0, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Total != 0 || len(res.Events) != 0 {
		t.Errorf("expected empty search result, got %+v", res)
	}

	// Non-empty query forwards trimmed query and language
	res, err = svc.SearchEvents(context.Background(), "  concierto  ", "es", 0, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Total != 1 || len(res.Events) != 1 {
		t.Errorf("unexpected search result: %+v", res)
	}
	if repo.gotSearchQuery != "concierto" || repo.gotSearchLang != "es" {
		t.Errorf("repo.Search called with (%q, %q), want (%q, %q)", repo.gotSearchQuery, repo.gotSearchLang, "concierto", "es")
	}

	// Empty or unknown language defaults to ca
	_, err = svc.SearchEvents(context.Background(), "exposicio", "", 0, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.gotSearchLang != "ca" {
		t.Errorf("empty lang normalized to %q, want %q", repo.gotSearchLang, "ca")
	}
}

var errStateRead = errors.New("db down")

func TestUpdateUnofficialEvent(t *testing.T) {
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	createdAt := time.Now().UTC().Add(-48 * time.Hour)
	createdToday := day(time.Now().UTC()).Add(23*time.Hour + 59*time.Minute)
	stored := event_model.Event{ID: 7, Title: "Taller", Schedule: "Antic horari", Creator: creator, DateCreated: &createdAt}

	changes := event_model.Event{
		Title:       "Taller de Teatre",
		Description: "Nova descripció",
		Schedule:    "Horari enviat pel client",
		Categories:  []string{"Teatre"},
		StartDate:   ptr(time.Now().UTC().Add(24 * time.Hour)),
		EndDate:     ptr(time.Now().UTC().Add(26 * time.Hour)),
	}

	tests := []struct {
		name        string
		stored      event_model.Event
		getErr      error
		state       string
		stateErr    error
		changes     event_model.Event
		updateErr   error
		wantErr     error
		wantUpdates int
	}{
		{
			name:        "valid update keeps creator and creation date",
			stored:      stored,
			changes:     changes,
			wantUpdates: 1,
		},
		{
			name:   "R5 is checked against the creation date",
			stored: stored,
			changes: event_model.Event{
				Title: "Taller", Description: "Desc", Categories: []string{"C"},
				StartDate: ptr(time.Now().UTC().Add(-24 * time.Hour)),
			},
			wantUpdates: 1,
		},
		{
			name:   "start date before the creation date violates R5",
			stored: stored,
			changes: event_model.Event{
				Title: "Taller", Description: "Desc", Categories: []string{"C"},
				StartDate: ptr(createdAt.Add(-24 * time.Hour)),
			},
			wantErr: ErrInvalidEventDates,
		},
		{
			// The database returns the start date at midnight, so an event created today keeps being editable
			name: "event created today that starts today",
			stored: event_model.Event{
				ID: 7, Title: "Taller", Creator: creator, DateCreated: &createdToday,
			},
			changes: event_model.Event{
				Title: "Taller", Description: "Desc", Categories: []string{"C"},
				StartDate: ptr(day(createdToday)),
			},
			wantUpdates: 1,
		},
		{
			name:    "blank title",
			stored:  stored,
			changes: event_model.Event{Title: " ", Description: "Desc", Categories: []string{"C"}, StartDate: changes.StartDate},
			wantErr: ErrInvalidEventTitle,
		},
		{
			name:    "official event",
			stored:  event_model.Event{ID: 7, Title: "Festa Major", Code: 1, IsOfficial: true},
			changes: changes,
			wantErr: ErrInvalidEvent,
		},
		{
			name:    "event not found",
			getErr:  event_repository.ErrEventNotFound,
			changes: changes,
			wantErr: ErrEventNotFound,
		},
		{
			name:    "withdrawn event cannot be modified",
			stored:  stored,
			state:   event_model.UnofficialStateWithdrawn,
			changes: changes,
			wantErr: ErrEventNotActive,
		},
		{
			// The state is checked before the fields, so the answer does not depend on the body
			name:   "withdrawn event with invalid changes is still not active",
			stored: stored,
			state:  event_model.UnofficialStateWithdrawn,
			changes: event_model.Event{
				Title: "Taller", Description: "Desc", Categories: []string{"C"},
				StartDate: ptr(createdAt.Add(-24 * time.Hour)),
			},
			wantErr: ErrEventNotActive,
		},
		{
			name:     "state of an event deleted in the meantime",
			stored:   stored,
			stateErr: event_repository.ErrEventNotFound,
			changes:  changes,
			wantErr:  ErrEventNotFound,
		},
		{
			name:     "error reading the state",
			stored:   stored,
			stateErr: errStateRead,
			changes:  changes,
			wantErr:  errStateRead,
		},
		{
			name:        "event deleted while updating",
			stored:      stored,
			changes:     changes,
			updateErr:   event_repository.ErrEventNotFound,
			wantErr:     ErrEventNotFound,
			wantUpdates: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := fakeEventRepository{getEvent: tt.stored, getErr: tt.getErr, updateErr: tt.updateErr, state: tt.state, stateErr: tt.stateErr}
			svc := NewEventService(&repo, nil, nil, nil, nil)
			updated, err := svc.UpdateUnofficialEvent(context.Background(), 7, tt.changes)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if repo.updateCalls != tt.wantUpdates {
				t.Fatalf("repository updates = %d, want %d", repo.updateCalls, tt.wantUpdates)
			}
			if tt.wantErr != nil {
				return
			}
			if updated.ID != 7 || updated.IsOfficial {
				t.Errorf("updated event id/official = %d/%v, want 7/false", updated.ID, updated.IsOfficial)
			}
			if repo.updated.Creator != creator || !repo.updated.DateCreated.Equal(*tt.stored.DateCreated) {
				t.Errorf("creator or creation date changed: %v %v", repo.updated.Creator, repo.updated.DateCreated)
			}
			wantSchedule := strings.TrimSpace(tt.changes.Schedule)
			if wantSchedule == "" {
				wantSchedule = formatUnofficialSchedule(tt.changes.StartDate, tt.changes.EndDate, language_model.Default)
			}
			if updated.Schedule == "" || updated.Schedule != wantSchedule {
				t.Errorf("updated event Schedule = %q, want %q", updated.Schedule, wantSchedule)
			}
			if repo.updated.Schedule != wantSchedule {
				t.Errorf("repo updated Schedule = %q, want %q", repo.updated.Schedule, wantSchedule)
			}
		})
	}
}

func TestUpdateOfficialEventDoesNotReadTheState(t *testing.T) {
	repo := fakeEventRepository{getEvent: event_model.Event{ID: 7, Title: "Festa Major", Code: 1, IsOfficial: true}}
	svc := NewEventService(&repo, nil, nil, nil, nil)

	_, err := svc.UpdateUnofficialEvent(context.Background(), 7, event_model.Event{Title: "x"})
	if !errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("error = %v, want ErrInvalidEvent", err)
	}
	if repo.stateCalls != 0 {
		t.Errorf("state reads = %d, want 0", repo.stateCalls)
	}
}

func TestUpdateUnofficialEventImage(t *testing.T) {
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	stored := event_model.Event{
		ID: 7, Title: "Taller", Creator: creator, DateCreated: ptr(time.Now().UTC()),
		Images: "https://s3/events/7/poster.jpg",
	}

	tests := []struct {
		name      string
		images    string
		wantImage string
	}{
		{name: "body without image keeps the uploaded one", images: "", wantImage: stored.Images},
		{name: "body with image replaces it", images: "https://s3/events/7/new.jpg", wantImage: "https://s3/events/7/new.jpg"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := fakeEventRepository{getEvent: stored}
			svc := NewEventService(&repo, nil, nil, nil, nil)
			changes := event_model.Event{
				Title: "Taller", Description: "Desc", Categories: []string{"C"},
				StartDate: ptr(time.Now().UTC().Add(24 * time.Hour)), Images: tt.images,
			}
			if _, err := svc.UpdateUnofficialEvent(context.Background(), 7, changes); err != nil {
				t.Fatal(err)
			}
			if repo.updated.Images != tt.wantImage {
				t.Errorf("images = %q, want %q", repo.updated.Images, tt.wantImage)
			}
		})
	}
}

func TestDeleteUnofficialEvent(t *testing.T) {
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	stored := event_model.Event{ID: 7, Title: "Taller", Creator: creator, DateCreated: ptr(time.Now().UTC())}

	tests := []struct {
		name        string
		stored      event_model.Event
		getErr      error
		deleteErr   error
		wantErr     error
		wantDeletes int
	}{
		{
			name:        "unofficial event is deleted",
			stored:      stored,
			wantDeletes: 1,
		},
		{
			name:    "official event",
			stored:  event_model.Event{ID: 7, Title: "Festa Major", Code: 1, IsOfficial: true},
			wantErr: ErrInvalidEvent,
		},
		{
			name:    "event not found",
			getErr:  event_repository.ErrEventNotFound,
			wantErr: ErrEventNotFound,
		},
		{
			name:        "event already deleted",
			stored:      stored,
			deleteErr:   event_repository.ErrEventNotFound,
			wantErr:     ErrEventNotFound,
			wantDeletes: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := fakeEventRepository{getEvent: tt.stored, getErr: tt.getErr, deleteErr: tt.deleteErr}
			svc := NewEventService(&repo, nil, nil, nil, nil)
			err := svc.DeleteUnofficialEvent(context.Background(), 7)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if repo.deleteCalls != tt.wantDeletes {
				t.Errorf("repository deletes = %d, want %d", repo.deleteCalls, tt.wantDeletes)
			}
		})
	}
}

func TestListErrorsAreTranslated(t *testing.T) {
	invalid := fmt.Errorf("list events: %w: pageNum", event_repository.ErrInvalidFilter)
	repo := fakeEventRepository{
		listErr:     invalid,
		popularErr:  invalid,
		categoryErr: fmt.Errorf("get category 9: %w", event_repository.ErrCategoryNotFound),
	}
	svc := NewEventService(&repo, nil, nil, nil, nil)

	if _, err := svc.ListEvents(map[string]any{}); !errors.Is(err, ErrInvalidFilter) {
		t.Errorf("ListEvents error = %v, want %v", err, ErrInvalidFilter)
	}
	if _, err := svc.GetPopularEvents(-1, 0); !errors.Is(err, ErrInvalidFilter) {
		t.Errorf("GetPopularEvents error = %v, want %v", err, ErrInvalidFilter)
	}
	if _, err := svc.GetCategory(9); !errors.Is(err, ErrCategoryNotFound) {
		t.Errorf("GetCategory error = %v, want %v", err, ErrCategoryNotFound)
	}
}

func TestGetRecommendedEvents(t *testing.T) {
	t.Run("forwards parsed UUID and pagination offset to repository", func(t *testing.T) {
		want := []event_model.Event{
			{ID: 40, Title: "Concert", Categories: []string{"Música"}},
			{ID: 10, Title: "Exposició", Categories: []string{"Exposicions"}},
		}
		repo := fakeEventRepository{recommendedEvents: want}
		svc := NewEventService(&repo, nil, nil, nil, nil)

		got, err := svc.GetRecommendedEvents(context.Background(), strings.ToUpper(validUserID), 15, 2)
		if err != nil {
			t.Fatal(err)
		}
		if repo.recommendedCalls != 1 {
			t.Fatalf("ListRecommended calls = %d, want 1", repo.recommendedCalls)
		}
		wantUUID, _ := pgtype.UUID{}, error(nil)
		if err := wantUUID.Scan(validUserID); err != nil {
			t.Fatal(err)
		}
		if repo.gotRecUserID != wantUUID {
			t.Errorf("userID = %v, want %v", repo.gotRecUserID, wantUUID)
		}
		if repo.gotRecPageSize != 15 || repo.gotRecPageOffset != 30 {
			t.Errorf("pagination = (%d, %d), want (15, 30)", repo.gotRecPageSize, repo.gotRecPageOffset)
		}
		if len(got) != 2 || got[0].ID != 40 || got[1].ID != 10 {
			t.Fatalf("got = %+v, want %+v", got, want)
		}
	})

	t.Run("nil repository slice returns non-nil empty slice", func(t *testing.T) {
		repo := fakeEventRepository{recommendedEvents: nil}
		svc := NewEventService(&repo, nil, nil, nil, nil)

		got, err := svc.GetRecommendedEvents(context.Background(), validUserID, 20, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("got = %#v, want empty non-nil slice", got)
		}
	})

	t.Run("int32 offset overflow returns empty slice without calling repository", func(t *testing.T) {
		repo := fakeEventRepository{}
		svc := NewEventService(&repo, nil, nil, nil, nil)

		got, err := svc.GetRecommendedEvents(context.Background(), validUserID, 1000, 3000000)
		if err != nil {
			t.Fatal(err)
		}
		if repo.recommendedCalls != 0 {
			t.Fatalf("ListRecommended calls = %d, want 0", repo.recommendedCalls)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("got = %#v, want empty non-nil slice", got)
		}
	})

	t.Run("invalid parameters", func(t *testing.T) {
		repo := fakeEventRepository{}
		svc := NewEventService(&repo, nil, nil, nil, nil)
		cases := []struct {
			name     string
			userID   string
			pageSize int
			pageNum  int
			wantErr  error
		}{
			{"invalid user id", "not-a-uuid", 10, 0, ErrInvalidUserID},
			{"zero page size", validUserID, 0, 0, ErrInvalidFilter},
			{"negative page size", validUserID, -5, 0, ErrInvalidFilter},
			{"negative page num", validUserID, 10, -1, ErrInvalidFilter},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := svc.GetRecommendedEvents(context.Background(), tc.userID, tc.pageSize, tc.pageNum)
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v, want %v", err, tc.wantErr)
				}
			})
		}
		if repo.recommendedCalls != 0 {
			t.Fatalf("ListRecommended calls = %d, want 0", repo.recommendedCalls)
		}
	})

	t.Run("repository error propagation", func(t *testing.T) {
		dbErr := errors.New("db error")
		repo := fakeEventRepository{recommendedErr: dbErr}
		svc := NewEventService(&repo, nil, nil, nil, nil)

		if _, err := svc.GetRecommendedEvents(context.Background(), validUserID, 10, 0); !errors.Is(err, dbErr) {
			t.Fatalf("error = %v, want %v", err, dbErr)
		}
	})
}

type fakeUserRepository struct {
	user_repository.Repository
	user        user_model.User
	userErr     error
	settings    user_model.Settings
	settingsErr error
	getCalls    int
	reliability *float32
	relErr      error
}

func (f *fakeUserRepository) GetByID(_ context.Context, _ pgtype.UUID) (user_model.User, error) {
	f.getCalls++
	return f.user, f.userErr
}

func (f *fakeUserRepository) GetSettings(_ context.Context, _ int) (user_model.Settings, error) {
	return f.settings, f.settingsErr
}

func TestGetEvent_CreatorReliability(t *testing.T) {
	var creatorUUID pgtype.UUID
	if err := creatorUUID.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	rel := float32(4.2)
	name := "Marc Vila"
	username := "marcvila"

	tests := []struct {
		name            string
		event           event_model.Event
		userRepo        *fakeUserRepository
		wantName        *string
		wantReliability *float32
	}{
		{
			name: "official event returns null creator-name and creator-reliability",
			event: event_model.Event{
				ID:         1,
				Code:       1001,
				IsOfficial: true,
				Title:      "Festa Major",
			},
			userRepo: &fakeUserRepository{
				user:        user_model.User{ID: creatorUUID, Name: name, Username: username},
				reliability: &rel,
			},
			wantName:        nil,
			wantReliability: nil,
		},
		{
			name: "community event with rating returns creator-name and creator-reliability",
			event: event_model.Event{
				ID:         2,
				IsOfficial: false,
				Title:      "Taller de Jazz",
				Creator:    creatorUUID,
			},
			userRepo: &fakeUserRepository{
				user:        user_model.User{ID: creatorUUID, Name: name, Username: username, Rating: &rel},
				reliability: &rel,
			},
			wantName:        &name,
			wantReliability: &rel,
		},
		{
			name: "community event with no ratings returns creator-name (falls back to username) and null reliability",
			event: event_model.Event{
				ID:         3,
				IsOfficial: false,
				Title:      "Caminada Popular",
				Creator:    creatorUUID,
			},
			userRepo: &fakeUserRepository{
				user:        user_model.User{ID: creatorUUID, Name: "", Username: username},
				reliability: nil,
			},
			wantName:        &username,
			wantReliability: nil,
		},
		{
			name: "creator lookup errors still return the event with null creator fields",
			event: event_model.Event{
				ID:         4,
				IsOfficial: false,
				Title:      "Cinema a la fresca",
				Creator:    creatorUUID,
			},
			userRepo: &fakeUserRepository{
				userErr: errors.New("db down"),
				relErr:  errors.New("db down"),
			},
			wantName:        nil,
			wantReliability: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := fakeEventRepository{getEvent: tt.event}
			svc := NewEventService(&repo, nil, nil, nil, nil).WithUserRepository(tt.userRepo)
			got, err := svc.GetEvent(tt.event.ID)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if (got.CreatorName == nil) != (tt.wantName == nil) || (tt.wantName != nil && *got.CreatorName != *tt.wantName) {
				t.Errorf("CreatorName = %v, want %v", got.CreatorName, tt.wantName)
			}
			if (got.CreatorReliability == nil) != (tt.wantReliability == nil) || (tt.wantReliability != nil && *got.CreatorReliability != *tt.wantReliability) {
				t.Errorf("CreatorReliability = %v, want %v", got.CreatorReliability, tt.wantReliability)
			}
		})
	}
}

func TestCancelUnofficialEvent(t *testing.T) {
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	today := time.Now().UTC()
	upcoming := event_model.Event{ID: 7, Title: "Taller", Creator: creator, StartDate: ptr(today.AddDate(0, 0, 3))}

	tests := []struct {
		name         string
		stored       event_model.Event
		getErr       error
		state        string
		stateErr     error
		notified     int64
		cancelErr    error
		wantErr      error
		wantCancels  int
		wantNotified int64
	}{
		{name: "active event is cancelled and its sign ups notified", stored: upcoming, notified: 4, wantCancels: 1, wantNotified: 4},
		{name: "event without sign ups", stored: upcoming, wantCancels: 1},
		{name: "event in progress can be cancelled", stored: event_model.Event{ID: 7, Creator: creator, StartDate: ptr(today.AddDate(0, 0, -1)), EndDate: ptr(today.AddDate(0, 0, 1))}, wantCancels: 1},
		{name: "event that ends today can be cancelled", stored: event_model.Event{ID: 7, Creator: creator, StartDate: &today}, wantCancels: 1},
		{name: "official event", stored: event_model.Event{ID: 7, Title: "Festa Major", Code: 1, IsOfficial: true}, wantErr: ErrInvalidEvent},
		{name: "event not found", getErr: event_repository.ErrEventNotFound, wantErr: ErrEventNotFound},
		{name: "finished event", stored: event_model.Event{ID: 7, Creator: creator, StartDate: ptr(today.AddDate(0, 0, -5)), EndDate: ptr(today.AddDate(0, 0, -1))}, wantErr: ErrEventFinished},
		{name: "finished event without end date", stored: event_model.Event{ID: 7, Creator: creator, StartDate: ptr(today.AddDate(0, 0, -1))}, wantErr: ErrEventFinished},
		{name: "already cancelled", stored: upcoming, state: event_model.UnofficialStateCancelled, wantErr: ErrEventNotActive},
		{name: "withdrawn event", stored: upcoming, state: event_model.UnofficialStateWithdrawn, wantErr: ErrEventNotActive},
		{name: "state not found", stored: upcoming, stateErr: event_repository.ErrEventNotFound, wantErr: ErrEventNotFound},
		{name: "cancelled meanwhile by another request", stored: upcoming, cancelErr: event_repository.ErrEventNotActive, wantErr: ErrEventNotActive, wantCancels: 1},
		{name: "deleted meanwhile", stored: upcoming, cancelErr: event_repository.ErrEventNotFound, wantErr: ErrEventNotFound, wantCancels: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := fakeEventRepository{getEvent: tt.stored, getErr: tt.getErr, state: tt.state, stateErr: tt.stateErr, notified: tt.notified, cancelErr: tt.cancelErr}
			svc := NewEventService(&repo, nil, nil, nil, nil)
			got, err := svc.CancelUnofficialEvent(context.Background(), 7)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if repo.cancelCalls != tt.wantCancels {
				t.Errorf("repository cancels = %d, want %d", repo.cancelCalls, tt.wantCancels)
			}
			if tt.wantErr != nil {
				return
			}
			want := event_model.Cancellation{EventID: 7, State: event_model.UnofficialStateCancelled, NotifiedUsers: tt.wantNotified}
			if got != want {
				t.Errorf("cancellation = %+v, want %+v", got, want)
			}
		})
	}
}

func TestCancelledEventCannotBeUpdated(t *testing.T) {
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	repo := fakeEventRepository{getEvent: event_model.Event{ID: 7, Creator: creator}, state: event_model.UnofficialStateCancelled}
	svc := NewEventService(&repo, nil, nil, nil, nil)
	if _, err := svc.UpdateUnofficialEvent(context.Background(), 7, event_model.Event{Title: "Nou títol"}); !errors.Is(err, ErrEventNotActive) {
		t.Fatalf("error = %v, want ErrEventNotActive", err)
	}
	if repo.updateCalls != 0 {
		t.Errorf("repository updates = %d, want 0", repo.updateCalls)
	}
}

func TestFormatUnofficialSchedule(t *testing.T) {
	minusFive := time.FixedZone("UTC-5", -5*3600)

	tests := []struct {
		name  string
		start *time.Time
		end   *time.Time
		lang  string
		want  string
	}{
		{
			name:  "same day in winter CET (ca)",
      start: ptr(time.Date(2027, 1, 15, 17, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 1, 15, 19, 30, 0, 0, time.UTC)),
			lang:  language_model.Catalan,
			want:  "De 18:00 a 20:30",
		},
		{
			name:  "same day in winter CET (es)",
      start: ptr(time.Date(2027, 1, 15, 17, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 1, 15, 19, 30, 0, 0, time.UTC)),
			lang:  language_model.Spanish,
			want:  "De 18:00 a 20:30",
		},
		{
			name:  "same day in winter CET (en)",
      start: ptr(time.Date(2027, 1, 15, 17, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 1, 15, 19, 30, 0, 0, time.UTC)),
			lang:  language_model.English,
			want:  "From 18:00 to 20:30",
		},
		{
			name:  "same day in summer CEST (ca)",
      start: ptr(time.Date(2027, 7, 15, 16, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 7, 15, 18, 45, 0, 0, time.UTC)),
			lang:  language_model.Catalan,
			want:  "De 18:00 a 20:45",
		},
		{
			name:  "multi-day event (ca)",
      start: ptr(time.Date(2027, 6, 10, 16, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 6, 12, 20, 0, 0, 0, time.UTC)),
			lang:  language_model.Catalan,
			want:  "Des del dia 10/06/2027 a les 18:00 fins el 12/06/2027 a les 22:00",
		},
		{
			name:  "multi-day event (es)",
      start: ptr(time.Date(2027, 6, 10, 16, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 6, 12, 20, 0, 0, 0, time.UTC)),
			lang:  language_model.Spanish,
			want:  "Desde el 10/06/2027 a las 18:00 hasta el 12/06/2027 a las 22:00",
		},
		{
			name:  "multi-day event (en)",
      start: ptr(time.Date(2027, 6, 10, 16, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 6, 12, 20, 0, 0, 0, time.UTC)),
			lang:  language_model.English,
			want:  "From 10/06/2027 at 18:00 to 12/06/2027 at 22:00",
		},
		{
			name:  "same UTC day but crosses midnight in Madrid CET",
      start: ptr(time.Date(2027, 1, 15, 22, 30, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 1, 15, 23, 30, 0, 0, time.UTC)),
			lang:  language_model.Catalan,
			want:  "Des del dia 15/01/2027 a les 23:30 fins el 16/01/2027 a les 00:30",
		},
		{
			name:  "different UTC days but same local day in Madrid CEST",
      start: ptr(time.Date(2027, 7, 15, 22, 30, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 7, 16, 0, 30, 0, 0, time.UTC)),
			lang:  language_model.Catalan,
			want:  "De 00:30 a 02:30",
		},
		{
			name:  "no end date (ca)",
      start: ptr(time.Date(2027, 1, 15, 17, 0, 0, 0, time.UTC)),
			lang:  language_model.Catalan,
			want:  "A les 18:00",
		},
		{
			name:  "no end date (es)",
      start: ptr(time.Date(2027, 1, 15, 17, 0, 0, 0, time.UTC)),
			lang:  language_model.Spanish,
			want:  "A las 18:00",
		},
		{
			name:  "no end date (en)",
      start: ptr(time.Date(2027, 1, 15, 17, 0, 0, 0, time.UTC)),
			lang:  language_model.English,
			want:  "At 18:00",
		},
		{
			name:  "equal start and end does not repeat time (ca)",
      start: ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
			lang:  language_model.Catalan,
			want:  "A les 19:00",
		},
		{
			name:  "equal start and end does not repeat time (es)",
      start: ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
			lang:  language_model.Spanish,
			want:  "A las 19:00",
		},
		{
			name:  "equal start and end does not repeat time (en)",
      start: ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
			lang:  language_model.English,
			want:  "At 19:00",
		},
		{
			name:  "same local minute with different seconds does not repeat time",
      start: ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
      end:   ptr(time.Date(2027, 1, 15, 18, 0, 45, 0, time.UTC)),
			lang:  language_model.Catalan,
			want:  "A les 19:00",
		},
		{
			name:  "non-UTC input timezone converted to Europe/Madrid",
      start: ptr(time.Date(2027, 1, 15, 12, 0, 0, 0, minusFive)),
      end:   ptr(time.Date(2027, 1, 15, 14, 30, 0, 0, minusFive)),
			lang:  language_model.Catalan,
			want:  "De 18:00 a 20:30",
		},
		{
			name:  "unknown language defaults to Catalan",
      start: ptr(time.Date(2027, 1, 15, 17, 0, 0, 0, time.UTC)),
			lang:  "fr",
			want:  "A les 18:00",
		},
		{
			name: "zero start date returns empty string",
			lang: language_model.English,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatUnofficialSchedule(tt.start, tt.end, tt.lang); got != tt.want {
				t.Errorf("formatUnofficialSchedule(%v, %v, %q) = %q, want %q", tt.start, tt.end, tt.lang, got, tt.want)
			}
		})
	}
}

func TestUnofficialEventScheduleLanguageAndNotePreservation(t *testing.T) {
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)
	laterEnd := time.Date(2027, 1, 15, 20, 30, 0, 0, time.UTC)
	createdAt := time.Now().UTC().Add(-24 * time.Hour)

	tests := []struct {
		name           string
		schedule       string
		end            *time.Time
		userRepo       *fakeUserRepository
		wantSchedule   string
		wantUserLookup bool
	}{
		{
			name:           "preserves user schedule note without querying user language",
			schedule:       "19.00 h · Obertura de portes a les 18:30",
			end:            ptr(start),
			userRepo:       &fakeUserRepository{user: user_model.User{ID: creator, Settings: 1}, settings: user_model.Settings{Language: language_model.English}},
			wantSchedule:   "19.00 h · Obertura de portes a les 18:30",
			wantUserLookup: false,
		},
		{
			name:           "empty schedule with equal start and end uses English creator language",
			schedule:       "",
			end:            ptr(start),
			userRepo:       &fakeUserRepository{user: user_model.User{ID: creator, Settings: 1}, settings: user_model.Settings{Language: language_model.English}},
			wantSchedule:   "At 19:00",
			wantUserLookup: true,
		},
		{
			name:           "empty schedule with same-day range uses English creator language",
			schedule:       "",
			end:            ptr(laterEnd),
			userRepo:       &fakeUserRepository{user: user_model.User{ID: creator, Settings: 1}, settings: user_model.Settings{Language: language_model.English}},
			wantSchedule:   "From 19:00 to 21:30",
			wantUserLookup: true,
		},
		{
			name:           "empty schedule with no end uses Spanish creator language",
			schedule:       "",
			userRepo:       &fakeUserRepository{user: user_model.User{ID: creator, Settings: 1}, settings: user_model.Settings{Language: language_model.Spanish}},
			wantSchedule:   "A las 19:00",
			wantUserLookup: true,
		},
		{
			name:           "falls back to Catalan when settings lookup fails",
			schedule:       "",
			end:            ptr(start),
			userRepo:       &fakeUserRepository{user: user_model.User{ID: creator, Settings: 1}, settingsErr: errors.New("db down")},
			wantSchedule:   "A les 19:00",
			wantUserLookup: true,
		},
		{
			name:           "falls back to Catalan when user lookup fails",
			schedule:       "",
			end:            ptr(start),
			userRepo:       &fakeUserRepository{userErr: errors.New("db down")},
			wantSchedule:   "A les 19:00",
			wantUserLookup: true,
		},
		{
			name:           "falls back to Catalan when settings language is invalid",
			schedule:       "",
			end:            ptr(start),
			userRepo:       &fakeUserRepository{user: user_model.User{ID: creator, Settings: 1}, settings: user_model.Settings{Language: "de"}},
			wantSchedule:   "A les 19:00",
			wantUserLookup: true,
		},
	}

	for _, tt := range tests {
		t.Run("create/"+tt.name, func(t *testing.T) {
			userRepo := *tt.userRepo
			repo := &fakeEventRepository{}
			svc := NewEventService(repo, nil, nil, nil, nil).WithUserRepository(&userRepo)

			created, err := svc.CreateUnofficialEvent(context.Background(), validUserID, event_model.Event{
				Title:       "Jazz Night",
				Description: "Live music",
				Categories:  []string{"Música"},
				Schedule:    tt.schedule,
				StartDate:   &start,
				EndDate:     tt.end,
			})
			if err != nil {
				t.Fatalf("CreateUnofficialEvent: %v", err)
			}
			if created.Schedule != tt.wantSchedule {
				t.Errorf("created.Schedule = %q, want %q", created.Schedule, tt.wantSchedule)
			}
			if repo.created.Schedule != tt.wantSchedule {
				t.Errorf("repo.created.Schedule = %q, want %q", repo.created.Schedule, tt.wantSchedule)
			}
			if (userRepo.getCalls > 0) != tt.wantUserLookup {
				t.Errorf("userRepo.GetByID calls = %d, want lookup=%v", userRepo.getCalls, tt.wantUserLookup)
			}
		})

		t.Run("update/"+tt.name, func(t *testing.T) {
			userRepo := *tt.userRepo
			repo := &fakeEventRepository{
				getEvent: event_model.Event{
					ID:          7,
					Title:       "Jazz Night",
					Schedule:    "Old schedule",
					Creator:     creator,
					DateCreated: &createdAt,
				},
			}
			svc := NewEventService(repo, nil, nil, nil, nil).WithUserRepository(&userRepo)

			updated, err := svc.UpdateUnofficialEvent(context.Background(), 7, event_model.Event{
				Title:       "Jazz Night",
				Description: "Updated live music",
				Categories:  []string{"Música"},
				Schedule:    tt.schedule,
				StartDate:   &start,
				EndDate:     tt.end,
			})
			if err != nil {
				t.Fatalf("UpdateUnofficialEvent: %v", err)
			}
			if updated.Schedule != tt.wantSchedule {
				t.Errorf("updated.Schedule = %q, want %q", updated.Schedule, tt.wantSchedule)
			}
			if repo.updated.Schedule != tt.wantSchedule {
				t.Errorf("repo.updated.Schedule = %q, want %q", repo.updated.Schedule, tt.wantSchedule)
			}
			if (userRepo.getCalls > 0) != tt.wantUserLookup {
				t.Errorf("userRepo.GetByID calls = %d, want lookup=%v", userRepo.getCalls, tt.wantUserLookup)
			}
		})
	}
}

func TestGetPopularEvents_ForwardsExcludeIDs(t *testing.T) {
	repo := &fakeEventRepository{}
	svc := NewEventService(repo, nil, nil, nil, nil)
	if _, err := svc.GetPopularEvents(5, 0, 970, 971); err != nil {
		t.Fatalf("GetPopularEvents: %v", err)
	}
	if len(repo.gotPopExcludeIDs) != 2 || repo.gotPopExcludeIDs[0] != 970 || repo.gotPopExcludeIDs[1] != 971 {
		t.Errorf("repo received excludeIDs = %v, want [970 971]", repo.gotPopExcludeIDs)
	}
}

type fakeGencatClient struct {
	pages [][]event_model.Event
}

func (f *fakeGencatClient) FetchEvents(_ context.Context, pageNumber int, _ int) ([]event_model.Event, error) {
	if pageNumber <= 0 || pageNumber > len(f.pages) {
		return nil, nil
	}
	return f.pages[pageNumber-1], nil
}

type recordingTranslationWarmer struct {
	batches [][]event_model.Event
}

func (r *recordingTranslationWarmer) WarmEvents(_ context.Context, events []event_model.Event) {
	cp := make([]event_model.Event, len(events))
	copy(cp, events)
	r.batches = append(r.batches, cp)
}

func TestTranslationWarmerCalledOnIngestionAndUnofficialWrites(t *testing.T) {
	var creator pgtype.UUID
	if err := creator.Scan(validUserID); err != nil {
		t.Fatal(err)
	}
	gencat := &fakeGencatClient{
		pages: [][]event_model.Event{
			{{ID: 101, Code: 1001, Title: "Concert"}, {ID: 102, Code: 1002, Title: "Teatre"}},
		},
	}
	repo := &fakeEventRepository{
		created:  event_model.Event{ID: 201},
		getEvent: event_model.Event{ID: 201, Title: "Antic", Creator: creator, DateCreated: ptr(time.Now().UTC().Add(-24 * time.Hour))},
	}
	warmer := &recordingTranslationWarmer{}
	svc := NewEventService(repo, nil, gencat, nil, nil).WithTranslationWarmer(warmer)

	if err := svc.LoadOfficialEvents(context.Background(), 10); err != nil {
		t.Fatalf("LoadOfficialEvents: %v", err)
	}
	if len(warmer.batches) != 1 || len(warmer.batches[0]) != 2 || warmer.batches[0][0].ID != 101 {
		t.Fatalf("expected 1 warmed ingestion batch with 2 events, got %+v", warmer.batches)
	}

	start := time.Now().UTC().Add(24 * time.Hour)
	created, err := svc.CreateUnofficialEvent(context.Background(), validUserID, event_model.Event{
		Title:       "Taller nou",
		Description: "Descripció",
		Categories:  []string{"Art"},
		StartDate:   &start,
	})
	if err != nil {
		t.Fatalf("CreateUnofficialEvent: %v", err)
	}
	if len(warmer.batches) != 2 || len(warmer.batches[1]) != 1 || warmer.batches[1][0].ID != created.ID {
		t.Fatalf("expected warmed created event, got %+v", warmer.batches)
	}

	updated, err := svc.UpdateUnofficialEvent(context.Background(), 201, event_model.Event{
		Title:       "Taller editat",
		Description: "Descripció nova",
		Categories:  []string{"Art"},
		StartDate:   &start,
	})
	if err != nil {
		t.Fatalf("UpdateUnofficialEvent: %v", err)
	}
	if len(warmer.batches) != 3 || len(warmer.batches[2]) != 1 || warmer.batches[2][0].ID != updated.ID {
		t.Fatalf("expected warmed updated event, got %+v", warmer.batches)
	}
}
