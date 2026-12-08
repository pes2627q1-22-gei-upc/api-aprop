package auth_repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/user_model"
)

// Repository stores the database users linked to Firebase Auth accounts.
type Repository interface {
	GetByFirebaseUID(ctx context.Context, firebaseUID string) (user_model.User, error)
	// GetAccountState returns the database ID and the account state (Active, Deactivated) of the user of a Firebase
	// account, or ErrUserNotFound.
	GetAccountState(ctx context.Context, firebaseUID string) (pgtype.UUID, string, error)
	// Create stores a new user in the active account state with its own settings.
	Create(ctx context.Context, firebaseUID, username, email string) (user_model.User, error)
	UpdateEmail(ctx context.Context, id pgtype.UUID, email string) (user_model.User, error)
}
