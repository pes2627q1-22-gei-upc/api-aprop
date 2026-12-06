package moderation_repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/moderation_model"
)

// CheckFunc applies the moderation rules (R7, R14) to the locked state of an event. An error aborts the transaction.
type CheckFunc func(target moderation_model.ReviewTarget) error

// UserCheckFunc applies the moderation rules (R14) to the locked state of a user. An error aborts the transaction.
type UserCheckFunc func(target moderation_model.UserTarget) error

// ReportCheckFunc applies the moderation rules (R14, R15) to the locked state of a report. An error aborts the
// transaction.
type ReportCheckFunc func(target moderation_model.ReportTarget) error

// DeactivateResult is what DeactivateUser changed.
type DeactivateResult struct {
	UserID          pgtype.UUID
	ReportID        int
	AcceptedCount   int64
	WithdrawnEvents int
	NotifiedUsers   int64
	// FirebaseUID is the account to disable in Firebase after the commit
	FirebaseUID string
}

// ReactivateResult is what ReactivateUser changed.
type ReactivateResult struct {
	RestoredEvents int64
	FirebaseUID    string
}

// ResolveResult is what ResolveReport changed: a deactivation or a withdrawal when an accepted report needed it.
type ResolveResult struct {
	Deactivation *DeactivateResult
	Withdrawal   *WithdrawResult
}

// WithdrawResult is what WithdrawEvent changed.
type WithdrawResult struct {
	EventID       int
	ReportID      int
	AcceptedCount int64
	NotifiedUsers int64
}

// Repository stores the moderation of the unofficial events.
type Repository interface {
	// ListUnofficialEvents returns a page of events, how many match the filter and the size of the whole backlog.
	ListUnofficialEvents(ctx context.Context, filter moderation_model.EventFilter) ([]moderation_model.UnofficialEvent, int64, int64, error)
	// GetUnofficialEvent returns ErrEventNotFound if the event does not exist and ErrNotUnofficial if it is official.
	GetUnofficialEvent(ctx context.Context, id int) (moderation_model.UnofficialEvent, error)
	// ApproveEvent locks the event, runs check and marks it Approved by admin, in one transaction.
	ApproveEvent(ctx context.Context, id int, admin pgtype.UUID, check CheckFunc) error
	// WithdrawEvent locks the event, runs check and, in one transaction: creates an ex officio DenúnciaEsdeveniment
	// already Accepted with the reason, accepts the pending reports about the event, marks it Withdrawn and notifies the
	// users signed up to it and its creator.
	WithdrawEvent(ctx context.Context, id int, admin pgtype.UUID, reason string, check CheckFunc) (WithdrawResult, error)
	// SetTextModeration stores the automatic check of the title and the description of an unofficial event (US #306).
	SetTextModeration(ctx context.Context, id int, result moderation_model.TextModeration) error
	// ListUncheckedTexts returns up to limit unofficial events whose text was never checked.
	ListUncheckedTexts(ctx context.Context, limit int) ([]moderation_model.EventText, error)
	// SetImageModeration locks the event, runs check and stores the analysis of its image by admin (US #307). It returns
	// ErrImageChanged if image is no longer the image of the event.
	SetImageModeration(ctx context.Context, id int, admin pgtype.UUID, image string, result moderation_model.ImageModeration, check CheckFunc) error

	// ListUsers returns a page of users for the moderators and how many match the filter (US #338).
	ListUsers(ctx context.Context, filter moderation_model.UserFilter) ([]moderation_model.User, int64, error)
	// GetUser returns ErrUserNotFound if the user does not exist.
	GetUser(ctx context.Context, id pgtype.UUID) (moderation_model.User, error)
	// DeactivateUser locks the user, runs check and, in one transaction: creates an ex officio DenúnciaUsuari already
	// Accepted with the reason (R6), accepts the pending reports about the user, deactivates the account and withdraws the
	// unofficial events of the user (R7), notifying the users signed up to them.
	DeactivateUser(ctx context.Context, id, admin pgtype.UUID, reason string, check UserCheckFunc) (DeactivateResult, error)
	// ReactivateUser locks the user, runs check, activates the account and restores the events withdrawn by the
	// deactivation.
	ReactivateUser(ctx context.Context, id, admin pgtype.UUID, check UserCheckFunc) (ReactivateResult, error)
	// ResolveReport locks the target of the report and the report, runs check and accepts or rejects it. Accepting a
	// DenúnciaUsuari deactivates the user and accepting a DenúnciaEsdeveniment withdraws the event, with this report as
	// the justification (R6, R7), unless they already were. It returns ErrReportNotFound if the report does not exist.
	ResolveReport(ctx context.Context, id int, admin pgtype.UUID, decision, resolution string, check ReportCheckFunc) (ResolveResult, error)
}
