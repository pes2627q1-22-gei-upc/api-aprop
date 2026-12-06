package moderation_repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/moderation_model"
)

// CheckFunc applies the moderation rules (R7, R14) to the locked state of an event. An error aborts the transaction.
type CheckFunc func(target moderation_model.ReviewTarget) error

// WithdrawResult is what WithdrawEvent changed.
type WithdrawResult struct {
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
}
