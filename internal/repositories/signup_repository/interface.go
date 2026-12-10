package signup_repository

import (
	"context"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/signup_model"
	"api-aprop/internal/models/xp_model"
)

// Repository stores sign ups in Postgres.
type Repository interface {
	Create(ctx context.Context, userID string, eventID int) (bool, error)
	Delete(ctx context.Context, userID string, eventID int) (bool, error)
	ListUserEvents(ctx context.Context, userID string, dateRange signup_model.DateRange) ([]event_model.Event, error)
	ListUserAttendedEvents(ctx context.Context, userID string, requesterID string, dateRange signup_model.DateRange) ([]event_model.Event, error)
	CountSignUps(ctx context.Context, eventID int) (int, error)
	// SetAttendance stores the attendance (nil = unknown); false when the user is not signed up.
	SetAttendance(ctx context.Context, userID string, eventID int, attendance *bool, award *xp_model.Award) (bool, error)
	IsSignedUp(ctx context.Context, userID string, eventID int) (bool, error)
	// GetAttendance returns the recorded attendance (nil if unknown or not signed up).
	GetAttendance(ctx context.Context, userID string, eventID int) (*bool, error)
	// ListPendingGoogleExport returns agenda events that are not yet marked exportadaGoogle.
	ListPendingGoogleExport(ctx context.Context, userID string) ([]event_model.Event, error)
	// CountExportedGoogle returns agenda events already marked exportadaGoogle.
	CountExportedGoogle(ctx context.Context, userID string) (int, error)
	// MarkExportedGoogle sets exportadaGoogle on every sign-up row of the user for the event.
	MarkExportedGoogle(ctx context.Context, userID string, eventID int) error
}
