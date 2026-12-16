package user_service_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/notification_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/user_repository"
	"api-aprop/internal/services/user_service"
)

type mockUserRepo struct {
	usersByID               map[pgtype.UUID]*user_model.User
	showPlans               map[int]bool
	languages               map[int]string
	pushEnabled             map[int]bool
	allowedNotifTypes       map[int][]int
	notificationBefore      map[int]string
	getSettingsErr          error
	friends                 map[pgtype.UUID]map[pgtype.UUID]bool
	plansCount              map[pgtype.UUID]int
	completedPlans          map[pgtype.UUID]int
	reliability             map[pgtype.UUID]*float32
	receivedRatings         map[pgtype.UUID][]user_model.ReceivedRating
	createdEvents           map[pgtype.UUID][]event_model.Event
	getUserFriendsResult    []string
	getUserFriendsErr       error
	getFriendRequestsResult []user_model.FriendRequest
	getFriendRequestsErr    error
	pendingRequestExists    bool
	pendingRequestErr       error
	isBlockedResult         bool
	isBlockedErr            error
	areFriendsErr           error
	sendFriendRequestDate   time.Time
	sendFriendRequestErr    error
	acceptFriendRequestErr  error
	denyFriendRequestErr    error
	unfriendErr             error

	blockDate       time.Time
	blockErr        error
	blockCalls      int
	unblocked       bool
	unblockErr      error
	unblockCalls    int
	blockedList     []user_model.BlockedUser
	blockedErr      error
	gotBlocker      pgtype.UUID
	gotBlocked      pgtype.UUID
	deleteUserErr   error
	deleteUserCalls int

	searchResult    []user_model.UserSummary
	searchTotal     int64
	searchErr       error
	searchCalls     int
	searchRequester pgtype.UUID
	searchQuery     string
	searchLimit     int
	searchOffset    int

	updateSettingsErr       error
	updateProfileBadgeCalls int
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		usersByID:          make(map[pgtype.UUID]*user_model.User),
		showPlans:          make(map[int]bool),
		languages:          make(map[int]string),
		pushEnabled:        make(map[int]bool),
		allowedNotifTypes:  make(map[int][]int),
		notificationBefore: make(map[int]string),
		friends:            make(map[pgtype.UUID]map[pgtype.UUID]bool),
		plansCount:         make(map[pgtype.UUID]int),
		completedPlans:     make(map[pgtype.UUID]int),
		reliability:        make(map[pgtype.UUID]*float32),
		receivedRatings:    make(map[pgtype.UUID][]user_model.ReceivedRating),
		createdEvents:      make(map[pgtype.UUID][]event_model.Event),
	}
}

func (m *mockUserRepo) addUser(u user_model.User, showPlans bool) {
	copy := u
	m.usersByID[u.ID] = &copy
	m.showPlans[u.Settings] = showPlans
}

func (m *mockUserRepo) GetByID(_ context.Context, id pgtype.UUID) (user_model.User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return user_model.User{}, user_repository.ErrUserNotFound
	}
	return *u, nil
}

func (m *mockUserRepo) GetSettings(_ context.Context, settings int) (user_model.Settings, error) {
	if m.getSettingsErr != nil {
		return user_model.Settings{}, m.getSettingsErr
	}
	return user_model.Settings{
		ID:                 settings,
		ShowPlans:          m.showPlans[settings],
		Language:           m.languages[settings],
		PushEnabled:        m.pushEnabled[settings],
		AllowedNotifTypes:  m.allowedNotifTypes[settings],
		NotificationBefore: m.notificationBefore[settings],
	}, nil
}

func (m *mockUserRepo) GetByUsername(_ context.Context, username string) (user_model.User, error) {
	for _, u := range m.usersByID {
		if u.Username == username {
			return *u, nil
		}
	}
	return user_model.User{}, user_repository.ErrUserNotFound
}

func (m *mockUserRepo) GetByFirebaseUID(_ context.Context, firebaseUID string) (user_model.User, error) {
	for _, u := range m.usersByID {
		if u.FirebaseUID == firebaseUID {
			return *u, nil
		}
	}
	return user_model.User{}, user_repository.ErrUserNotFound
}

func (m *mockUserRepo) CountFriends(_ context.Context, userUUID pgtype.UUID) (int, error) {
	fMap := m.friends[userUUID]
	count := 0
	for _, areFriends := range fMap {
		if areFriends {
			count++
		}
	}
	return count, nil
}

func (m *mockUserRepo) AreFriends(_ context.Context, user1UUID, user2UUID pgtype.UUID) (bool, error) {
	if m.areFriendsErr != nil {
		return false, m.areFriendsErr
	}

	if m.friends[user1UUID] != nil && m.friends[user1UUID][user2UUID] {
		return true, nil
	}

	if m.friends[user2UUID] != nil && m.friends[user2UUID][user1UUID] {
		return true, nil
	}

	return false, nil
}

func (m *mockUserRepo) CountPlans(_ context.Context, userUUID pgtype.UUID) (int, error) {
	return m.plansCount[userUUID], nil
}

func (m *mockUserRepo) CountCompletedPlans(_ context.Context, userUUID pgtype.UUID) (int, error) {
	return m.completedPlans[userUUID], nil
}

func (m *mockUserRepo) ListReceivedRatings(_ context.Context, creatorUUID pgtype.UUID) ([]user_model.ReceivedRating, error) {
	return m.receivedRatings[creatorUUID], nil
}

func (m *mockUserRepo) ListCreatedEvents(_ context.Context, creatorUUID pgtype.UUID) ([]event_model.Event, error) {
	return m.createdEvents[creatorUUID], nil
}

func (m *mockUserRepo) UpdateProfile(_ context.Context, id pgtype.UUID, name, username, biography, profilePicture *string, setActiveBadge bool, activeBadge *int) (user_model.User, error) {
	target, ok := m.usersByID[id]
	if !ok {
		return user_model.User{}, user_repository.ErrUserNotFound
	}
	if username != nil && *username != target.Username {
		for _, u := range m.usersByID {
			if u.Username == *username {
				return user_model.User{}, user_repository.ErrUsernameTaken
			}
		}
		target.Username = *username
	}
	if name != nil {
		target.Name = *name
	}
	if biography != nil {
		target.Biography = *biography
	}
	if profilePicture != nil {
		target.ProfilePicture = *profilePicture
	}
	if setActiveBadge {
		m.updateProfileBadgeCalls++
		target.ActiveBadge = activeBadge
	}
	return *target, nil
}

func (m *mockUserRepo) UpdateSettings(_ context.Context, settings user_model.Settings) error {
	if m.updateSettingsErr != nil {
		return m.updateSettingsErr
	}

	m.showPlans[settings.ID] = settings.ShowPlans
	m.languages[settings.ID] = settings.Language
	m.pushEnabled[settings.ID] = settings.PushEnabled
	m.notificationBefore[settings.ID] = settings.NotificationBefore
	m.allowedNotifTypes[settings.ID] = settings.AllowedNotifTypes
	return nil
}

func (m *mockUserRepo) GetUserFriends(_ context.Context, _ pgtype.UUID) ([]string, error) {
	return m.getUserFriendsResult, m.getUserFriendsErr
}
func (m *mockUserRepo) GetFriendRequests(_ context.Context, _ pgtype.UUID) ([]user_model.FriendRequest, error) {
	return m.getFriendRequestsResult, m.getFriendRequestsErr
}

func (m *mockUserRepo) PendingRequestExists(_ context.Context, _, _ pgtype.UUID) (bool, error) {
	return m.pendingRequestExists, m.pendingRequestErr
}

func (m *mockUserRepo) IsBlocked(_ context.Context, _, _ pgtype.UUID) (bool, error) {
	return m.isBlockedResult, m.isBlockedErr
}

func (m *mockUserRepo) SendFriendRequest(_ context.Context, sender, receiver pgtype.UUID) (user_model.FriendRequest, error) {
	if m.sendFriendRequestErr != nil {
		return user_model.FriendRequest{}, m.sendFriendRequestErr
	}
	dateSent := m.sendFriendRequestDate
	if dateSent.IsZero() {
		dateSent = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	}
	return user_model.FriendRequest{
		Sender:   sender,
		Receiver: receiver,
		DateSent: dateSent,
		State:    "Pending",
	}, nil
}

func (m *mockUserRepo) AcceptFriendRequest(_ context.Context, _, _ pgtype.UUID, _ time.Time) (user_model.FriendRequest, error) {
	return user_model.FriendRequest{}, m.acceptFriendRequestErr
}

func (m *mockUserRepo) DenyFriendRequest(_ context.Context, _, _ pgtype.UUID, _ time.Time) (user_model.FriendRequest, error) {
	return user_model.FriendRequest{}, m.denyFriendRequestErr
}

func (m *mockUserRepo) Unfriend(_ context.Context, _, _ pgtype.UUID) error {
	return m.unfriendErr
}

func (m *mockUserRepo) BlockUser(_ context.Context, blocker, blocked pgtype.UUID) (time.Time, error) {
	m.blockCalls++
	m.gotBlocker, m.gotBlocked = blocker, blocked
	return m.blockDate, m.blockErr
}

func (m *mockUserRepo) UnblockUser(_ context.Context, blocker, blocked pgtype.UUID) (bool, error) {
	m.unblockCalls++
	m.gotBlocker, m.gotBlocked = blocker, blocked
	return m.unblocked, m.unblockErr
}

func (m *mockUserRepo) ListBlockedUsers(_ context.Context, blocker pgtype.UUID) ([]user_model.BlockedUser, error) {
	m.gotBlocker = blocker
	return m.blockedList, m.blockedErr
}

// DeleteUser simulates the transaction: the user is only removed if beforeCommit succeeds.
func (m *mockUserRepo) SearchUsers(_ context.Context, requester pgtype.UUID, query string, limit, offset int) ([]user_model.UserSummary, int64, error) {
	m.searchCalls++
	m.searchRequester, m.searchQuery, m.searchLimit, m.searchOffset = requester, query, limit, offset
	return m.searchResult, m.searchTotal, m.searchErr
}

func (m *mockUserRepo) DeleteUser(ctx context.Context, id pgtype.UUID, beforeCommit func(context.Context) error) error {
	m.deleteUserCalls++
	if m.deleteUserErr != nil {
		return m.deleteUserErr
	}
	if _, ok := m.usersByID[id]; !ok {
		return user_repository.ErrUserNotFound
	}
	if beforeCommit != nil {
		if err := beforeCommit(ctx); err != nil {
			return err
		}
	}
	delete(m.usersByID, id)
	return nil
}

type mockNotificationRepo struct {
	getTypeErr error
	createErr  error
	typeIDs    map[string]int
	created    []notification_model.Notification
}

func (m *mockNotificationRepo) Get(id int) (notification_model.Notification, error) {
	return notification_model.Notification{}, nil
}
func (m *mockNotificationRepo) ReadNotification(id int) error              { return nil }
func (m *mockNotificationRepo) ReadUserNotifications(id pgtype.UUID) error { return nil }
func (m *mockNotificationRepo) GetNotificationTypes() ([]notification_model.NotificationType, error) {
	return []notification_model.NotificationType{}, nil
}
func (m *mockNotificationRepo) CreateReminders() ([]int32, error)       { return []int32{}, nil }
func (m *mockNotificationRepo) CreateRatingReminders() ([]int32, error) { return []int32{}, nil }
func (m *mockNotificationRepo) CreateRecommendations() ([]int32, error) { return []int32{}, nil }
func (f *mockNotificationRepo) CreateFriendSignupNotifications(id pgtype.UUID, event int, text string) ([]int32, error) {
	return []int32{}, nil
}
func (m *mockNotificationRepo) GetUserNotifications(id pgtype.UUID, params map[string]any) ([]notification_model.Notification, error) {
	return []notification_model.Notification{}, nil
}

func (m *mockNotificationRepo) Create(n notification_model.Notification) (int, error) {
	m.created = append(m.created, n)
	return 1, m.createErr
}

func (m *mockNotificationRepo) GetNotificationTypeByName(name string) (int, error) {
	if m.getTypeErr != nil {
		return 0, m.getTypeErr
	}
	if m.typeIDs != nil {
		if id, ok := m.typeIDs[name]; ok {
			return id, nil
		}
	}
	return 1, nil
}

type mockS3Client struct {
	uploadedURL string
	failErr     error

	deleteErr       error
	deleteCalls     int
	deletedUserID   string
	deletedAvatarAt string

	signErr    error
	signedRefs []s3_client.AvatarRef
}

// AvatarURLs keeps empty and external pictures and signs the rest as "signed:<stored>", like the real client
// (which also checks the owner). With signErr it returns the error and hides the stored avatars.
func (m *mockS3Client) AvatarURLs(_ context.Context, avatars []s3_client.AvatarRef) ([]string, error) {
	m.signedRefs = append(m.signedRefs, avatars...)
	urls := make([]string, len(avatars))
	for i, a := range avatars {
		switch {
		case a.Stored == "" || s3_client.IsExternalPicture(a.Stored):
			urls[i] = a.Stored
		case m.signErr == nil:
			urls[i] = "signed:" + a.Stored
		}
	}
	return urls, m.signErr
}

func (m *mockS3Client) DeleteAvatar(_ context.Context, userID, url string) error {
	m.deleteCalls++
	m.deletedUserID, m.deletedAvatarAt = userID, url
	return m.deleteErr
}

var _ s3_client.Client = (*mockS3Client)(nil)

func (m *mockS3Client) UploadAvatar(_ context.Context, userID, filename, contentType string, _ io.Reader) (string, error) {
	if m.failErr != nil {
		return "", m.failErr
	}
	if m.uploadedURL != "" {
		return m.uploadedURL, nil
	}
	return userID + "/avatar-1.png", nil
}
func (m *mockS3Client) GetGenericImageURL(_ context.Context, category string) (string, error) {
	return "", nil
}

func (m *mockS3Client) UploadEventImage(_ context.Context, _ int, _, _ string, _ io.Reader) (string, error) {
	return "", nil
}

func TestGetUserProfile_OwnProfile(t *testing.T) {
	repo := newMockUserRepo()
	u := user_model.User{
		ID:             testID(1),
		FirebaseUID:    "fb-user-1",
		Username:       "alice",
		Name:           "Alice Smith",
		Email:          "alice@example.com",
		ProfilePicture: "https://example.com/alice.png",
		Biography:      "Culture lover",
		DateRegistered: time.Now(),
		AccountState:   1,
		Experience:     120,
		Settings:       1,
	}
	repo.addUser(u, true)
	repo.plansCount[u.ID] = 5
	repo.completedPlans[u.ID] = 3

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	profile, err := svc.GetUserProfile(context.Background(), "me", "fb-user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.ID != testID(1) {
		t.Errorf("expected ID 1, got %v", profile.ID)
	}
	if profile.Email != "alice@example.com" {
		t.Errorf("expected own email exposed, got %q", profile.Email)
	}
	if profile.FirebaseUID != "fb-user-1" {
		t.Errorf("expected own firebase-uid exposed, got %q", profile.FirebaseUID)
	}
	if !profile.PlansVisible {
		t.Errorf("expected plans to be visible for self")
	}
	if profile.IsFriend != nil {
		t.Errorf("expected IsFriend to be nil for self")
	}
	if profile.PlansCount != 5 || profile.CompletedPlansCount != 3 {
		t.Errorf("unexpected counters: plans=%d, completed=%d", profile.PlansCount, profile.CompletedPlansCount)
	}
}

func TestGetUserProfile_OtherUser_FriendAndShowPlans(t *testing.T) {
	repo := newMockUserRepo()
	alice := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}
	bob := user_model.User{
		ID:          testID(2),
		FirebaseUID: "fb-bob",
		Username:    "bob",
		Settings:    2,
	}
	repo.addUser(alice, true)
	repo.addUser(bob, true)

	repo.friends[alice.ID] = map[pgtype.UUID]bool{bob.ID: true}

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	profile, err := svc.GetUserProfile(context.Background(), "bob", "fb-alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.IsFriend == nil || !*profile.IsFriend {
		t.Errorf("expected IsFriend to be true")
	}
	if !profile.PlansVisible {
		t.Errorf("expected plans to be visible for friend with showPlans=true")
	}
	if profile.Email != "" {
		t.Errorf("expected email to be hidden for other user, got %q", profile.Email)
	}
	if profile.FirebaseUID != "" {
		t.Errorf("expected firebase-uid to be hidden for other user, got %q", profile.FirebaseUID)
	}
}

func TestGetUserProfile_OtherUser_FriendAndHidePlans(t *testing.T) {
	repo := newMockUserRepo()
	alice := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}
	bob := user_model.User{
		ID:          testID(2),
		FirebaseUID: "fb-bob",
		Username:    "bob",
		Settings:    2,
	}
	repo.addUser(alice, true)
	repo.addUser(bob, false)

	repo.friends[alice.ID] = map[pgtype.UUID]bool{bob.ID: true}

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	profile, err := svc.GetUserProfile(context.Background(), "bob", "fb-alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.IsFriend == nil || !*profile.IsFriend {
		t.Errorf("expected IsFriend to be true")
	}
	if profile.PlansVisible {
		t.Errorf("expected plans to NOT be visible when showPlans=false")
	}
}

func TestGetUserProfile_OtherUser_NotFriend(t *testing.T) {
	repo := newMockUserRepo()
	alice := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}
	bob := user_model.User{
		ID:          testID(2),
		FirebaseUID: "fb-bob",
		Username:    "bob",
		Settings:    2,
	}
	repo.addUser(alice, true)
	repo.addUser(bob, true)

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	profile, err := svc.GetUserProfile(context.Background(), "bob", "fb-alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.IsFriend == nil || *profile.IsFriend {
		t.Errorf("expected IsFriend to be false")
	}
	if profile.PlansVisible {
		t.Errorf("expected plans to NOT be visible for non-friend")
	}
	if profile.FirebaseUID != "" {
		t.Errorf("expected firebase-uid to be hidden for non-friend, got %q", profile.FirebaseUID)
	}
}

func TestGetUserProfile_Unauthenticated_NotVisible(t *testing.T) {
	repo := newMockUserRepo()
	bob := user_model.User{
		ID:          testID(2),
		FirebaseUID: "fb-bob",
		Username:    "bob",
		Settings:    2,
	}
	repo.addUser(bob, true)

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	profile, err := svc.GetUserProfile(context.Background(), "bob", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.IsFriend != nil {
		t.Errorf("expected IsFriend to be nil for unauthenticated")
	}
	if profile.PlansVisible {
		t.Errorf("expected plans to NOT be visible for unauthenticated")
	}
	if profile.FirebaseUID != "" {
		t.Errorf("expected firebase-uid to be hidden for unauthenticated, got %q", profile.FirebaseUID)
	}
}

func TestGetUserProfile_NotFound(t *testing.T) {
	repo := newMockUserRepo()
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	_, err := svc.GetUserProfile(context.Background(), "nonexistent", "")
	if err != user_service.ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUpdateProfile_Valid(t *testing.T) {
	repo := newMockUserRepo()
	u := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}
	repo.addUser(u, true)

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	newName := "Alice Wonderland"
	newBio := "Exploring wonderland"
	newShowPlans := false

	profile, err := svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{
		Name:      &newName,
		Biography: &newBio,
		ShowPlans: &newShowPlans,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.Name != newName {
		t.Errorf("expected name %q, got %q", newName, profile.Name)
	}
	if profile.Biography != newBio {
		t.Errorf("expected biography %q, got %q", newBio, profile.Biography)
	}
	if profile.ShowPlans != false {
		t.Errorf("expected showPlans to be updated to false")
	}
}

func TestUpdateProfile_Language(t *testing.T) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice", Settings: 1}, true)
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	lang := "en"
	profile, err := svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{Language: &lang})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile.Language != "en" || repo.languages[1] != "en" {
		t.Errorf("language = %q, stored = %q, want en", profile.Language, repo.languages[1])
	}
	if !profile.ShowPlans {
		t.Error("changing the language must keep show-plans")
	}

	for _, bad := range []string{"fr", "", "EN"} {
		bad := bad
		_, err := svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{Language: &bad})
		if !errors.Is(err, user_service.ErrInvalidInput) {
			t.Errorf("language %q: err = %v, want ErrInvalidInput", bad, err)
		}
	}
	if repo.languages[1] != "en" {
		t.Errorf("an invalid language must not be stored, got %q", repo.languages[1])
	}
}

func TestUpdateProfile_PushEnabled(t *testing.T) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice", Settings: 1}, true)
	repo.pushEnabled[1] = true
	repo.languages[1] = "es"
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	off := false
	profile, err := svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{PushEnabled: &off})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile.PushEnabled == nil || *profile.PushEnabled || repo.pushEnabled[1] {
		t.Errorf("push-enabled = %v, stored = %v, want false", profile.PushEnabled, repo.pushEnabled[1])
	}
	if !profile.ShowPlans || repo.languages[1] != "es" {
		t.Error("changing push-enabled must keep the other settings")
	}

	other, err := svc.GetUserProfile(context.Background(), "alice", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if other.PushEnabled != nil {
		t.Error("push-enabled must only be in the own profile")
	}
}

func TestUpdateProfile_AllowedNotifications(t *testing.T) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}, true)

	repo.allowedNotifTypes[1] = []int{1, 2}
	repo.notificationBefore[1] = "3 days"
	repo.languages[1] = "es"
	repo.pushEnabled[1] = true

	svc := user_service.NewUserService(
		repo,
		&mockNotificationRepo{},
		&mockS3Client{},
		nil,
	)

	newAllowedTypes := []int{2, 3, 4}

	profile, err := svc.UpdateProfile(
		context.Background(),
		"fb-alice",
		user_service.UpdateProfileInput{
			AllowedNotifTypes: &newAllowedTypes,
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(repo.allowedNotifTypes[1], newAllowedTypes) {
		t.Errorf(
			"stored allowed notification types = %v, want %v",
			repo.allowedNotifTypes[1],
			newAllowedTypes,
		)
	}

	settings, err := svc.GetSettings(context.Background(), "fb-alice")
	if err != nil {
		t.Fatalf("unexpected error retrieving settings: %v", err)
	}

	if !reflect.DeepEqual(settings.AllowedNotifTypes, newAllowedTypes) {
		t.Errorf(
			"allowed notification types = %v, want %v",
			settings.AllowedNotifTypes,
			newAllowedTypes,
		)
	}

	if settings.NotificationBefore != "3 days" ||
		settings.Language != "es" ||
		!settings.PushEnabled ||
		!settings.ShowPlans {
		t.Error("changing allowed notification types must preserve other settings")
	}

	if profile.PushEnabled == nil || !*profile.PushEnabled {
		t.Error("push-enabled should remain true in own profile")
	}
}

func TestUpdateProfile_NotificationBefore(t *testing.T) {
	repo := newMockUserRepo()
	repo.addUser(user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}, true)

	repo.notificationBefore[1] = "3 days"
	repo.allowedNotifTypes[1] = []int{1, 2, 3}
	repo.languages[1] = "es"
	repo.pushEnabled[1] = true

	svc := user_service.NewUserService(
		repo,
		&mockNotificationRepo{},
		&mockS3Client{},
		nil,
	)

	newNotificationBefore := "2 days"

	profile, err := svc.UpdateProfile(
		context.Background(),
		"fb-alice",
		user_service.UpdateProfileInput{
			NotificationBefore: &newNotificationBefore,
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.notificationBefore[1] != newNotificationBefore {
		t.Errorf(
			"stored notification-before = %q, want %q",
			repo.notificationBefore[1],
			newNotificationBefore,
		)
	}

	settings, err := svc.GetSettings(context.Background(), "fb-alice")
	if err != nil {
		t.Fatalf("unexpected error retrieving settings: %v", err)
	}

	if settings.NotificationBefore != newNotificationBefore {
		t.Errorf(
			"notification-before = %q, want %q",
			settings.NotificationBefore,
			newNotificationBefore,
		)
	}

	if !reflect.DeepEqual(settings.AllowedNotifTypes, []int{1, 2, 3}) ||
		settings.Language != "es" ||
		!settings.PushEnabled ||
		!settings.ShowPlans {
		t.Error("changing notification-before must preserve other settings")
	}

	if profile.PushEnabled == nil || !*profile.PushEnabled {
		t.Error("push-enabled should remain true in own profile")
	}
}

func TestUpdateProfile_InvalidSettings(t *testing.T) {
	tests := []struct {
		name    string
		input   user_service.UpdateProfileInput
		repoErr error
		wantErr error
	}{
		{
			name: "invalid notification interval",
			input: func() user_service.UpdateProfileInput {
				interval := "invalid"
				return user_service.UpdateProfileInput{
					NotificationBefore: &interval,
				}
			}(),
			repoErr: user_repository.ErrInvalidInterval,
			wantErr: user_service.ErrInvalidInterval,
		},
		{
			name: "invalid notification type",
			input: func() user_service.UpdateProfileInput {
				types := []int{999}
				return user_service.UpdateProfileInput{
					AllowedNotifTypes: &types,
				}
			}(),
			repoErr: user_repository.ErrInvalidNotificationType,
			wantErr: user_service.ErrInvalidNotificationType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepo()

			repo.addUser(user_model.User{
				ID:          testID(1),
				FirebaseUID: "fb-alice",
				Username:    "alice",
				Settings:    1,
			}, true)

			repo.notificationBefore[1] = "01:00:00"
			repo.allowedNotifTypes[1] = []int{1, 2}
			repo.languages[1] = "es"
			repo.pushEnabled[1] = true

			repo.updateSettingsErr = tt.repoErr

			svc := user_service.NewUserService(
				repo,
				&mockNotificationRepo{},
				&mockS3Client{},
				nil,
			)

			_, err := svc.UpdateProfile(
				context.Background(),
				"fb-alice",
				tt.input,
			)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"UpdateProfile() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestUpdateProfile_R1_Validations(t *testing.T) {
	repo := newMockUserRepo()
	u := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}
	repo.addUser(u, true)

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	// Username with invalid characters
	invalidUser := "bad username!"
	_, err := svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{
		Username: &invalidUser,
	})
	if !errors.Is(err, user_service.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for invalid username characters, got %v", err)
	}

	// Username too short
	shortUser := "ab"
	_, err = svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{
		Username: &shortUser,
	})
	if !errors.Is(err, user_service.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for too short username, got %v", err)
	}

	// Name too long (> 100)
	longName := strings.Repeat("A", 101)
	_, err = svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{
		Name: &longName,
	})
	if !errors.Is(err, user_service.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for too long name, got %v", err)
	}

	// Dots are allowed when the username starts and ends with a letter or digit (Issue #314).
	dotted := "pepe.garcia"
	profile, err := svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{
		Username: &dotted,
	})
	if err != nil {
		t.Fatalf("username %q: unexpected error: %v", dotted, err)
	}
	if profile.Username != dotted || repo.usersByID[u.ID].Username != dotted {
		t.Errorf("username = %q, stored = %q, want %q", profile.Username, repo.usersByID[u.ID].Username, dotted)
	}

	for _, bad := range []string{".pepe", "pepe.", "pepe..garcia", "pepe garcia", "pepe@garcia"} {
		before := repo.usersByID[u.ID].Username
		_, err := svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{
			Username: &bad,
		})
		if !errors.Is(err, user_service.ErrInvalidInput) {
			t.Errorf("username %q: err = %v, want ErrInvalidInput", bad, err)
		}
		if repo.usersByID[u.ID].Username != before {
			t.Errorf("username %q was stored", bad)
		}
	}

	// Bio too long (> 500)
	longBio := strings.Repeat("B", 501)
	_, err = svc.UpdateProfile(context.Background(), "fb-alice", user_service.UpdateProfileInput{
		Biography: &longBio,
	})
	if !errors.Is(err, user_service.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for too long biography, got %v", err)
	}
}

func TestUploadAvatar_Success(t *testing.T) {
	repo := newMockUserRepo()
	u := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}
	repo.addUser(u, true)

	s3 := &mockS3Client{}
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, s3, nil)

	profile, err := svc.UploadAvatar(context.Background(), "fb-alice", "photo.png", "image/png", strings.NewReader("fake-image"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stored := u.ID.String() + "/avatar-1.png"
	if got := repo.usersByID[u.ID].ProfilePicture; got != stored {
		t.Errorf("stored profile picture = %q, want the object path %q", got, stored)
	}
	if profile.ProfilePicture != "signed:"+stored {
		t.Errorf("profile picture = %q, want the signed URL", profile.ProfilePicture)
	}
	if s3.deleteCalls != 0 {
		t.Errorf("deleted %d avatars, want 0 (there was no previous one)", s3.deleteCalls)
	}
}

func TestListCreatedEvents(t *testing.T) {
	repo := newMockUserRepo()
	u := user_model.User{
		ID:          testID(1),
		FirebaseUID: "fb-alice",
		Username:    "alice",
		Settings:    1,
	}
	repo.addUser(u, true)
	repo.createdEvents[u.ID] = []event_model.Event{
		{ID: 10, Title: "Concert de Jazz"},
	}

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	events, err := svc.ListCreatedEvents(context.Background(), "alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 || events[0].Title != "Concert de Jazz" {
		t.Errorf("unexpected created events: %+v", events)
	}
}

func TestGetUserProfile_Reliability(t *testing.T) {
	avg := float32(3.5)
	tests := []struct {
		name        string
		rating      *float32 // user.Rating must never leak into reliability
		reliability *float32
		want        *float32
	}{
		{"no ratings gives null reliability", nil, nil, nil},
		{"mean of the NoOficial ratings", &avg, &avg, &avg},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newMockUserRepo()
			u := user_model.User{ID: testID(1), Username: "alice", Settings: 1, Rating: tc.rating}
			repo.addUser(u, true)
			repo.reliability[u.ID] = tc.reliability
			svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

			p, err := svc.GetUserProfile(context.Background(), "alice", "")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if (p.Reliability == nil) != (tc.want == nil) || (tc.want != nil && *p.Reliability != *tc.want) {
				t.Errorf("reliability = %v, want %v", p.Reliability, tc.want)
			}
		})
	}
}

func TestListReceivedRatings(t *testing.T) {
	repo := newMockUserRepo()
	u := user_model.User{ID: testID(1), Username: "alice", Settings: 1}
	repo.addUser(u, true)
	repo.receivedRatings[u.ID] = []user_model.ReceivedRating{{EventID: 10, EventTitle: "Jazz", Rating: 4}}
	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	got, err := svc.ListReceivedRatings(context.Background(), "alice")
	if err != nil || len(got) != 1 || got[0].Rating != 4 {
		t.Fatalf("got %+v, err %v", got, err)
	}
	if _, err := svc.ListReceivedRatings(context.Background(), "nobody"); !errors.Is(err, user_service.ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

// testID builds a deterministic user UUID for the mocks.
func testID(n byte) pgtype.UUID {
	return pgtype.UUID{Bytes: [16]byte{15: n}, Valid: true}
}

var errDatabase = errors.New("database error")

func TestGetUserFriends(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		result  []string
		repoErr error
		wantErr error
		wantLen int
	}{
		{"success", "fb-alice", []string{"bob", "charlie"}, nil, nil, 2},
		{"user not found", "unknown", nil, nil, user_service.ErrUserNotFound, 0},
		{"repository error", "fb-alice", nil, errDatabase, errDatabase, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepo()
			repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice"}, true)
			repo.getUserFriendsResult = tt.result
			repo.getUserFriendsErr = tt.repoErr

			svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)
			friends, err := svc.GetUserFriends(context.Background(), tt.userID)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
			if len(friends) != tt.wantLen {
				t.Errorf("expected %d friends, got %d", tt.wantLen, len(friends))
			}
		})
	}
}

func TestGetFriendRequests(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		result  []user_model.FriendRequest
		repoErr error
		wantErr error
		wantLen int
	}{
		{"success", "fb-alice", []user_model.FriendRequest{{}}, nil, nil, 1},
		{"user not found", "unknown", nil, nil, user_service.ErrUserNotFound, 0},
		{"repository error", "fb-alice", nil, errDatabase, errDatabase, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepo()
			repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice"}, true)
			repo.getFriendRequestsResult = tt.result
			repo.getFriendRequestsErr = tt.repoErr

			svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)
			requests, err := svc.GetFriendRequests(context.Background(), tt.userID)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
			if len(requests) != tt.wantLen {
				t.Errorf("expected %d requests, got %d", tt.wantLen, len(requests))
			}
		})
	}
}

func TestSendFriendRequest(t *testing.T) {
	tests := []struct {
		name     string
		userID   string
		targetID string
		friends  bool
		pending  bool
		blocked  bool
		repoErr  error
		wantErr  error
	}{
		{"success", "fb-alice", "fb-bob", false, false, false, nil, nil},
		{"user not found", "unknown", "fb-bob", false, false, false, nil, user_service.ErrUserNotFound},
		{"target not found", "fb-alice", "unknown", false, false, false, nil, user_service.ErrUserNotFound},
		{"same user", "fb-alice", "fb-alice", false, false, false, nil, user_service.ErrSameUser},
		{"already friends", "fb-alice", "fb-bob", true, false, false, nil, user_service.ErrAlreadyFriends},
		{"request already exists", "fb-alice", "fb-bob", false, true, false, nil, user_service.ErrRequestAlreadyExists},
		{"blocked", "fb-alice", "fb-bob", false, false, true, nil, user_service.ErrIsBlocked},
		{"are friends error", "fb-alice", "fb-bob", false, false, false, errDatabase, errDatabase},
		{"pending request error", "fb-alice", "fb-bob", false, false, false, errDatabase, errDatabase},
		{"blocked check error", "fb-alice", "fb-bob", false, false, false, errDatabase, errDatabase},
		{"send request error", "fb-alice", "fb-bob", false, false, false, errDatabase, errDatabase},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepo()
			repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice"}, true)
			repo.addUser(user_model.User{ID: testID(2), FirebaseUID: "fb-bob"}, true)

			if tt.friends {
				repo.friends[testID(1)] = map[pgtype.UUID]bool{testID(2): true}
			}
			repo.pendingRequestExists = tt.pending
			repo.isBlockedResult = tt.blocked

			switch tt.name {
			case "are friends error":
				repo.areFriendsErr = tt.repoErr
			case "pending request error":
				repo.pendingRequestErr = tt.repoErr
			case "blocked check error":
				repo.isBlockedErr = tt.repoErr
			case "send request error":
				repo.sendFriendRequestErr = tt.repoErr
			}

			svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)
			_, err := svc.SendFriendRequest(context.Background(), tt.userID, tt.targetID)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestSendFriendRequest_Notification(t *testing.T) {
	const (
		socialTypeID           = 1
		recordatoriTypeID      = 3
		solicitudAmistatTypeID = 6
	)
	requestDate := time.Date(2026, 12, 7, 14, 30, 0, 0, time.UTC)

	tests := []struct {
		name              string
		receiverAllowed   []int
		getSettingsErr    error
		wantNotifications int
	}{
		{
			name:              "social allowed creates SolicitudAmistat notification",
			receiverAllowed:   []int{socialTypeID},
			wantNotifications: 1,
		},
		{
			name:              "social disabled does not create notification",
			receiverAllowed:   []int{recordatoriTypeID},
			wantNotifications: 0,
		},
		{
			name:              "social disabled ignores SolicitudAmistat id in settings",
			receiverAllowed:   []int{solicitudAmistatTypeID},
			wantNotifications: 0,
		},
		{
			name:              "settings lookup error skips notification without failing request",
			receiverAllowed:   []int{socialTypeID},
			getSettingsErr:    errDatabase,
			wantNotifications: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepo()
			alice := user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice", Settings: 1}
			bob := user_model.User{ID: testID(2), FirebaseUID: "fb-bob", Username: "bob", Settings: 2}
			repo.addUser(alice, true)
			repo.addUser(bob, true)
			repo.allowedNotifTypes[bob.Settings] = tt.receiverAllowed
			repo.getSettingsErr = tt.getSettingsErr
			repo.sendFriendRequestDate = requestDate

			notifRepo := &mockNotificationRepo{
				typeIDs: map[string]int{
					"Social":           socialTypeID,
					"Recordatori":      recordatoriTypeID,
					"SolicitudAmistat": solicitudAmistatTypeID,
				},
			}

			svc := user_service.NewUserService(repo, notifRepo, &mockS3Client{}, nil)
			req, err := svc.SendFriendRequest(context.Background(), "fb-alice", "fb-bob")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !req.DateSent.Equal(requestDate) {
				t.Errorf("request DateSent = %v, want %v", req.DateSent, requestDate)
			}

			if len(notifRepo.created) != tt.wantNotifications {
				t.Fatalf("created %d notifications, want %d", len(notifRepo.created), tt.wantNotifications)
			}
			if tt.wantNotifications == 0 {
				return
			}

			got := notifRepo.created[0]
			if got.UserID != bob.ID {
				t.Errorf("notification UserID = %v, want receiver %v", got.UserID, bob.ID)
			}
			if got.Friend != alice.ID {
				t.Errorf("notification Friend = %v, want sender %v", got.Friend, alice.ID)
			}
			if got.Type != solicitudAmistatTypeID {
				t.Errorf("notification Type = %d, want SolicitudAmistat (%d)", got.Type, solicitudAmistatTypeID)
			}
			if !got.RequestDate.Valid || !got.RequestDate.Time.Equal(requestDate) {
				t.Errorf("notification RequestDate = %+v, want valid %v", got.RequestDate, requestDate)
			}
			wantText := "alice t'ha enviat una sol·licitud d'amistat."
			if got.Text != wantText {
				t.Errorf("notification Text = %q, want %q", got.Text, wantText)
			}
		})
	}
}

func TestFriendRequestActions(t *testing.T) {
	actions := []struct {
		name   string
		call   func(user_service.Service, string, string, time.Time) (user_model.FriendRequest, error)
		setErr func(*mockUserRepo, error)
	}{
		{
			"accept",
			func(s user_service.Service, u, target string, d time.Time) (user_model.FriendRequest, error) {
				return s.AcceptFriendRequest(context.Background(), u, target, d)
			},
			func(r *mockUserRepo, err error) { r.acceptFriendRequestErr = err },
		},
		{
			"deny",
			func(s user_service.Service, u, target string, d time.Time) (user_model.FriendRequest, error) {
				return s.DenyFriendRequest(context.Background(), u, target, d)
			},
			func(r *mockUserRepo, err error) { r.denyFriendRequestErr = err },
		},
	}

	tests := []struct {
		name     string
		userID   string
		targetID string
		repoErr  error
		wantErr  error
	}{
		{"success", "fb-alice", "fb-bob", nil, nil},
		{"user not found", "unknown", "fb-bob", nil, user_service.ErrUserNotFound},
		{"target not found", "fb-alice", "unknown", nil, user_service.ErrUserNotFound},
		{"same user", "fb-alice", "fb-alice", nil, user_service.ErrSameUser},
		{"request not found", "fb-alice", "fb-bob", pgx.ErrNoRows, user_service.ErrRequestNotFound},
		{"repository error", "fb-alice", "fb-bob", errDatabase, errDatabase},
	}

	for _, action := range actions {
		t.Run(action.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					repo := newMockUserRepo()
					notifRepo := &mockNotificationRepo{}

					repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice"}, true)
					repo.addUser(user_model.User{ID: testID(2), FirebaseUID: "fb-bob", Username: "bob"}, true)

					if tt.repoErr != nil {
						action.setErr(repo, tt.repoErr)
					}

					svc := user_service.NewUserService(repo, notifRepo, &mockS3Client{}, nil)
					_, err := action.call(svc, tt.userID, tt.targetID, time.Now())

					if !errors.Is(err, tt.wantErr) {
						t.Errorf("expected error %v, got %v", tt.wantErr, err)
					}

					if tt.wantErr == nil && len(notifRepo.created) != 1 {
						t.Errorf("expected 1 notification, got %d", len(notifRepo.created))
					}
				})
			}
		})
	}
}

func TestUnfriend(t *testing.T) {
	tests := []struct {
		name     string
		userID   string
		targetID string
		friends  bool
		repoErr  error
		wantErr  error
	}{
		{"success", "fb-alice", "fb-bob", true, nil, nil},
		{"user not found", "unknown", "fb-bob", false, nil, user_service.ErrUserNotFound},
		{"target not found", "fb-alice", "unknown", false, nil, user_service.ErrUserNotFound},
		{"same user", "fb-alice", "fb-alice", false, nil, user_service.ErrSameUser},
		{"not friends", "fb-alice", "fb-bob", false, nil, user_service.ErrNotFriends},
		{"are friends error", "fb-alice", "fb-bob", false, errDatabase, errDatabase},
		{"unfriend error", "fb-alice", "fb-bob", true, errDatabase, errDatabase},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepo()
			notifRepo := &mockNotificationRepo{}

			repo.addUser(user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice"}, true)
			repo.addUser(user_model.User{ID: testID(2), FirebaseUID: "fb-bob", Username: "bob"}, true)

			if tt.friends {
				repo.friends[testID(1)] = map[pgtype.UUID]bool{testID(2): true}
			}

			if tt.name == "are friends error" {
				repo.areFriendsErr = tt.repoErr
			} else {
				repo.unfriendErr = tt.repoErr
			}

			svc := user_service.NewUserService(repo, notifRepo, &mockS3Client{}, nil)
			err := svc.Unfriend(context.Background(), tt.userID, tt.targetID)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr == nil && len(notifRepo.created) != 1 {
				t.Errorf("expected 1 notification, got %d", len(notifRepo.created))
			}
		})
	}
}

func TestFriendActions_NotificationFailure(t *testing.T) {
	tests := []struct {
		name       string
		getTypeErr error
		createErr  error
	}{
		{"type lookup fails", errors.New("type error"), nil},
		{"creation fails", nil, errors.New("creation error")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepo()
			alice := user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice", Settings: 1}
			bob := user_model.User{ID: testID(2), FirebaseUID: "fb-bob", Username: "bob", Settings: 2}

			repo.addUser(alice, true)
			repo.addUser(bob, true)
			repo.allowedNotifTypes[bob.Settings] = []int{1}

			notifRepo := &mockNotificationRepo{
				getTypeErr: tt.getTypeErr,
				createErr:  tt.createErr,
				typeIDs:    map[string]int{"Social": 1, "SolicitudAmistat": 6},
			}

			svc := user_service.NewUserService(repo, notifRepo, &mockS3Client{}, nil)

			_, sendErr := svc.SendFriendRequest(context.Background(), "fb-alice", "fb-bob")
			if sendErr != nil {
				t.Errorf("send friend request should succeed despite notification failure: %v", sendErr)
			}

			repo.friends[alice.ID] = map[pgtype.UUID]bool{bob.ID: true}

			_, acceptErr := svc.AcceptFriendRequest(context.Background(), "fb-alice", "fb-bob", time.Now())
			if acceptErr != nil {
				t.Errorf("accept should succeed despite notification failure: %v", acceptErr)
			}

			_, denyErr := svc.DenyFriendRequest(context.Background(), "fb-alice", "fb-bob", time.Now())
			if denyErr != nil {
				t.Errorf("deny should succeed despite notification failure: %v", denyErr)
			}

			err := svc.Unfriend(context.Background(), "fb-alice", "fb-bob")
			if err != nil {
				t.Errorf("unfriend should succeed despite notification failure: %v", err)
			}
		})
	}
}

func TestGetUserProfile_FirebaseUIDOnlyExposedToSelf(t *testing.T) {
	repo := newMockUserRepo()
	alice := user_model.User{ID: testID(1), FirebaseUID: "fb-alice", Username: "alice", Email: "alice@example.com", Settings: 1}
	bob := user_model.User{ID: testID(2), FirebaseUID: "fb-bob", Username: "bob", Email: "bob@example.com", Settings: 2}
	repo.addUser(alice, true)
	repo.addUser(bob, true)

	svc := user_service.NewUserService(repo, &mockNotificationRepo{}, &mockS3Client{}, nil)

	t.Run("other user by UUID omits firebase-uid from JSON", func(t *testing.T) {
		profile, err := svc.GetUserProfile(context.Background(), bob.ID.String(), alice.ID.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		raw, err := json.Marshal(profile)
		if err != nil {
			t.Fatalf("marshal profile: %v", err)
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("unmarshal profile: %v", err)
		}
		if _, exists := body["firebase-uid"]; exists {
			t.Fatalf("expected firebase-uid omitted from JSON for other user, got %s", string(raw))
		}
	})

	t.Run("own profile by UUID includes firebase-uid in JSON", func(t *testing.T) {
		profile, err := svc.GetUserProfile(context.Background(), alice.ID.String(), alice.ID.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		raw, err := json.Marshal(profile)
		if err != nil {
			t.Fatalf("marshal profile: %v", err)
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("unmarshal profile: %v", err)
		}
		if got, _ := body["firebase-uid"].(string); got != "fb-alice" {
			t.Fatalf("expected firebase-uid %q in own profile JSON, got %q", "fb-alice", got)
		}
	})
}

func TestGetSettings(t *testing.T) {
	var errSettingsRepository = errors.New("settings repository error")

	expectedSettings := user_model.Settings{
		ID:                 1,
		ShowPlans:          true,
		NotificationBefore: "2 days",
		Language:           "ca",
		PushEnabled:        true,
		AllowedNotifTypes:  []int{1, 2, 3},
	}

	tests := []struct {
		name    string
		userID  string
		setup   func(*mockUserRepo)
		want    user_model.Settings
		wantErr error
	}{
		{
			name:   "valid user settings",
			userID: "fb-alice",
			setup: func(repo *mockUserRepo) {
				alice := user_model.User{
					ID:          testID(1),
					FirebaseUID: "fb-alice",
					Username:    "alice",
					Settings:    1,
				}

				repo.addUser(alice, true)
				repo.languages[1] = "ca"
				repo.pushEnabled[1] = true
				repo.allowedNotifTypes[1] = []int{1, 2, 3}
				repo.notificationBefore[1] = "2 days"
			},
			want: expectedSettings,
		},
		{
			name:    "user not found",
			userID:  "fb-unknown",
			setup:   func(repo *mockUserRepo) {},
			wantErr: user_service.ErrUserNotFound,
		},
		{
			name:   "repository error retrieving settings",
			userID: "fb-alice",
			setup: func(repo *mockUserRepo) {
				alice := user_model.User{
					ID:          testID(1),
					FirebaseUID: "fb-alice",
					Username:    "alice",
					Settings:    1,
				}

				repo.addUser(alice, true)
				repo.getSettingsErr = errSettingsRepository
			},
			wantErr: errSettingsRepository,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepo()
			tt.setup(repo)

			svc := user_service.NewUserService(
				repo,
				&mockNotificationRepo{},
				&mockS3Client{},
				nil,
			)

			got, err := svc.GetSettings(context.Background(), tt.userID)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetSettings() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetSettings() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
