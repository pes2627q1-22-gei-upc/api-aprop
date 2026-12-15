package google_calendar_client

import (
	"context"
	"time"
)

// Event is one agenda activity to insert into the user's Google Calendar.
// StartDate and EndDate are calendar dates (the clock time is ignored).
// A zero EndDate means the event lasts the start day only.
type Event struct {
	ID          string
	Summary     string
	Description string
	Location    string
	StartDate   *time.Time
	EndDate     *time.Time
}

// Client inserts events into Google Calendar with the user's OAuth access token.
type Client interface {
	CreateEvent(ctx context.Context, accessToken string, event Event) error
}
