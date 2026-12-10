// Package admin_service authorizes the moderators of the admin webapp (US #332, Taiga #333).
package admin_service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/admin_repository"
)

type AdminService struct {
	repository admin_repository.Repository
	avatars    s3_client.AvatarSigner
}

var _ Service = (*AdminService)(nil)

func NewAdminService(repository admin_repository.Repository) *AdminService {
	return &AdminService{repository: repository}
}

// WithAvatarSigner signs the profile picture of the moderator (#247). Without it, only external pictures are returned.
func (s *AdminService) WithAvatarSigner(avatars s3_client.AvatarSigner) *AdminService {
	s.avatars = avatars
	return s
}

func (s *AdminService) Authorize(ctx context.Context, userID string) (admin_model.Admin, error) {
	id, err := user_model.ParseID(userID)
	if err != nil {
		return admin_model.Admin{}, fmt.Errorf("%w: %w", ErrInvalidUserID, err)
	}
	admin, err := s.repository.GetAdminCandidate(ctx, id)
	if errors.Is(err, admin_repository.ErrUserNotFound) {
		return admin_model.Admin{}, fmt.Errorf("%w: %w", ErrUserNotFound, err)
	}
	if err != nil {
		return admin_model.Admin{}, fmt.Errorf("authorize admin: %w", err)
	}
	// The role is checked first: a user that is not a moderator never learns anything else
	if !admin.IsAdmin {
		return admin_model.Admin{}, ErrNotAdmin
	}
	if admin.AccountState != admin_model.AccountStateActive {
		return admin_model.Admin{}, fmt.Errorf("%w: state is %s", ErrAccountNotActive, admin.AccountState)
	}

	field := s3_client.AvatarField{UserID: admin.ID.String(), Picture: &admin.ProfilePicture}
	if err := s3_client.ResolveAvatars(ctx, s.avatars, []s3_client.AvatarField{field}); err != nil {
		slog.Warn("could not sign the profile picture", "user", admin.ID.String(), "error", err)
	}
	return admin, nil
}
