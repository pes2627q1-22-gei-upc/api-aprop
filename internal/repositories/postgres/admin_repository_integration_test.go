package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/repositories/admin_repository"
)

func TestAdminRepository_Integration(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	repo := NewAdminRepository(pool)

	userID := createTestUser(t, pool, "moderadora")
	got, err := repo.GetAdminCandidate(ctx, userID)
	if err != nil {
		t.Fatalf("GetAdminCandidate: %v", err)
	}
	if got.IsAdmin || got.AccountState != admin_model.AccountStateActive || got.Username != "moderadora" {
		t.Fatalf("new users are not moderators: %+v", got)
	}

	if _, err := pool.Exec(ctx, "UPDATE Users SET IsAdmin = true WHERE ID = $1", userID); err != nil {
		t.Fatalf("grant role: %v", err)
	}
	got, err = repo.GetAdminCandidate(ctx, userID)
	if err != nil || !got.IsAdmin || got.Email != "moderadora@aprop.cat" {
		t.Fatalf("GetAdminCandidate after granting the role = %+v, %v", got, err)
	}

	var unknown pgtype.UUID
	_ = unknown.Scan("00000000-0000-0000-0000-000000000001")
	if _, err := repo.GetAdminCandidate(ctx, unknown); !errors.Is(err, admin_repository.ErrUserNotFound) {
		t.Fatalf("unknown user: err = %v, want ErrUserNotFound", err)
	}
}
