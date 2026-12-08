package calendar_export_service

import (
	"context"

	"api-aprop/internal/models/signup_model"
)

// Service copies the user's agenda to Google Calendar.
type Service interface {
	ExportToGoogle(ctx context.Context, userID, accessToken string) (signup_model.GoogleExport, error)
}
