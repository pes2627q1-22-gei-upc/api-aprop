package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/postgres/sqlc"
	"api-aprop/internal/repositories/report_repository"
)

// ReportRepository stores the reports of users and unofficial events (US #41, #44).
type ReportRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ report_repository.Repository = (*ReportRepository)(nil)

func NewReportRepository(pool *pgxpool.Pool) *ReportRepository {
	return &ReportRepository{pool: pool, queries: sqlc.New(pool)}
}

func (r *ReportRepository) CreateUserReport(ctx context.Context, reporter, reported pgtype.UUID, reason string) (int, error) {
	id, err := r.queries.CreateUserReport(ctx, sqlc.CreateUserReportParams{Reporter: reporter, ReportedUser: reported, Reason: reason})
	if err != nil {
		return 0, mapCreateReportError(fmt.Sprintf("report user %s", reported.String()), err, report_repository.ErrUserNotFound)
	}
	return int(id), nil
}

func (r *ReportRepository) CreateEventReport(ctx context.Context, reporter pgtype.UUID, eventID int, reason string) (int, error) {
	id, err := r.queries.CreateEventReport(ctx, sqlc.CreateEventReportParams{Reporter: reporter, ReportedEvent: int32(eventID), Reason: reason})
	if err != nil {
		return 0, mapCreateReportError(fmt.Sprintf("report event %d", eventID), err, report_repository.ErrEventNotFound)
	}
	return int(id), nil
}

// mapCreateReportError turns the violation of the pending report indexes into ErrAlreadyReported and a missing target
// (foreign key) into notFound.
func mapCreateReportError(action string, err error, notFound error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case uniqueViolation:
			return fmt.Errorf("%s: %w", action, report_repository.ErrAlreadyReported)
		case foreignKeyViolation:
			return fmt.Errorf("%s: %w", action, notFound)
		}
	}
	return fmt.Errorf("%s: %w", action, err)
}

func (r *ReportRepository) GetReportableEvent(ctx context.Context, eventID int) (report_repository.ReportableEvent, error) {
	row, err := r.queries.GetReportableEvent(ctx, int32(eventID))
	if errors.Is(err, pgx.ErrNoRows) {
		return report_repository.ReportableEvent{}, fmt.Errorf("get event %d: %w", eventID, report_repository.ErrEventNotFound)
	}
	if err != nil {
		return report_repository.ReportableEvent{}, fmt.Errorf("get event %d: %w", eventID, err)
	}
	return report_repository.ReportableEvent{IsUnofficial: row.IsUnofficial, Creator: row.Creator, State: row.State}, nil
}

func (r *ReportRepository) UserExists(ctx context.Context, id pgtype.UUID) (bool, error) {
	exists, err := r.queries.UserExists(ctx, id)
	if err != nil {
		return false, fmt.Errorf("check user %s: %w", id.String(), err)
	}
	return exists, nil
}

func (r *ReportRepository) ListReports(ctx context.Context, filter report_model.Filter) ([]report_model.Report, int64, error) {
	rows, err := r.queries.ListReports(ctx, sqlc.ListReportsParams{
		State:        optionalText(filter.State),
		Type:         optionalText(filter.Type),
		EventID:      optionalInt(filter.EventID),
		InvolvedUser: filter.InvolvedUser,
		PageSize:     int32(filter.PageSize),
		PageOffset:   int32(filter.PageNum * filter.PageSize),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list reports: %w", err)
	}
	total, err := r.queries.CountReports(ctx, sqlc.CountReportsParams{
		State:        optionalText(filter.State),
		Type:         optionalText(filter.Type),
		EventID:      optionalInt(filter.EventID),
		InvolvedUser: filter.InvolvedUser,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count reports: %w", err)
	}
	reports := make([]report_model.Report, len(rows))
	for i, row := range rows {
		reports[i] = toReportModel(row)
	}
	return reports, total, nil
}

func (r *ReportRepository) GetReport(ctx context.Context, id int) (report_model.Report, error) {
	rows, err := r.queries.ListReports(ctx, sqlc.ListReportsParams{ID: optionalInt(id), PageSize: 1})
	if err != nil {
		return report_model.Report{}, fmt.Errorf("get report %d: %w", id, err)
	}
	if len(rows) == 0 {
		return report_model.Report{}, fmt.Errorf("get report %d: %w", id, report_repository.ErrReportNotFound)
	}
	return toReportModel(rows[0]), nil
}

func toReportModel(row sqlc.ListReportsRow) report_model.Report {
	report := report_model.Report{
		ID:          int(row.ID),
		Type:        row.Type,
		State:       row.State,
		Reason:      row.Reason,
		DateCreated: row.Datecreated.Time,
		ExOfficio:   row.Exofficio,
		Reporter:    userSummary(row.Reporter, row.ReporterUsername, row.ReporterName, row.ReporterPicture),
		ResolvedBy:  userSummary(row.Resolvedby, row.ResolverUsername, row.ResolverName, row.ResolverPicture),
	}
	if row.Dateresolved.Valid {
		resolved := row.Dateresolved.Time
		report.DateResolved = &resolved
	}
	if row.Resolution.Valid {
		resolution := row.Resolution.String
		report.Resolution = &resolution
	}
	if summary := userSummary(row.Reporteduser, row.ReportedUsername, row.ReportedName, row.ReportedPicture); summary != nil {
		report.ReportedUser = &report_model.ReportedUser{UserSummary: *summary, AccountState: row.ReportedAccountState.String}
	}
	if row.Reportedevent.Valid {
		event := &report_model.ReportedEvent{
			ID:          int(row.Reportedevent.Int32),
			Title:       row.EventTitle.String,
			Description: row.EventDescription.String,
			Images:      row.EventImages.String,
			State:       row.EventState,
			Creator:     userSummary(row.EventCreator, row.CreatorUsername, row.CreatorName, row.CreatorPicture),
		}
		if row.EventStartDate.Valid {
			start := row.EventStartDate.Time
			event.StartDate = &start
		}
		report.ReportedEvent = event
	}
	return report
}

// userSummary returns nil when the user is NULL (no user, or its account was deleted).
func userSummary(id pgtype.UUID, username, name, picture pgtype.Text) *user_model.UserSummary {
	if !id.Valid || !username.Valid {
		return nil
	}
	return &user_model.UserSummary{ID: id, Username: username.String, Name: name.String, ProfilePicture: picture.String}
}

func optionalText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func optionalInt(n int) pgtype.Int4 {
	return pgtype.Int4{Int32: int32(n), Valid: n != 0}
}
