package gencat_client

import (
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
