package admin_service

import (
	"context"

	"api-aprop/internal/models/admin_model"
)

// Service decides who can use the admin webapp (US #332).
type Service interface {
	// Authorize returns the moderator identified by userID (a UUID). It returns ErrNotAdmin when the user does not have
	// the moderator role and ErrAccountNotActive when its account is not Active.
	Authorize(ctx context.Context, userID string) (admin_model.Admin, error)
}
