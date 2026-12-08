package user_service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/clients/firebase_client"
	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/language_model"
	"api-aprop/internal/models/notification_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/repositories/notification_repository"
	"api-aprop/internal/repositories/user_repository"
	"api-aprop/internal/services/xp_service"
)

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

const (
	maxNameLength       = 100
	maxBioLength        = 500
	maxPictureURLLength = 2048
)

type userService struct {
	userRepo         user_repository.Repository
	notificationRepo notification_repository.Repository
	s3Client         s3_client.AvatarStorage
	accountDeleter   firebase_client.AccountDeleter
	xp               xp_service.Service
}

// UserService is the concrete user service implementation exported so callers can chain optional dependencies.
type UserService = userService

var _ Service = (*UserService)(nil)

// NewUserService creates the service. s3Client stores the avatars in a private bucket and signs their URLs (#247).
// accountDeleter deletes the Firebase Auth account when a user deletes its account; it can be nil when the API
// runs without Firebase (local development).
func NewUserService(userRepo user_repository.Repository, notificationRepo notification_repository.Repository, s3Client s3_client.AvatarStorage, accountDeleter firebase_client.AccountDeleter) *UserService {
	return &UserService{
		userRepo:         userRepo,
		notificationRepo: notificationRepo,
		s3Client:         s3Client,
		accountDeleter:   accountDeleter,
	}
}

// WithXPService sets the service that resolves level, total XP and badges for a profile (Tasca #213)
// and checks that a selected active badge is unlocked (Tasca #217).
func (s *UserService) WithXPService(service xp_service.Service) *UserService {
	s.xp = service
	return s
}

// DeleteAccount erases the user and its data in a single transaction. The Firebase Auth account is
// deleted inside the transaction, before the commit: if Firebase fails nothing is deleted. The avatar
// is deleted from storage after the commit and a failure there does not undo the deletion.
func (s *userService) DeleteAccount(ctx context.Context, requesterID string) error {
	id, err := user_model.ParseID(requesterID)
	if err != nil {
		return ErrInvalidUserID
	}
	user, err := s.userRepo.GetByID(ctx, id)
	if errors.Is(err, user_repository.ErrUserNotFound) {
		return ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("get user to delete: %w", err)
	}

	firebaseDeleted := false
	deleteFirebaseAccount := func(ctx context.Context) error {
		if s.accountDeleter == nil {
			slog.Warn("Firebase is not configured; the authentication account is not deleted", "user", requesterID)
			return nil
		}
		if err := s.accountDeleter.DeleteUser(ctx, user.FirebaseUID); err != nil {
			return fmt.Errorf("%w: %w", ErrAuthProvider, err)
		}
		firebaseDeleted = true
		return nil
	}

	err = s.userRepo.DeleteUser(ctx, id, deleteFirebaseAccount)
	switch {
	case errors.Is(err, user_repository.ErrUserNotFound):
		return ErrUserNotFound
	case errors.Is(err, ErrAuthProvider):
		return err
	case err != nil:
		if firebaseDeleted {
			// TODO(DP-031): the commit failed after the Firebase account was deleted; the data must be erased by hand
			slog.Error("account data not deleted but the Firebase account was", "user", requesterID, "firebase-uid", user.FirebaseUID, "error", err)
		}
		return fmt.Errorf("delete user: %w", err)
	}

	if user.ProfilePicture != "" && s.s3Client != nil {
		if err := s.s3Client.DeleteAvatar(ctx, requesterID, user.ProfilePicture); err != nil {
			slog.Warn("could not delete the avatar of a deleted user", "user", requesterID, "error", err)
		}
	}
	return nil
}

func (s *userService) GetSettings(ctx context.Context, userId string) (user_model.Settings, error) {
	user, err := s.findUser(ctx, userId)
	if err != nil {
		return user_model.Settings{}, err
	}

	settings, err := s.userRepo.GetSettings(ctx, user.Settings)
	if err != nil {
		return user_model.Settings{}, err
	}
	return settings, nil
}

func (s *userService) GetUserProfile(ctx context.Context, targetIdentifier string, requesterIdentifier string) (user_model.UserProfile, error) {
	var (
		target   user_model.User
		settings user_model.Settings
		isSelf   bool
		err      error
	)

	if targetIdentifier == "" || targetIdentifier == "me" {
		if requesterIdentifier == "" {
			return user_model.UserProfile{}, ErrUnauthorized
		}
		target, err = s.findUser(ctx, requesterIdentifier)
		if err != nil {
			return user_model.UserProfile{}, ErrUserNotFound
		}
		settings, err = s.userRepo.GetSettings(ctx, target.Settings)
		if err != nil {
			return user_model.UserProfile{}, err
		}
		isSelf = true
	} else {
		target, err = s.findUser(ctx, targetIdentifier)
		if err != nil {
			return user_model.UserProfile{}, ErrUserNotFound
		}
		settings, err = s.userRepo.GetSettings(ctx, target.Settings)
		if err != nil {
			return user_model.UserProfile{}, err
		}
		if requesterIdentifier != "" {
			if requester, rErr := s.findUser(ctx, requesterIdentifier); rErr == nil {
				if requester.ID == target.ID {
					isSelf = true
				}
			}
		}
	}

	var (
		friendsCount        int
		plansCount          int
		completedPlansCount int
	)

	friendsCount, _ = s.userRepo.CountFriends(ctx, target.ID)
	plansCount, _ = s.userRepo.CountPlans(ctx, target.ID)
	completedPlansCount, _ = s.userRepo.CountCompletedPlans(ctx, target.ID)

	var (
		isFriend     *bool
		plansVisible bool
	)

	if isSelf {
		plansVisible = true
		isFriend = nil
	} else {
		if requesterIdentifier != "" {
			if requester, rErr := s.findUser(ctx, requesterIdentifier); rErr == nil {
				areFriends, _ := s.userRepo.AreFriends(ctx, requester.ID, target.ID)
				isFriend = &areFriends
				plansVisible = areFriends && settings.ShowPlans
			} else {
				plansVisible = false
			}
		} else {
			plansVisible = false
		}
	}

	displayName := target.Name
	if displayName == "" {
		displayName = target.Username
	}

	profilePic := target.ProfilePicture
	s.resolveAvatars(ctx, s3_client.AvatarField{UserID: target.ID.String(), Picture: &profilePic})
	if profilePic == "" {
		profilePic = "https://ui-avatars.com/api/?name=" + url.QueryEscape(displayName) + "&background=random"
	}

	summary := s.xpSummary(ctx, target.ID)

	profile := user_model.UserProfile{
		ID:                  target.ID,
		FirebaseUID:         target.FirebaseUID,
		Username:            target.Username,
		Name:                displayName,
		ProfilePicture:      profilePic,
		Biography:           target.Biography,
		DateRegistered:      target.DateRegistered,
		AccountState:        target.AccountState,
		Reliability:         target.Rating,
		FriendsCount:        friendsCount,
		PlansCount:          plansCount,
		CompletedPlansCount: completedPlansCount,
		ShowPlans:           settings.ShowPlans,
		IsFriend:            isFriend,
		PlansVisible:        plansVisible,
	}
	applyXP(&profile, summary)
	// DP-054 (resolta): levels never drop, so a previously selected badge stays valid.
	profile.ActiveBadge = target.ActiveBadge

	if isSelf {
		profile.Email = target.Email
		profile.Language = settings.Language
		pushEnabled := settings.PushEnabled
		profile.PushEnabled = &pushEnabled
	}

	return profile, nil
}

// xpSummary is the XP shown on a profile. With no gains (and when the XP service is not wired or fails) it is level 1 and 0 XP.
func (s *userService) xpSummary(ctx context.Context, id pgtype.UUID) xp_model.Summary {
	if s.xp == nil {
		return xp_model.CalculateLevel(0, nil)
	}
	summary, err := s.xp.GetUserXP(ctx, id.String())
	if err != nil {
		// DP-053 (resolta): keep serving the profile with level 1 and 0 XP if the XP lookup fails.
		slog.Warn("could not resolve user XP; falling back to level 1", "user", id.String(), "error", err)
		return xp_model.CalculateLevel(0, nil)
	}
	return summary
}

func applyXP(profile *user_model.UserProfile, summary xp_model.Summary) {
	level := summary.CurrentLevel.Number
	if level < 1 {
		level = 1
	}
	badges := summary.Badges
	if badges == nil {
		badges = []xp_model.Badge{}
	}
	profile.Experience = summary.TotalXP
	profile.Level = level
	profile.LevelName = summary.CurrentLevel.Name
	profile.CurrentLevelExperience = summary.CurrentLevel.XPRequired
	profile.NextLevelExperience = summary.NextLevelThreshold
	profile.Badges = badges
}

func (s *userService) ListCreatedEvents(ctx context.Context, targetIdentifier string) ([]event_model.Event, error) {
	target, err := s.findUser(ctx, targetIdentifier)
	if err != nil {
		return nil, ErrUserNotFound
	}
	events, err := s.userRepo.ListCreatedEvents(ctx, target.ID)
	if err != nil {
		return nil, err
	}
	if events == nil {
		events = []event_model.Event{}
	}
	return events, nil
}

func (s *userService) ListReceivedRatings(ctx context.Context, targetIdentifier string) ([]user_model.ReceivedRating, error) {
	target, err := s.findUser(ctx, targetIdentifier)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return s.userRepo.ListReceivedRatings(ctx, target.ID)
}

func (s *userService) UpdateProfile(ctx context.Context, requesterIdentifier string, input UpdateProfileInput) (user_model.UserProfile, error) {
	settingsChanged := false
	profileChanged := false

	if requesterIdentifier == "" {
		return user_model.UserProfile{}, ErrUnauthorized
	}
	user, err := s.findUser(ctx, requesterIdentifier)
	if err != nil {
		return user_model.UserProfile{}, ErrUserNotFound
	}
	settings, err := s.userRepo.GetSettings(ctx, user.Settings)
	if err != nil {
		return user_model.UserProfile{}, err
	}

	// Validation: language (US #28)
	if input.Language != nil && !language_model.Valid(*input.Language) {
		return user_model.UserProfile{}, fmt.Errorf("%w: language must be ca, es or en", ErrInvalidInput)
	}

	// Validation R1: Username
	if input.Username != nil {
		trimmedUser := strings.TrimSpace(*input.Username)
		if !usernameRegex.MatchString(trimmedUser) {
			return user_model.UserProfile{}, fmt.Errorf("%w: username must be 3-30 characters long and contain only letters, numbers and underscores", ErrInvalidInput)
		}
		input.Username = &trimmedUser
		profileChanged = true
	}

	// Validation R1: Name
	if input.Name != nil {
		trimmedName := strings.TrimSpace(*input.Name)
		if len(trimmedName) > maxNameLength {
			return user_model.UserProfile{}, fmt.Errorf("%w: name cannot exceed %d characters", ErrInvalidInput, maxNameLength)
		}
		input.Name = &trimmedName
		profileChanged = true
	}

	// Validation R1: Biography
	if input.Biography != nil {
		trimmedBio := strings.TrimSpace(*input.Biography)
		if len(trimmedBio) > maxBioLength {
			return user_model.UserProfile{}, fmt.Errorf("%w: biography cannot exceed %d characters", ErrInvalidInput, maxBioLength)
		}
		input.Biography = &trimmedBio
		profileChanged = true
	}

	// #247: avatars of the private bucket can only be set with POST /users/me/avatar
	if input.ProfilePicture != nil {
		trimmedPicture := strings.TrimSpace(*input.ProfilePicture)
		if err := validatePictureURL(trimmedPicture); err != nil {
			return user_model.UserProfile{}, err
		}
		input.ProfilePicture = &trimmedPicture
		profileChanged = true
	}

	if input.ActiveBadge.Set {
		if err := s.validateActiveBadge(ctx, user.ID.String(), input.ActiveBadge.Value); err != nil {
			return user_model.UserProfile{}, err
		}
		profileChanged = true
	}

	if input.ShowPlans != nil {
		settings.ShowPlans = *(input.ShowPlans)
		settingsChanged = true
	}

	if input.NotificationBefore != nil {
		settings.NotificationBefore = *(input.NotificationBefore)
		settingsChanged = true
	}

	if input.Language != nil {
		settings.Language = *(input.Language)
		settingsChanged = true
	}

	if input.AllowedNotifTypes != nil {
		settings.AllowedNotifTypes = *(input.AllowedNotifTypes)
		settingsChanged = true
	}

	if input.PushEnabled != nil {
		settings.PushEnabled = *(input.PushEnabled)
		settingsChanged = true
	}

	if profileChanged {
		updatedUser, err := s.userRepo.UpdateProfile(ctx, user.ID, input.Name, input.Username, input.Biography, input.ProfilePicture, input.ActiveBadge.Set, input.ActiveBadge.Value)
		if errors.Is(err, user_repository.ErrUsernameTaken) {
			return user_model.UserProfile{}, ErrUsernameTaken
		}
		if err != nil {
			return user_model.UserProfile{}, err
		}
		s.deleteReplacedAvatar(ctx, user, updatedUser.ProfilePicture)
		user = updatedUser
	}

	if settingsChanged {
		err := s.userRepo.UpdateSettings(ctx, settings)
		if errors.Is(err, user_repository.ErrInvalidInterval) {
			return user_model.UserProfile{}, ErrInvalidInterval
		} else if errors.Is(err, user_repository.ErrInvalidNotificationType) {
			return user_model.UserProfile{}, ErrInvalidNotificationType
		} else if err != nil {
			return user_model.UserProfile{}, err
		}
	}

	return s.GetUserProfile(ctx, user.ID.String(), requesterIdentifier)
}

func (s *userService) UploadAvatar(ctx context.Context, requesterIdentifier string, filename string, contentType string, reader io.Reader) (user_model.UserProfile, error) {
	if requesterIdentifier == "" {
		return user_model.UserProfile{}, ErrUnauthorized
	}
	user, err := s.findUser(ctx, requesterIdentifier)
	if err != nil {
		return user_model.UserProfile{}, ErrUserNotFound
	}

	if s.s3Client == nil {
		return user_model.UserProfile{}, ErrStorageUnavailable
	}

	avatarPath, err := s.s3Client.UploadAvatar(ctx, user.ID.String(), filename, contentType, reader)
	switch {
	case errors.Is(err, s3_client.ErrInvalidContentType):
		return user_model.UserProfile{}, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	case errors.Is(err, s3_client.ErrStorageNotConfigured):
		return user_model.UserProfile{}, fmt.Errorf("%w: %w", ErrStorageUnavailable, err)
	case err != nil:
		return user_model.UserProfile{}, fmt.Errorf("%w: %w", ErrStorageFailed, err)
	}

	updatedUser, err := s.userRepo.UpdateProfile(ctx, user.ID, nil, nil, nil, &avatarPath, false, nil)
	if err != nil {
		// the uploaded object is not referenced by anyone
		if delErr := s.s3Client.DeleteAvatar(ctx, user.ID.String(), avatarPath); delErr != nil {
			slog.Warn("could not delete an unused avatar", "user", user.ID.String(), "error", delErr)
		}
		return user_model.UserProfile{}, err
	}
	s.deleteReplacedAvatar(ctx, user, updatedUser.ProfilePicture)

	return s.GetUserProfile(ctx, updatedUser.ID.String(), requesterIdentifier)
}

func (s *userService) GetUserFriends(ctx context.Context, userid string) ([]string, error) {
	user, err := s.findUser(ctx, userid)
	if err != nil {
		return []string{}, ErrUserNotFound
	}

	id := user.ID

	friends, err := s.userRepo.GetUserFriends(ctx, id)
	if err != nil {
		return []string{}, err
	}
	return friends, nil
}

func (s *userService) GetFriendRequests(ctx context.Context, userid string) ([]user_model.FriendRequest, error) {
	user, err := s.findUser(ctx, userid)
	if err != nil {
		return []user_model.FriendRequest{}, ErrUserNotFound
	}

	id := user.ID

	friendreqs, err := s.userRepo.GetFriendRequests(ctx, id)
	if err != nil {
		return []user_model.FriendRequest{}, err
	}
	return friendreqs, nil
}

func (s *userService) SendFriendRequest(ctx context.Context, userid string, targetid string) (user_model.FriendRequest, error) {
	user, err := s.findUser(ctx, userid)
	if err != nil {
		return user_model.FriendRequest{}, ErrUserNotFound
	}

	id := user.ID
	targetuser, err := s.findUser(ctx, targetid)
	if err != nil {
		return user_model.FriendRequest{}, ErrUserNotFound
	}
	targetuuid := targetuser.ID

	if id == targetuuid {
		return user_model.FriendRequest{}, ErrSameUser
	}

	arefriends, err := s.userRepo.AreFriends(ctx, id, targetuuid)
	if err != nil {
		return user_model.FriendRequest{}, err
	}
	if arefriends {
		return user_model.FriendRequest{}, ErrAlreadyFriends
	}

	existingrequest, err := s.userRepo.PendingRequestExists(ctx, id, targetuuid)
	if err != nil {
		return user_model.FriendRequest{}, err
	}
	if existingrequest {
		return user_model.FriendRequest{}, ErrRequestAlreadyExists
	}

	isblocked, err := s.userRepo.IsBlocked(ctx, id, targetuuid)
	if err != nil {
		return user_model.FriendRequest{}, err
	}
	if isblocked {
		return user_model.FriendRequest{}, ErrIsBlocked
	}

	friendreq, err := s.userRepo.SendFriendRequest(ctx, id, targetuuid)
	if err != nil {
		return user_model.FriendRequest{}, err
	}

	// If creating the notification fails, SendFriendRequest should still succeed.
	// SolicitudAmistat does not have its own Settings toggle: it respects the receiver's Social preference.
	if s.isSocialNotificationAllowed(ctx, targetuser.Settings) {
		if nottype, err := s.notificationRepo.GetNotificationTypeByName(notification_model.FriendRequestTypeName); err == nil {
			_, _ = s.notificationRepo.Create(notification_model.Notification{
				UserID:      targetuuid,
				Friend:      id,
				Type:        nottype,
				RequestDate: pgtype.Timestamp{Time: friendreq.DateSent, Valid: !friendreq.DateSent.IsZero()},
				Text:        fmt.Sprintf("%s t'ha enviat una sol·licitud d'amistat.", user.Username),
			})
		}
	}

	return friendreq, nil
}

// isSocialNotificationAllowed reports whether the settings row allows Social notifications.
func (s *userService) isSocialNotificationAllowed(ctx context.Context, settingsID int) bool {
	if s.notificationRepo == nil {
		return false
	}
	socialType, err := s.notificationRepo.GetNotificationTypeByName("Social")
	if err != nil {
		return false
	}
	settings, err := s.userRepo.GetSettings(ctx, settingsID)
	if err != nil {
		return false
	}
	return slices.Contains(settings.AllowedNotifTypes, socialType)
}

func (s *userService) AcceptFriendRequest(ctx context.Context, userid string, targetid string, date time.Time) (user_model.FriendRequest, error) {
	user, err := s.findUser(ctx, userid)
	if err != nil {
		return user_model.FriendRequest{}, ErrUserNotFound
	}

	id := user.ID
	targetuser, err := s.findUser(ctx, targetid)
	if err != nil {
		return user_model.FriendRequest{}, ErrUserNotFound
	}
	targetuuid := targetuser.ID

	if id == targetuuid {
		return user_model.FriendRequest{}, ErrSameUser
	}

	friendreq, err := s.userRepo.AcceptFriendRequest(ctx, id, targetuuid, date)
	if errors.Is(err, pgx.ErrNoRows) {
		return user_model.FriendRequest{}, ErrRequestNotFound
	} else if err != nil {
		return user_model.FriendRequest{}, err
	} else {
		// If it fails to create the notification, the AcceptFriendRequest operation should still return properly if accepting succeeded
		nottype, err := s.notificationRepo.GetNotificationTypeByName("Social")
		if err == nil {
			_, _ = s.notificationRepo.Create(notification_model.Notification{
				UserID:      targetuuid,
				Friend:      id,
				Type:        nottype,
				RequestDate: pgtype.Timestamp{Time: date, Valid: true},
				Text:        fmt.Sprintf("%s ha acceptat la teva sol·licitud d'amistat", user.Username),
			})
		}
	}

	return friendreq, nil
}

func (s *userService) DenyFriendRequest(ctx context.Context, userid string, targetid string, date time.Time) (user_model.FriendRequest, error) {
	user, err := s.findUser(ctx, userid)
	if err != nil {
		return user_model.FriendRequest{}, ErrUserNotFound
	}

	id := user.ID
	targetuser, err := s.findUser(ctx, targetid)
	if err != nil {
		return user_model.FriendRequest{}, ErrUserNotFound
	}
	targetuuid := targetuser.ID

	if id == targetuuid {
		return user_model.FriendRequest{}, ErrSameUser
	}

	friendreq, err := s.userRepo.DenyFriendRequest(ctx, id, targetuuid, date)
	if errors.Is(err, pgx.ErrNoRows) {
		return user_model.FriendRequest{}, ErrRequestNotFound
	} else if err != nil {
		return user_model.FriendRequest{}, err
	} else {
		// If it fails to create the notification, the AcceptFriendRequest operation should still return properly if accepting succeeded
		nottype, err := s.notificationRepo.GetNotificationTypeByName("Social")
		if err == nil {
			_, _ = s.notificationRepo.Create(notification_model.Notification{
				UserID:      targetuuid,
				Friend:      id,
				Type:        nottype,
				RequestDate: pgtype.Timestamp{Time: date, Valid: true},
				Text:        fmt.Sprintf("%s ha rebutjat la teva sol·licitud d'amistat", user.Username),
			})
		}
	}

	return friendreq, nil
}

func (s *userService) Unfriend(ctx context.Context, userid string, targetid string) error {
	user, err := s.findUser(ctx, userid)
	if err != nil {
		return ErrUserNotFound
	}

	id := user.ID
	targetuser, err := s.findUser(ctx, targetid)
	if err != nil {
		return ErrUserNotFound
	}
	targetuuid := targetuser.ID

	if id == targetuuid {
		return ErrSameUser
	}

	arefriends, err := s.userRepo.AreFriends(ctx, id, targetuuid)
	if err != nil {
		return err
	}
	if !arefriends {
		return ErrNotFriends
	}

	err = s.userRepo.Unfriend(ctx, id, targetuuid)

	if err == nil {
		// If it fails to create the notification, the Unfriend operation should still return properly if unfriending succeeded
		nottype, err := s.notificationRepo.GetNotificationTypeByName("Social")
		if err == nil {
			_, _ = s.notificationRepo.Create(notification_model.Notification{
				UserID: targetuuid,
				Friend: id,
				Type:   nottype,
				Text:   fmt.Sprintf("%s ha eliminat la seva amistat amb tu", user.Username),
			})
		}
	}

	return err
}

// resolveAvatars replaces stored profile pictures with URLs that clients can load (#247). A failure only hides
// the pictures, the response is still served.
func (s *userService) resolveAvatars(ctx context.Context, fields ...s3_client.AvatarField) {
	if err := s3_client.ResolveAvatars(ctx, s.s3Client, fields); err != nil {
		slog.Warn("could not sign profile pictures", "error", err)
	}
}

// deleteReplacedAvatar deletes, best-effort, the avatar of before from the bucket once the profile points to
// another picture. External URLs are ignored by DeleteAvatar.
func (s *userService) deleteReplacedAvatar(ctx context.Context, before user_model.User, current string) {
	if s.s3Client == nil || before.ProfilePicture == "" || before.ProfilePicture == current {
		return
	}
	if err := s.s3Client.DeleteAvatar(ctx, before.ID.String(), before.ProfilePicture); err != nil {
		slog.Warn("could not delete a replaced avatar", "user", before.ID.String(), "error", err)
	}
}

// validatePictureURL checks the profile-picture of PATCH /users/me: empty (no picture) or an external http(s)
// URL. Object paths of the private bucket are rejected so a user cannot point to the avatar of another one.
// TODO(DP-045): external URLs are still accepted (e.g. the Google photo).
func validatePictureURL(picture string) error {
	if picture == "" {
		return nil
	}
	if len(picture) > maxPictureURLLength {
		return fmt.Errorf("%w: profile-picture cannot exceed %d characters", ErrInvalidInput, maxPictureURLLength)
	}
	u, err := url.Parse(picture)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || !s3_client.IsExternalPicture(picture) {
		return fmt.Errorf("%w: profile-picture must be empty or an http(s) URL; upload avatars with POST /users/me/avatar", ErrInvalidInput)
	}
	return nil
}

func (s *userService) findUser(ctx context.Context, identifier string) (user_model.User, error) {
	if identifier == "" {
		return user_model.User{}, ErrUserNotFound
	}
	// Try ID first
	if id, err := user_model.ParseID(identifier); err == nil {
		u, err := s.userRepo.GetByID(ctx, id)
		if err == nil {
			return u, nil
		}
	}
	// Try FirebaseUID
	if u, err := s.userRepo.GetByFirebaseUID(ctx, identifier); err == nil {
		return u, nil
	}
	// Try Username
	if u, err := s.userRepo.GetByUsername(ctx, identifier); err == nil {
		return u, nil
	}
	return user_model.User{}, ErrUserNotFound
}
