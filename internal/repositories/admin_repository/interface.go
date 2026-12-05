package admin_repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/admin_model"
)

// Repository reads the moderators of the admin webapp.
type Repository interface {
	// GetAdminCandidate returns the profile, the role (IsAdmin) and the account state of any user, admin or not.
	// It returns ErrUserNotFound if the user does not exist.
	GetAdminCandidate(ctx context.Context, id pgtype.UUID) (admin_model.Admin, error)
}
