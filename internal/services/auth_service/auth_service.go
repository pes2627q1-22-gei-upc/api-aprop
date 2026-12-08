package auth_service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/auth_repository"
)

const (
	minUsernameLength = 3
	maxUsernameLength = 30

	// accountDeactivated is the account state of the users deactivated by a moderator (AccountStates.Name)
	accountDeactivated = "Deactivated"
)

type AuthService struct {
	authRepository auth_repository.Repository
	avatars        s3_client.AvatarSigner
}

func NewAuthService(authRepository auth_repository.Repository) *AuthService {
	return &AuthService{authRepository: authRepository}
}

// WithAvatarSigner signs the avatar of the private bucket in the response of Sync (#247). Without it, only
// external profile pictures are returned.
func (s *AuthService) WithAvatarSigner(avatars s3_client.AvatarSigner) *AuthService {
	s.avatars = avatars
	return s
}

// Sync returns the database user of the Firebase account, creating it the first time the user signs in.
// The username is only needed (and used) when the user is created. The email always follows Firebase.
func (s *AuthService) Sync(ctx context.Context, firebaseUID, email, username string) (user_model.SyncResult, error) {
	result, err := s.sync(ctx, firebaseUID, email, username)
	if err != nil {
		return user_model.SyncResult{}, err
	}
	field := s3_client.AvatarField{UserID: result.User.ID.String(), Picture: &result.User.ProfilePicture}
	if err := s3_client.ResolveAvatars(ctx, s.avatars, []s3_client.AvatarField{field}); err != nil {
		slog.Warn("could not sign the profile picture", "user", result.User.ID.String(), "error", err)
	}
	return result, nil
}

func (s *AuthService) sync(ctx context.Context, firebaseUID, email, username string) (user_model.SyncResult, error) {
	user, err := s.authRepository.GetByFirebaseUID(ctx, firebaseUID)
	if err == nil {
		if err := s.checkNotDeactivated(ctx, firebaseUID); err != nil {
			return user_model.SyncResult{}, err
		}
		user, err = s.syncEmail(ctx, user, email)
		if err != nil {
			return user_model.SyncResult{}, err
		}
		return user_model.SyncResult{User: user, Created: false}, nil
	}
	if !errors.Is(err, auth_repository.ErrUserNotFound) {
		return user_model.SyncResult{}, err
	}

	username, err = normalizeUsername(username)
	if err != nil {
		return user_model.SyncResult{}, err
	}

	user, err = s.authRepository.Create(ctx, firebaseUID, username, email)
	switch {
	case errors.Is(err, auth_repository.ErrUsernameTaken):
		return user_model.SyncResult{}, fmt.Errorf("%w: %q", ErrUsernameTaken, username)
	case errors.Is(err, auth_repository.ErrUserAlreadyExists):
		// Another request created the user at the same time (e.g. two tabs signing in): use that one
		user, err = s.authRepository.GetByFirebaseUID(ctx, firebaseUID)
		if err != nil {
			return user_model.SyncResult{}, err
		}
		return user_model.SyncResult{User: user, Created: false}, nil
	case err != nil:
		return user_model.SyncResult{}, err
	}
	return user_model.SyncResult{User: user, Created: true}, nil
}

// ResolveUserID returns the database ID (UUID) of the requester. The identifier is the Firebase UID set by
// the auth middleware, or directly a UUID when the API runs without authentication (local development and tests).
// A deactivated account gets ErrAccountDeactivated, even if its Firebase account could not be disabled (US #42).
func (s *AuthService) ResolveUserID(ctx context.Context, identifier string) (string, error) {
	if identifier == "" {
		return "", ErrUserNotRegistered
	}
	if uid, err := user_model.NormalizeID(identifier); err == nil {
		return uid, nil
	}
	id, state, err := s.authRepository.GetAccountState(ctx, identifier)
	if errors.Is(err, auth_repository.ErrUserNotFound) {
		return "", fmt.Errorf("%w: %w", ErrUserNotRegistered, err)
	}
	if err != nil {
		return "", fmt.Errorf("resolve user: %w", err)
	}
	if state == accountDeactivated {
		return "", ErrAccountDeactivated
	}
	return id.String(), nil
}

// checkNotDeactivated returns ErrAccountDeactivated if a moderator deactivated the account.
func (s *AuthService) checkNotDeactivated(ctx context.Context, firebaseUID string) error {
	_, state, err := s.authRepository.GetAccountState(ctx, firebaseUID)
	if err != nil {
		return fmt.Errorf("check account state: %w", err)
	}
	if state == accountDeactivated {
		return ErrAccountDeactivated
	}
	return nil
}

// syncEmail stores the Firebase email when the user changed it there.
func (s *AuthService) syncEmail(ctx context.Context, user user_model.User, email string) (user_model.User, error) {
	if email == "" || email == user.Email {
		return user, nil
	}
	return s.authRepository.UpdateEmail(ctx, user.ID, email)
}

// normalizeUsername trims the username and checks its length.
func normalizeUsername(username string) (string, error) {
	username = strings.TrimSpace(username)
	length := utf8.RuneCountInString(username)
	if length < minUsernameLength || length > maxUsernameLength {
		return "", fmt.Errorf("%w: must have between %d and %d characters", ErrInvalidUsername, minUsernameLength, maxUsernameLength)
	}
	return username, nil
}
