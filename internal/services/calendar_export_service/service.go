package calendar_export_service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"api-aprop/internal/clients/google_calendar_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/signup_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/signup_repository"
)

// ExportService exports agenda events that are not yet marked exportadaGoogle.
type ExportService struct {
	signups signup_repository.Repository
	client  google_calendar_client.Client
	now     func() time.Time
}

func New(signups signup_repository.Repository, client google_calendar_client.Client) *ExportService {
	return &ExportService{signups: signups, client: client, now: time.Now}
}

// ExportToGoogle inserts each pending agenda event into Google Calendar and then marks it.
// Skipped counts previously exported, expired, missing-date, or already existing Google events.
// A Google failure before any successful creation returns ErrGoogleCalendar; after partial success
// it returns counts with Failed set to the number of unexported events in the remaining batch.
// DP-052 (resolta): primary calendar and all-day events.
func (s *ExportService) ExportToGoogle(ctx context.Context, userID, accessToken string) (signup_model.GoogleExport, error) {
	userID, err := user_model.NormalizeID(userID)
	if err != nil {
		return signup_model.GoogleExport{}, err
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return signup_model.GoogleExport{}, google_calendar_client.ErrMissingToken
	}

	pending, err := s.signups.ListPendingGoogleExport(ctx, userID)
	if err != nil {
		return signup_model.GoogleExport{}, err
	}
	skipped, err := s.signups.CountExportedGoogle(ctx, userID)
	if err != nil {
		return signup_model.GoogleExport{}, err
	}

	exported := 0
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return signup_model.GoogleExport{}, fmt.Errorf("load Europe/Madrid timezone: %w", err)
	}
	today := s.now().In(loc)
	y, m, d := today.Date()
	today = time.Date(y, m, d, 0, 0, 0, 0, loc)
	for i, event := range pending {
		if event.StartDate.IsZero() || !eventIsCurrentOrFuture(event, today) {
			skipped++
			continue
		}
		calendarEvent := toCalendarEvent(event)
		calendarEvent.ID = deterministicEventID(userID, event.ID)
		err := s.client.CreateEvent(ctx, accessToken, calendarEvent)
		if errors.Is(err, google_calendar_client.ErrAlreadyExists) {
			if markErr := s.signups.MarkExportedGoogle(ctx, userID, event.ID); markErr != nil {
				return signup_model.GoogleExport{}, fmt.Errorf("mark existing event %d exported to google: %w", event.ID, markErr)
			}
			skipped++
			continue
		}
		if err != nil {
			if errors.Is(err, google_calendar_client.ErrUnauthorized) {
				return signup_model.GoogleExport{}, fmt.Errorf("export event %d: %w", event.ID, err)
			}
			if exported == 0 {
				return signup_model.GoogleExport{}, fmt.Errorf("export event %d: %w: %w", event.ID, ErrGoogleCalendar, err)
			}
			return signup_model.GoogleExport{Exported: exported, Skipped: skipped, Failed: len(pending) - i}, nil
		}
		if err := s.signups.MarkExportedGoogle(ctx, userID, event.ID); err != nil {
			return signup_model.GoogleExport{}, fmt.Errorf("mark event %d exported to google: %w", event.ID, err)
		}
		exported++
	}
	return signup_model.GoogleExport{Exported: exported, Skipped: skipped}, nil
}

func deterministicEventID(userID string, eventID int) string {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", userID, eventID)))
	return "aprop" + hex.EncodeToString(digest[:])
}

func eventIsCurrentOrFuture(event event_model.Event, today time.Time) bool {
	end := event.EndDate
	if end.IsZero() {
		end = event.StartDate
	}
	y, m, d := end.UTC().Date()
	endDate := time.Date(y, m, d, 0, 0, 0, 0, today.Location())
	return !endDate.Before(today)
}

func toCalendarEvent(event event_model.Event) google_calendar_client.Event {
	return google_calendar_client.Event{
		Summary:     event.Title,
		Description: event.Description,
		Location:    locationOf(event),
		StartDate:   event.StartDate,
		EndDate:     event.EndDate,
	}
}

func locationOf(event event_model.Event) string {
	parts := make([]string, 0, 3)
	for _, part := range []string{event.Place, event.Address, event.Municipality} {
		part = strings.TrimSpace(part)
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, ", ")
}
