package moderation_model

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
)

// Account states of a user (AccountStates.Name, estatCompte).
const (
	AccountActive      = "Active"
	AccountDeactivated = "Deactivated"
)

// User is a user as the moderators see it (US #338).
type User struct {
	user_model.UserSummary
	Email          string    `json:"email"`
	AccountState   string    `json:"account-state"`
	IsAdmin        bool      `json:"is-admin"`
	DateRegistered time.Time `json:"date-registered"`
	// PendingReports and AcceptedReports count the DenúnciaUsuari against the user
	PendingReports   int `json:"pending-reports"`
	AcceptedReports  int `json:"accepted-reports"`
	UnofficialEvents int `json:"unofficial-events"`
	// Deactivation is only set while the account is Deactivated
	DeactivatedBy      *user_model.UserSummary `json:"deactivated-by"`
	DeactivatedAt      *time.Time              `json:"deactivated-at"`
	DeactivationReason *string                 `json:"deactivation-reason"`
}

// UserDetail is the moderation card of a user: the user, the unofficial events they created and the reports against
// them or their events.
type UserDetail struct {
	User
	Events  []UnofficialEvent     `json:"events"`
	Reports []report_model.Report `json:"reports"`
}

// UserFilter selects the users of GET /admin/users. Empty fields do not filter.
type UserFilter struct {
	AccountState string
	// Query matches the username, the name or the email
	Query string
	// OnlyReported keeps the users with pending reports against them, the most reported first
	OnlyReported bool
	PageNum      int
	PageSize     int
}

// UserPage is a page of GET /admin/users.
type UserPage struct {
	Total    int64  `json:"total"`
	PageNum  int    `json:"page-num"`
	PageSize int    `json:"page-size"`
	Users    []User `json:"users"`
}

// UserTarget is the state of a user that the moderation rules check before changing it.
type UserTarget struct {
	ID           pgtype.UUID
	FirebaseUID  string
	AccountState string
	IsAdmin      bool
}

// Deactivation is the result of deactivating a user (Desactivat).
type Deactivation struct {
	User User `json:"user"`
	// ReportID is the DenúnciaUsuari that justifies the deactivation (R6): the resolved one or an ex officio one
	ReportID        int   `json:"report-id"`
	AcceptedReports int64 `json:"accepted-reports"`
	WithdrawnEvents int   `json:"withdrawn-events"`
	NotifiedUsers   int64 `json:"notified-users"`
	// FirebaseSynced is false when the Firebase account could not be disabled: the API rejects the user anyway
	FirebaseSynced bool `json:"firebase-synced"`
}

// Reactivation is the result of reactivating a user.
type Reactivation struct {
	User           User  `json:"user"`
	RestoredEvents int64 `json:"restored-events"`
	FirebaseSynced bool  `json:"firebase-synced"`
}

// Decisions of a moderator on a report.
const (
	DecisionAccept = "accept"
	DecisionReject = "reject"
)

// ReportTarget is the state of a report and its target that the moderation rules check before resolving it.
type ReportTarget struct {
	Type         string
	State        string
	ReportedUser UserTarget
	// EventCreator is the creator of the reported event (reports of Type Event)
	EventCreator pgtype.UUID
	EventState   string
}

// ReportResolution is the result of resolving a report. Accepting a DenúnciaUsuari deactivates the user and accepting a
// DenúnciaEsdeveniment withdraws the event, unless they already were.
type ReportResolution struct {
	Report       report_model.Report `json:"report"`
	Deactivation *Deactivation       `json:"deactivation,omitempty"`
	Withdrawal   *Withdrawal         `json:"withdrawal,omitempty"`
}
