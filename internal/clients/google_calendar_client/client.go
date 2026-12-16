package google_calendar_client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://www.googleapis.com"
	calendarID     = "primary" // DP-052 (resolta): the user's main calendar
)

// CalendarClient calls the Google Calendar API v3 REST endpoint with the user's OAuth access token.
type CalendarClient struct {
	httpClient *http.Client
	baseURL    string
}

var _ Client = (*CalendarClient)(nil)

// New returns a client. An empty baseURL uses the public Google Calendar API.
func New(httpClient *http.Client, baseURL string) *CalendarClient {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &CalendarClient{httpClient: httpClient, baseURL: strings.TrimRight(baseURL, "/")}
}

type dateField struct {
	Date string `json:"date"`
}

type calendarBody struct {
	ID          string    `json:"id"`
	Summary     string    `json:"summary"`
	Description string    `json:"description,omitempty"`
	Location    string    `json:"location,omitempty"`
	Start       dateField `json:"start"`
	End         dateField `json:"end"`
}

// CreateEvent inserts an all-day event into the primary calendar.
// Events.StartDate and EndDate are dates; Google's end date is exclusive, so one day is added.
func (c *CalendarClient) CreateEvent(ctx context.Context, accessToken string, event Event) error {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return ErrMissingToken
	}
	start := dateOnly(event.StartDate)
	end := exclusiveEnd(event.StartDate, event.EndDate)
	payload, err := json.Marshal(calendarBody{
		ID:          event.ID,
		Summary:     event.Summary,
		Description: event.Description,
		Location:    event.Location,
		Start:       dateField{Date: start.Format("2006-01-02")},
		End:         dateField{Date: end.Format("2006-01-02")},
	})
	if err != nil {
		return fmt.Errorf("encode google calendar event: %w", err)
	}

	endpoint, err := url.JoinPath(c.baseURL, "calendar/v3/calendars", url.PathEscape(calendarID), "events")
	if err != nil {
		return fmt.Errorf("build google calendar url: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build google calendar request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		slog.Error("google calendar request failed", "status", resp.StatusCode, "body", string(snippet))
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return fmt.Errorf("%w: status %d", ErrUnauthorized, resp.StatusCode)
		}
		if resp.StatusCode == http.StatusConflict {
			return ErrAlreadyExists
		}
		return fmt.Errorf("%w: status %d", ErrRequestFailed, resp.StatusCode)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func dateOnly(t *time.Time) *time.Time {
	if t == nil {
		return t
	}
	year, month, day := t.UTC().Date()
	ret := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return &ret
}

// exclusiveEnd is the Google all-day end: the day after the inclusive EndDate.
// A zero or earlier end means the event lasts only the start day.
func exclusiveEnd(start, end *time.Time) *time.Time {
	start = dateOnly(start)
	end = dateOnly(end)
	if end == nil || end.Before(*start) {
		ret := start.AddDate(0, 0, 1)
		return &ret
	}
	ret := end.AddDate(0, 0, 1)
	return &ret
}
