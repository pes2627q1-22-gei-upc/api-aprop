// Package report_model holds the reports (Denúncia) of users and unofficial events (US #41, #44).
package report_model

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/user_model"
)

// Types of report (Reports.Type): DenúnciaUsuari and DenúnciaEsdeveniment.
const (
	TypeUser  = "User"
	TypeEvent = "Event"
)

// States of a report (Denúncia.estat).
const (
	StatePending  = "Pending"
	StateAccepted = "Accepted"
	StateRejected = "Rejected"
)

// Report is a Denúncia with a summary of the users and the event it involves.
type Report struct {
	ID          int       `json:"id"`
	Type        string    `json:"type"`
	State       string    `json:"state"`
	Reason      string    `json:"reason"`
	DateCreated time.Time `json:"date-created"`
	// ExOfficio reports are created by the backend, already Accepted, when a moderator acts without a previous report
	ExOfficio bool `json:"ex-officio"`
	// Reporter is nil when the account of the reporter was deleted
	Reporter      *user_model.UserSummary `json:"reporter"`
	ReportedUser  *ReportedUser           `json:"reported-user"`  // only in reports of Type User
	ReportedEvent *ReportedEvent          `json:"reported-event"` // only in reports of Type Event
	ResolvedBy    *user_model.UserSummary `json:"resolved-by"`    // moderator that resolved it; nil while Pending
	DateResolved  *time.Time              `json:"date-resolved"`
	Resolution    *string                 `json:"resolution"`
}

// ReportedUser is the user reported in a DenúnciaUsuari.
type ReportedUser struct {
	user_model.UserSummary
	AccountState string `json:"account-state"`
}

// ReportedEvent is the unofficial event reported in a DenúnciaEsdeveniment.
type ReportedEvent struct {
	ID          int                     `json:"id"`
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Images      string                  `json:"images"`
	StartDate   *time.Time              `json:"start-date"`
	State       string                  `json:"state"`
	Creator     *user_model.UserSummary `json:"creator"`
}

// Filter selects the reports of GET /admin/reports. Empty fields do not filter.
type Filter struct {
	State string
	Type  string
	// EventID selects the reports about one event
	EventID int
	// InvolvedUser selects the reports against the user and against the events the user created
	InvolvedUser pgtype.UUID
	PageNum      int
	PageSize     int
}

// Page is a page of GET /admin/reports. Total counts every report that matches the filter.
type Page struct {
	Total    int64    `json:"total"`
	PageNum  int      `json:"page-num"`
	PageSize int      `json:"page-size"`
	Reports  []Report `json:"reports"`
}
