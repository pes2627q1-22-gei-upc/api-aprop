package report_service

import (
	"context"

	"api-aprop/internal/models/report_model"
)

// Service makes and lists the reports (Denúncia) of users and unofficial events.
type Service interface {
	// ReportUser makes a pending DenúnciaUsuari (US #41).
	ReportUser(ctx context.Context, reporterID, reportedUserID, reason string) (report_model.Report, error)
	// ReportEvent makes a pending DenúnciaEsdeveniment about an unofficial event (US #41).
	ReportEvent(ctx context.Context, reporterID string, eventID int, reason string) (report_model.Report, error)
	// ListReports returns a page of reports for the moderators (US #44).
	ListReports(ctx context.Context, filter report_model.Filter) (report_model.Page, error)
	// GetReport returns a report for the moderators (US #44).
	GetReport(ctx context.Context, id int) (report_model.Report, error)
}
