package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/repositories/admin_repository"
	"api-aprop/internal/repositories/postgres/sqlc"
)

// AdminRepository reads the moderators of the admin webapp (US #332).
type AdminRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ admin_repository.Repository = (*AdminRepository)(nil)

func NewAdminRepository(pool *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{pool: pool, queries: sqlc.New(pool)}
}

func (r *AdminRepository) GetAdminCandidate(ctx context.Context, id pgtype.UUID) (admin_model.Admin, error) {
	row, err := r.queries.GetAdminCandidate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return admin_model.Admin{}, fmt.Errorf("get admin %s: %w", id.String(), admin_repository.ErrUserNotFound)
	}
	if err != nil {
		return admin_model.Admin{}, fmt.Errorf("get admin %s: %w", id.String(), err)
	}
	return admin_model.Admin{
		ID:             row.ID,
		Username:       row.Username,
		Name:           row.Name.String,
		Email:          row.Email.String,
		ProfilePicture: row.Profilepicture.String,
		AccountState:   row.AccountState,
		IsAdmin:        row.Isadmin,
	}, nil
}
