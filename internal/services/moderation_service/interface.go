package moderation_service

import (
	"context"

	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/models/moderation_model"
)

// Service is the moderation of the unofficial events from the admin webapp (US #335, #43).
type Service interface {
	// ListUnofficialEvents returns a page of the backlog of unofficial events.
	ListUnofficialEvents(ctx context.Context, filter moderation_model.EventFilter) (moderation_model.EventPage, error)
	// GetUnofficialEvent returns the moderation card of an unofficial event, with its reports.
	GetUnofficialEvent(ctx context.Context, id int) (moderation_model.UnofficialEventDetail, error)
	// ApproveEvent marks an unofficial event as reviewed, so it leaves the backlog (R14).
	ApproveEvent(ctx context.Context, admin admin_model.Admin, id int) (moderation_model.UnofficialEvent, error)
	// WithdrawEvent withdraws an unofficial event with an ex officio report (R7, R14, R15) and notifies its users.
	WithdrawEvent(ctx context.Context, admin admin_model.Admin, id int, reason string) (moderation_model.Withdrawal, error)
	// ScanImage stores the nsfwjs analysis of the image of an unofficial event (US #307, R14).
	ScanImage(ctx context.Context, admin admin_model.Admin, id int, scan moderation_model.ImageScan) (moderation_model.UnofficialEvent, error)
}
