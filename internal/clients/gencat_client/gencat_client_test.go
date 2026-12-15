package gencat_client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMapEvent_PreservesTimestamps(t *testing.T) {
	e := mapEvent(map[string]any{
		"codi":       "12345",
		"denominaci": "Concert de tardor",
		"data_inici": "2027-01-15T18:00:00.000",
		"data_fi":    "2027-01-15T21:30:00Z",
	})

	wantStart := time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2027, 1, 15, 21, 30, 0, 0, time.UTC)
	if !e.StartDate.Equal(wantStart) {
		t.Errorf("StartDate = %v, want %v", e.StartDate, wantStart)
	}
	if !e.EndDate.Equal(wantEnd) {
		t.Errorf("EndDate = %v, want %v", e.EndDate, wantEnd)
	}
}

func TestMapEvent_LegacyDateOnly(t *testing.T) {
	e := mapEvent(map[string]any{
		"denominaci": "Exposició",
		"data_inici": "2027-01-15",
		"data_fi":    "2027-02-15",
	})

	wantStart := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2027, 2, 15, 0, 0, 0, 0, time.UTC)
	if !e.StartDate.Equal(wantStart) {
		t.Errorf("StartDate = %v, want %v", e.StartDate, wantStart)
	}
	if !e.EndDate.Equal(wantEnd) {
		t.Errorf("EndDate = %v, want %v", e.EndDate, wantEnd)
	}
}

func TestFetchEvents_UsesDeterministicOrderByCodi(t *testing.T) {
	var got queryRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	client := NewGencatClient(srv.Client(), srv.URL, "token")
	if _, err := client.FetchEvents(context.Background(), 1, 10); err != nil {
		t.Fatalf("FetchEvents: %v", err)
	}
	if !strings.Contains(got.Query, "ORDER BY data_fi ASC NULLS LAST, codi ASC") {
		t.Errorf("query = %q, want deterministic tiebreaker codi ASC", got.Query)
	}
}
