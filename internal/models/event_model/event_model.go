package event_model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// States of an unofficial event (NoOficial.estat). Only Active events can be modified or cancelled.
// TODO(DP-038): Withdrawn (Retirat) is not set by any endpoint yet. Cancelled is set by its creator (DP-041).
const (
	UnofficialStateActive    = "Active"
	UnofficialStateWithdrawn = "Withdrawn"
	UnofficialStateCancelled = "Cancelled"
)

// Cancellation is the result of POST /events/{id}/cancel.
type Cancellation struct {
	EventID       int    `json:"event-id"`
	State         string `json:"state"`
	NotifiedUsers int64  `json:"notified-users"`
}

// Event is the resource. Struct tags control the JSON field names.
type Event struct {
	ID                 int         `json:"id"`
	Code               int64       `json:"code"` // Code given to a specific event. It is NOT UNIQUE and can be reused if the same event is redone or done in multiple places at once
	IsOfficial         bool        `json:"is-official"`
	Title              string      `json:"title"`
	Subtitle           string      `json:"subtitle"`
	Schedule           string      `json:"schedule"`
	Tickets            string      `json:"tickets"`
	URL                string      `json:"url"`         // URL of the event post
	TicketsURL         string      `json:"tickets-url"` // URL for tickets
	Description        string      `json:"description"`
	Free               pgtype.Bool `json:"free"`
	Permanent          pgtype.Bool `json:"permanent"`
	RelatedURLs        string      `json:"related-urls"` // Related URLs for extra info
	URLnames           string      `json:"url-names"`    // Name to be used for each related URL
	Modality           string      `json:"modality"`
	Images             string      `json:"images"`
	Videos             string      `json:"videos"`
	Email              string      `json:"email"`
	Place              string      `json:"place"`
	Latitude           float32     `json:"latitude"`
	Longitude          float32     `json:"longitude"`
	PostalCode         string      `json:"postal-code"`
	Municipality       string      `json:"municipality"`
	Region             string      `json:"region"`
	Address            string      `json:"address"`
	Phone              string      `json:"phone"`
	ActivityURL        string      `json:"activity-url"` // URL where the activity is held (for online events)
	StartDate          time.Time   `json:"start-date"`
	EndDate            time.Time   `json:"end-date"`
	Categories         []string    `json:"categories"`
	Creator            pgtype.UUID `json:"creator"`
	CreatorName        *string     `json:"creator-name"`
	CreatorReliability *float32    `json:"creator-reliability"`
	State              *string     `json:"state"`
	Rating             *float32    `json:"rating"`
	DateCreated        time.Time   `json:"date-created"`
}

// ParseEventTime parses an event timestamp from either RFC3339/RFC3339Nano
// (e.g. "2027-01-15T18:00:00Z") or a legacy date-only string ("2027-01-15",
// interpreted as UTC midnight).
func ParseEventTime(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.DateOnly, s); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("invalid event time %q: expected RFC3339 or YYYY-MM-DD", s)
}

type eventTime struct {
	time.Time
}

func (et *eventTime) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		et.Time = time.Time{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	t, err := ParseEventTime(s)
	if err != nil {
		return err
	}
	et.Time = t
	return nil
}

// UnmarshalJSON accepts both full RFC3339 timestamps and legacy YYYY-MM-DD
// date-only strings for start-date and end-date.
func (e *Event) UnmarshalJSON(data []byte) error {
	type alias Event
	aux := struct {
		*alias
		StartDate eventTime `json:"start-date"`
		EndDate   eventTime `json:"end-date"`
	}{
		alias:     (*alias)(e),
		StartDate: eventTime{Time: e.StartDate},
		EndDate:   eventTime{Time: e.EndDate},
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	e.StartDate = aux.StartDate.Time
	e.EndDate = aux.EndDate.Time
	return nil
}

// MarshalJSON encodes an unset (zero) EndDate as null instead of Go's zero
// timestamp ("0001-01-01T00:00:00Z").
func (e Event) MarshalJSON() ([]byte, error) {
	type alias Event
	var endDate *time.Time
	if !e.EndDate.IsZero() {
		t := e.EndDate
		endDate = &t
	}
	return json.Marshal(struct {
		alias
		EndDate *time.Time `json:"end-date"`
	}{
		alias:   alias(e),
		EndDate: endDate,
	})
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// MapFilter defines the visible map bounding box and optional user ID for friend indicators.
type MapFilter struct {
	MinLat float32
	MaxLat float32
	MinLng float32
	MaxLng float32
	UserID string
}

// MapEvent is an Event enriched with map marker metadata (official status and friends indicator).
type MapEvent struct {
	Event
	IsOfficial bool `json:"is-official"`
	HasFriends bool `json:"has-friends"`
}

// UnmarshalJSON decodes embedded Event fields as well as MapEvent's own flags,
// preventing Event.UnmarshalJSON from shadowing IsOfficial and HasFriends.
func (m *MapEvent) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &m.Event); err != nil {
		return err
	}
	var extra struct {
		IsOfficial *bool `json:"is-official"`
		HasFriends *bool `json:"has-friends"`
	}
	if err := json.Unmarshal(data, &extra); err != nil {
		return err
	}
	if extra.IsOfficial != nil {
		m.IsOfficial = *extra.IsOfficial
	}
	if extra.HasFriends != nil {
		m.HasFriends = *extra.HasFriends
	}
	return nil
}

// MarshalJSON encodes embedded Event fields (with nullable end-date) together
// with MapEvent's own flags, preventing Event.MarshalJSON from shadowing them.
func (m MapEvent) MarshalJSON() ([]byte, error) {
	type eventAlias Event
	var endDate *time.Time
	if !m.EndDate.IsZero() {
		t := m.EndDate
		endDate = &t
	}
	return json.Marshal(struct {
		eventAlias
		EndDate    *time.Time `json:"end-date"`
		IsOfficial bool       `json:"is-official"`
		HasFriends bool       `json:"has-friends"`
	}{
		eventAlias: eventAlias(m.Event),
		EndDate:    endDate,
		IsOfficial: m.IsOfficial,
		HasFriends: m.HasFriends,
	})
}

// SearchResult represents the result of an event search query with total count.
type SearchResult struct {
	Query    string  `json:"query"`
	Total    int64   `json:"total"`
	PageNum  int     `json:"page-num"`
	PageSize int     `json:"page-size"`
	Events   []Event `json:"events"`
}

type ReceivedRating struct {
	Rating     int       `json:"rating"`
	RatingDate time.Time `json:"rating-date"`
}
