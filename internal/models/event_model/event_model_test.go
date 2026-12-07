package event_model

import (
	"encoding/json"
	"testing"
	"time"
)

func TestEventUnmarshalJSON_TimestampsAndDateOnly(t *testing.T) {
	tests := []struct {
		name      string
		payload   string
		wantStart time.Time
		wantEnd   time.Time
		wantErr   bool
	}{
		{
			name:      "full RFC3339 UTC timestamp preserves time",
			payload:   `{"title":"Concert","start-date":"2027-01-15T18:00:00Z","end-date":"2027-01-15T20:30:00Z"}`,
			wantStart: time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC),
			wantEnd:   time.Date(2027, 1, 15, 20, 30, 0, 0, time.UTC),
		},
		{
			name:      "RFC3339 with offset preserves instant",
			payload:   `{"title":"Concert","start-date":"2027-01-15T19:00:00+01:00"}`,
			wantStart: time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC),
		},
		{
			name:      "legacy date-only parses as UTC midnight",
			payload:   `{"title":"Fira","start-date":"2027-01-15","end-date":"2027-01-16"}`,
			wantStart: time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
			wantEnd:   time.Date(2027, 1, 16, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "null end-date leaves zero time",
			payload:   `{"title":"Concert","start-date":"2027-01-15T18:00:00Z","end-date":null}`,
			wantStart: time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC),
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
			if !got.StartDate.Equal(tt.wantStart) {
				t.Errorf("StartDate = %v, want %v", got.StartDate, tt.wantStart)
			}
			if !got.EndDate.Equal(tt.wantEnd) {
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
