package report_repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/report_model"
)

// ReportableEvent tells whether an event can be reported: only unofficial events can (R14 is checked with Creator).
type ReportableEvent struct {
	IsUnofficial bool
	Creator      pgtype.UUID
	State        string
}

// Repository stores the reports (Denúncia).
type Repository interface {
	// CreateUserReport stores a pending DenúnciaUsuari and returns its ID. It returns ErrUserNotFound if the reported
	// user does not exist and ErrAlreadyReported if the reporter already has a pending report against the user.
	CreateUserReport(ctx context.Context, reporter, reported pgtype.UUID, reason string) (int, error)
	// CreateEventReport stores a pending DenúnciaEsdeveniment and returns its ID. It returns ErrEventNotFound if the
	// event is not unofficial and ErrAlreadyReported if the reporter already has a pending report about it.
	CreateEventReport(ctx context.Context, reporter pgtype.UUID, eventID int, reason string) (int, error)
	// GetReportableEvent returns ErrEventNotFound if the event does not exist.
	GetReportableEvent(ctx context.Context, eventID int) (ReportableEvent, error)
	UserExists(ctx context.Context, id pgtype.UUID) (bool, error)
	// ListReports returns a page of the reports that match the filter and how many match it in total.
	ListReports(ctx context.Context, filter report_model.Filter) ([]report_model.Report, int64, error)
	// GetReport returns ErrReportNotFound if the report does not exist.
	GetReport(ctx context.Context, id int) (report_model.Report, error)
}
