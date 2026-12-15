package google_calendar_client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCreateEvent(t *testing.T) {
	start := time.Date(2026, 10, 19, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 10, 21, 0, 0, 0, 0, time.UTC)
	var gotMethod, gotPath, gotAuth, gotType string
	var got calendarBody
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotType = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"id":"evt"}`)
	}))
	defer srv.Close()

	client := New(srv.Client(), srv.URL)
	err := client.CreateEvent(context.Background(), "  ya29.token  ", Event{
		Summary:     "Concert",
		ID:          "aprop0123456789abcdef0123456789abcdef01234567",
		Description: "A la fresca",
		Location:    "Barcelona",
		StartDate:   &start,
		EndDate:     &end,
	})
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s", gotMethod)
	}
	if gotPath != "/calendar/v3/calendars/primary/events" {
		t.Errorf("path = %s", gotPath)
	}
	if gotAuth != "Bearer ya29.token" {
		t.Errorf("authorization = %q", gotAuth)
	}
	if gotType != "application/json" {
		t.Errorf("content-type = %s", gotType)
	}
	if got.ID != "aprop0123456789abcdef0123456789abcdef01234567" || got.Summary != "Concert" || got.Description != "A la fresca" || got.Location != "Barcelona" {
		t.Errorf("body = %+v", got)
	}
	if got.Start.Date != "2026-10-19" || got.End.Date != "2026-10-22" {
		t.Errorf("dates = %s .. %s", got.Start.Date, got.End.Date)
	}
}

func TestCreateEventOneDayWhenEndIsMissing(t *testing.T) {
	start := time.Date(2026, 12, 2, 22, 0, 0, 0, time.UTC)
	var got calendarBody
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	if err := New(srv.Client(), srv.URL).CreateEvent(context.Background(), "tok", Event{Summary: "Taller", StartDate: &start}); err != nil {
		t.Fatal(err)
	}
	if got.Start.Date != "2026-12-02" || got.End.Date != "2026-12-03" {
		t.Errorf("dates = %s .. %s", got.Start.Date, got.End.Date)
	}
}

func TestCreateEventGoogleError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer srv.Close()

	now := time.Now()
	err := New(srv.Client(), srv.URL).CreateEvent(context.Background(), "tok", Event{Summary: "A", StartDate: &now})
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreateEventConflict(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "duplicate", http.StatusConflict)
	}))
	defer srv.Close()
	now := time.Now()
	if err := New(srv.Client(), srv.URL).CreateEvent(context.Background(), "tok", Event{ID: "apropabc", StartDate: &now}); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreateEventRejectsEmptyToken(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()
	now := time.Now()
	err := New(srv.Client(), srv.URL).CreateEvent(context.Background(), "   ", Event{Summary: "A", StartDate: &now})
	if !errors.Is(err, ErrMissingToken) {
		t.Fatalf("err = %v", err)
	}
	if called {
		t.Fatal("empty token reached Google")
	}
}

func TestExclusiveEnd(t *testing.T) {
	start := time.Date(2026, 10, 19, 0, 0, 0, 0, time.UTC)
	if got := exclusiveEnd(&start, nil); !got.Equal(start.AddDate(0, 0, 1)) {
		t.Errorf("zero end = %s", got)
	}
	if got := exclusiveEnd(&start, &start); !got.Equal(start.AddDate(0, 0, 1)) {
		t.Errorf("same day = %s", got)
	}
	end := start.AddDate(0, 0, 2)
	if got := exclusiveEnd(&start, &end); !got.Equal(end.AddDate(0, 0, 1)) {
		t.Errorf("range = %s", got)
	}
}
