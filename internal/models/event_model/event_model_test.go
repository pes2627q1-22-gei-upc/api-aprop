package event_model

import (
	"encoding/json"
	"testing"
	"time"
)

func ptr(t time.Time) *time.Time { return &t }

func TestEventUnmarshalJSON_TimestampsAndDateOnly(t *testing.T) {
	tests := []struct {
		name      string
		payload   string
		wantStart *time.Time
		wantEnd   *time.Time
		wantErr   bool
	}{
		{
			name:      "full RFC3339 UTC timestamp preserves time",
			payload:   `{"title":"Concert","start-date":"2027-01-15T18:00:00Z","end-date":"2027-01-15T20:30:00Z"}`,
			wantStart: ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
			wantEnd:   ptr(time.Date(2027, 1, 15, 20, 30, 0, 0, time.UTC)),
		},
		{
			name:      "RFC3339 with offset preserves instant",
			payload:   `{"title":"Concert","start-date":"2027-01-15T19:00:00+01:00"}`,
			wantStart: ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
		},
		{
			name:      "legacy date-only parses as UTC midnight",
			payload:   `{"title":"Fira","start-date":"2027-01-15","end-date":"2027-01-16"}`,
			wantStart: ptr(time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)),
			wantEnd:   ptr(time.Date(2027, 1, 16, 0, 0, 0, 0, time.UTC)),
		},
		{
			name:      "null end-date leaves zero time",
			payload:   `{"title":"Concert","start-date":"2027-01-15T18:00:00Z","end-date":null}`,
			wantStart: ptr(time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)),
		},
		{
			name:    "invalid start-date fails",
			payload: `{"title":"Concert","start-date":"not-a-date"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Event
			err := json.Unmarshal([]byte(tt.payload), &got)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			if ((tt.wantStart == nil) != (got.StartDate == nil)) || (tt.wantStart != nil && !got.StartDate.Equal(*tt.wantStart)) {
				t.Errorf("StartDate = %v, want %v", got.StartDate, tt.wantStart)
			}
			if ((tt.wantStart == nil) != (got.StartDate == nil)) || (tt.wantEnd != nil && !got.EndDate.Equal(*tt.wantEnd)) {
				t.Errorf("EndDate = %v, want %v", got.EndDate, tt.wantEnd)
			}
		})
	}
}

func TestMapEventUnmarshalJSON_PreservesFlagsAndTimestamps(t *testing.T) {
	payload := `{"id":42,"title":"Castellers","start-date":"2027-01-15T18:00:00Z","end-date":"2027-01-15","is-official":true,"has-friends":true}`
	var got MapEvent
	if err := json.Unmarshal([]byte(payload), &got); err != nil {
		t.Fatalf("unmarshal MapEvent: %v", err)
	}
	if got.ID != 42 || !got.IsOfficial || !got.HasFriends {
		t.Errorf("flags lost on MapEvent: %+v", got)
	}
	if got.StartDate.Format(time.RFC3339) != "2027-01-15T18:00:00Z" {
		t.Errorf("StartDate = %s, want 2027-01-15T18:00:00Z", got.StartDate.Format(time.RFC3339))
	}
	if got.EndDate.Format(time.RFC3339) != "2027-01-15T00:00:00Z" {
		t.Errorf("EndDate = %s, want 2027-01-15T00:00:00Z", got.EndDate.Format(time.RFC3339))
	}
}

func TestEventMarshalJSON_ZeroEndDateIsNull(t *testing.T) {
	start := time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)
	end := time.Date(2027, 1, 15, 20, 30, 0, 0, time.UTC)

	t.Run("zero end-date marshals as null", func(t *testing.T) {
		e := Event{ID: 1, Title: "Concert", StartDate: &start}
		raw, err := json.Marshal(e)
		if err != nil {
			t.Fatalf("marshal event: %v", err)
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("unmarshal json: %v", err)
		}
		v, exists := body["end-date"]
		if !exists {
			t.Fatalf("expected end-date key in json: %s", string(raw))
		}
		if v != nil {
			t.Fatalf("end-date = %v, want null (body: %s)", v, string(raw))
		}
		var roundTrip Event
		if err := json.Unmarshal(raw, &roundTrip); err != nil {
			t.Fatalf("round-trip unmarshal: %v", err)
		}
		if roundTrip.EndDate != nil {
			t.Errorf("round-trip EndDate = %v, want zero", roundTrip.EndDate)
		}
	})

	t.Run("non-zero end-date marshals as RFC3339", func(t *testing.T) {
		e := Event{ID: 2, Title: "Concert", StartDate: &start, EndDate: &end}
		raw, err := json.Marshal(e)
		if err != nil {
			t.Fatalf("marshal event: %v", err)
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("unmarshal json: %v", err)
		}
		if body["end-date"] != "2027-01-15T20:30:00Z" {
			t.Fatalf("end-date = %v, want 2027-01-15T20:30:00Z", body["end-date"])
		}
	})
}

func TestMapEventMarshalJSON_PreservesFlagsAndNullEndDate(t *testing.T) {
	start := time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)
	m := MapEvent{
		Event:      Event{ID: 42, Title: "Castellers", StartDate: &start, IsOfficial: false},
		IsOfficial: true,
		HasFriends: true,
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal MapEvent: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	if body["end-date"] != nil {
		t.Errorf("end-date = %v, want null (body: %s)", body["end-date"], string(raw))
	}
	if body["is-official"] != true {
		t.Errorf("is-official = %v, want true (body: %s)", body["is-official"], string(raw))
	}
	if body["has-friends"] != true {
		t.Errorf("has-friends = %v, want true (body: %s)", body["has-friends"], string(raw))
	}
	var roundTrip MapEvent
	if err := json.Unmarshal(raw, &roundTrip); err != nil {
		t.Fatalf("round-trip unmarshal MapEvent: %v", err)
	}
	if roundTrip.ID != 42 || !roundTrip.IsOfficial || !roundTrip.HasFriends || roundTrip.EndDate != nil {
		t.Errorf("round-trip MapEvent mismatch: %+v", roundTrip)
	}
}
