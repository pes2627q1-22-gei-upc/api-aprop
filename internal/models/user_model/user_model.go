package user_model

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/xp_model"
)

// User is the profile stored in the database. FirebaseUID links it with its Firebase Auth account.
type User struct {
	ID             pgtype.UUID `json:"id"`
	FirebaseUID    string      `json:"firebase-uid"`
	Username       string      `json:"username"`
	Name           string      `json:"name,omitempty"`
	Email          string      `json:"email"`
	ProfilePicture string      `json:"profile-picture"`
	Biography      string      `json:"biography"`
	DateRegistered time.Time   `json:"date-registered"`
	AccountState   int         `json:"account-state"`
	Experience     int         `json:"experience"`
	Level          *int        `json:"level"`        // nil until the user reaches the first level
	ActiveBadge    *int        `json:"active-badge"` // nil when no badge is selected
	Rating         *float32    `json:"rating"`       // nil until the user is rated
	Settings       int         `json:"settings"`
}

// UserProfile is the full or public profile representation with derived counters and privacy settings.
type UserProfile struct {
	ID                     pgtype.UUID      `json:"id"`
	FirebaseUID            string           `json:"firebase-uid,omitempty"`
	Username               string           `json:"username"`
	Name                   string           `json:"name"`
	Email                  string           `json:"email,omitempty"`
	ProfilePicture         string           `json:"profile-picture"`
	Biography              string           `json:"biography"`
	DateRegistered         time.Time        `json:"date-registered"`
	AccountState           int              `json:"account-state"`
	Experience             int              `json:"experience"`
	Level                  int              `json:"level"`
	LevelName              string           `json:"level-name"`
	CurrentLevelExperience int              `json:"current-level-experience"`
	NextLevelExperience    *int             `json:"next-level-experience"`
	Badges                 []xp_model.Badge `json:"badges"`
	ActiveBadge            *int             `json:"active-badge"`
	Reliability            *float32         `json:"reliability"`
	FriendsCount           int              `json:"friends-count"`
	PlansCount             int              `json:"plans-count"`
	CompletedPlansCount    int              `json:"completed-plans-count"`
	ShowPlans              bool             `json:"show-plans"`
	Language               string           `json:"language,omitempty"`     // only in the own profile
	PushEnabled            *bool            `json:"push-enabled,omitempty"` // only in the own profile
	IsFriend               *bool            `json:"is-friend,omitempty"`
	PlansVisible           bool             `json:"plans-visible"`
}

// ReceivedRating is a Valoració given by an attendee to a NoOficial event created by the user.
type ReceivedRating struct {
	EventID    int       `json:"event-id"`
	EventTitle string    `json:"event-title"`
	Rating     int       `json:"rating"`
	RatingDate time.Time `json:"rating-date"`
}

// SyncResult is the result of syncing a Firebase user with the database.
type SyncResult struct {
	User    User `json:"user"`
	Created bool `json:"created"` // true when the user signed in for the first time
}

type FriendRequest struct {
	Sender       pgtype.UUID `json:"sender-id"`
	Receiver     pgtype.UUID `json:"receiver-id"`
	DateSent     time.Time   `json:"date-sent"`
	State        string      `json:"state"`
	DateResolved time.Time   `json:"date-resolved"`
}

type Settings struct {
	ID                 int    `json:"id"`
	ShowPlans          bool   `json:"show-plans"`
	NotificationBefore string `json:"notification-before"`
	AllowedNotifTypes  []int  `json:"allowed-notif-types"`
	Language           string `json:"language"` // ca, es or en
	PushEnabled        bool   `json:"push-enabled"`
}

// UserSummary is a user in a list, like the results of GET /users?q=.
type UserSummary struct {
	ID             pgtype.UUID `json:"id"`
	Username       string      `json:"username"`
	Name           string      `json:"name"`
	ProfilePicture string      `json:"profile-picture"`
}

// BlockedUser is a user in the list of GET /users/me/blocked, with the date it was blocked.
type BlockedUser struct {
	UserSummary
	DateBlocked time.Time `json:"date-blocked"`
}

// UserSearchResult is a page of GET /users?q=. Total counts every match, not only the ones in the page.
type UserSearchResult struct {
	Query    string        `json:"query"`
	Total    int64         `json:"total"`
	PageNum  int           `json:"page-num"`
	PageSize int           `json:"page-size"`
	Users    []UserSummary `json:"users"`
}
