// Package moderation_model holds the models of the moderation of unofficial events and users in the admin webapp
// (US #335, #43, #306, #307, #338, #42).
package moderation_model

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
)

// Review status of an unofficial event (UnofficialEvents.ReviewStatus).
const (
	ReviewPending   = "Pending"
	ReviewApproved  = "Approved"
	ReviewWithdrawn = "Withdrawn"
)

// Creator is the author of an unofficial event, as the moderators see it.
type Creator struct {
	user_model.UserSummary
	Email        string `json:"email"`
	AccountState string `json:"account-state"`
}

// UnofficialEvent is a NoOficial event in the backlog of the admin webapp.
type UnofficialEvent struct {
	ID           int        `json:"id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Images       string     `json:"images"`
	Place        string     `json:"place"`
	Municipality string     `json:"municipality"`
	Address      string     `json:"address"`
	StartDate    time.Time  `json:"start-date"`
	EndDate      *time.Time `json:"end-date"`
	DateCreated  time.Time  `json:"date-created"`
	// State is NoOficial.estat: Active, Cancelled or Withdrawn
	State        string                  `json:"state"`
	ReviewStatus string                  `json:"review-status"`
	ReviewedBy   *user_model.UserSummary `json:"reviewed-by"`
	ReviewedAt   *time.Time              `json:"reviewed-at"`
	Creator      Creator                 `json:"creator"`
	// PendingReports counts the pending DenúnciaEsdeveniment about the event
	PendingReports int `json:"pending-reports"`
	// WithdrawnByDeactivation marks the events withdrawn because their creator was deactivated (R7)
	WithdrawnByDeactivation bool `json:"withdrawn-by-deactivation"`
	ContentAlerts
}

// ContentAlerts are the automatic alerts of illicit content of an event (US #306, #307). The scores go from 0 to 1 and
// are null while the text or the image has not been checked.
type ContentAlerts struct {
	TextWarning       bool       `json:"text-warning"`
	TextWarningReason string     `json:"text-warning-reason"`
	TextRiskScore     *float32   `json:"text-risk-score"`
	TextCheckedAt     *time.Time `json:"text-checked-at"`
	// ImageScanned is false until the admin webapp analyses the current image with nsfwjs
	ImageScanned      bool       `json:"image-scanned"`
	ImageWarning      bool       `json:"image-warning"`
	ImageWarningLabel string     `json:"image-warning-label"`
	ImageRiskScore    *float32   `json:"image-risk-score"`
	ImageScannedAt    *time.Time `json:"image-scanned-at"`
}

// TextModeration is the result of checking the title and the description of an event. Reason names the categories and
// the fragments found, for the moderator.
type TextModeration struct {
	Warning bool
	Reason  string
	Score   float32
}

// EventText is the text of an unofficial event that has to be checked.
type EventText struct {
	ID          int
	Title       string
	Description string
}

// Classes of the nsfwjs image classifier. Porn, Hentai and Sexy are the risky ones.
const (
	ImageClassDrawing = "Drawing"
	ImageClassHentai  = "Hentai"
	ImageClassNeutral = "Neutral"
	ImageClassPorn    = "Porn"
	ImageClassSexy    = "Sexy"
)

// ImagePrediction is one class of the nsfwjs classification of an image, as the admin webapp sends it.
type ImagePrediction struct {
	ClassName   string  `json:"class-name"`
	Probability float32 `json:"probability"`
}

// ImageScan is the nsfwjs classification of the image of an event. Image is the URL that was analysed: it must still be
// the image of the event when the result is stored.
type ImageScan struct {
	Image       string            `json:"image"`
	Predictions []ImagePrediction `json:"predictions"`
}

// ImageModeration is the alert computed from an ImageScan: the riskiest class and its probability.
type ImageModeration struct {
	Warning bool
	Label   string
	Score   float32
}

// UnofficialEventDetail is the moderation card of an event: the event and every report about it.
type UnofficialEventDetail struct {
	UnofficialEvent
	Reports []report_model.Report `json:"reports"`
}

// EventFilter selects the events of GET /admin/events/unofficial. Empty fields do not filter.
type EventFilter struct {
	ReviewStatus string
	// Query matches the title or the creator username or email
	Query string
	// OnlyFlagged keeps the events with a text or image alert, highest risk first (US #306, #307)
	OnlyFlagged bool
	// ImageScanned keeps the events whose image was (true) or was not (false) analysed yet
	ImageScanned *bool
	// Creator keeps the events of one user
	Creator  pgtype.UUID
	PageNum  int
	PageSize int
}

// EventPage is a page of GET /admin/events/unofficial. Total counts the events that match the filter and PendingCount
// the size of the whole backlog (events not reviewed yet).
type EventPage struct {
	Total        int64             `json:"total"`
	PendingCount int64             `json:"pending-count"`
	PageNum      int               `json:"page-num"`
	PageSize     int               `json:"page-size"`
	Events       []UnofficialEvent `json:"events"`
}

// ReviewTarget is the state of an unofficial event that the moderation rules check before changing it.
type ReviewTarget struct {
	Creator      pgtype.UUID
	State        string
	ReviewStatus string
}

// Withdrawal is the result of withdrawing an unofficial event (Retirat).
type Withdrawal struct {
	Event UnofficialEvent `json:"event"`
	// ReportID is the DenúnciaEsdeveniment that justifies the withdrawal (R7): the ex officio one when there was none
	ReportID      int   `json:"report-id"`
	AcceptedCount int64 `json:"accepted-reports"`
	NotifiedUsers int64 `json:"notified-users"`
}
