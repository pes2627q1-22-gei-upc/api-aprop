package event_handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/services/event_service"
)

// TestCreateEventRejectsMarkup reproduces #299: a title with HTML and emojis used to be stored as
// sent. It must be rejected with 400 before reaching the repository.
func TestCreateEventRejectsMarkup(t *testing.T) {
	start := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)
	tests := []struct {
		name    string
		body    map[string]any
		snippet string
	}{
		{"img onerror in title", map[string]any{"title": "🎉 <img src=x onerror=alert(1)> 🎉", "description": "Descripció", "categories": []string{"Música"}, "start-date": start}, "title cannot contain HTML markup"},
		{"script in description", map[string]any{"title": "Títol", "description": "<script>alert(1)</script>", "categories": []string{"Música"}, "start-date": start}, "description cannot contain HTML markup"},
		{"control character in title", map[string]any{"title": "Títol\u0007", "description": "Descripció", "categories": []string{"Música"}, "start-date": start}, "title contains control characters"},
		{"javascript tickets-url", map[string]any{"title": "Títol", "description": "Descripció", "categories": []string{"Música"}, "tickets-url": "javascript:alert(1)", "start-date": start}, "tickets-url must be an http or https url"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(tt.body)
			if err != nil {
				t.Fatal(err)
			}
			repo := newRecordingRepo(t)
			svc := event_service.NewEventService(repo, nil, nil, nil, nil)

			req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(string(raw)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(requester.UserIDHeader, validUserID)
			rec := serve(svc, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.snippet) {
				t.Fatalf("body = %s, want it to contain %q", rec.Body.String(), tt.snippet)
			}
			if repo.creates != 0 {
				t.Fatalf("repository Create called %d times, want 0", repo.creates)
			}
		})
	}
}

// TestCreateEventKeepsEmojisAndEscapesOutput checks that emojis and a "<" that is not markup are
// accepted, and that the JSON response escapes <, > and & so the text cannot become markup if a
// client injects the raw response into HTML (#299, defence in depth on output).
func TestCreateEventKeepsEmojisAndEscapesOutput(t *testing.T) {
	start := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)
	title := "Concert 🎉 per a nens <12 anys & famílies"
	raw, err := json.Marshal(map[string]any{"title": title, "description": "Porteu cadira 🪑", "categories": []string{"Música"}, "start-date": start})
	if err != nil {
		t.Fatal(err)
	}
	repo := newRecordingRepo(t)
	svc := event_service.NewEventService(repo, nil, nil, nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(requester.UserIDHeader, validUserID)
	rec := serve(svc, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.ContainsAny(body, "<>&") {
		t.Fatalf("response has unescaped <, > or &: %s", body)
	}
	if !strings.Contains(body, "\\u003c12") || !strings.Contains(body, "\\u0026") {
		t.Fatalf("response does not escape < and &: %s", body)
	}
	var saved event_model.Event
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Title != title {
		t.Fatalf("title = %q, want %q", saved.Title, title)
	}
}
