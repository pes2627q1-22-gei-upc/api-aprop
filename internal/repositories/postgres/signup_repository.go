package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/signup_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/repositories/postgres/sqlc"
	"api-aprop/internal/repositories/signup_repository"
)

const foreignKeyViolation = "23503"

// SignUpRepository stores sign ups in Postgres using the sqlc generated queries.
type SignUpRepository struct {
	pool     *pgxpool.Pool
	queries  *sqlc.Queries
	location *time.Location
}

var _ signup_repository.Repository = (*SignUpRepository)(nil)

func NewSignUpRepository(pool *pgxpool.Pool, locations ...*time.Location) *SignUpRepository {
	return &SignUpRepository{pool: pool, queries: sqlc.New(pool), location: appLocation(locations)}
}

// Create inserts the sign up unless the user is already signed up to the event.
// TODO(DP-012): without a UNIQUE (UserID, Event) constraint concurrent requests can still duplicate the sign up.
func (r *SignUpRepository) Create(ctx context.Context, userID string, eventID int) (bool, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return false, err
	}
	rows, err := r.queries.CreateSignUp(ctx, sqlc.CreateSignUpParams{UserID: uid, EventID: int32(eventID)})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		return false, fmt.Errorf("sign up to event %d: %w", eventID, signup_repository.ErrEventNotFound)
	}
	if err != nil {
		return false, fmt.Errorf("sign up to event %d: %w", eventID, err)
	}
	return rows > 0, nil
}

func (r *SignUpRepository) Delete(ctx context.Context, userID string, eventID int) (bool, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return false, err
	}
	rows, err := r.queries.DeleteSignUp(ctx, sqlc.DeleteSignUpParams{UserID: uid, EventID: int32(eventID)})
	if err != nil {
		return false, fmt.Errorf("unenroll from event %d: %w", eventID, err)
	}
	return rows > 0, nil
}

func (r *SignUpRepository) SetAttendance(ctx context.Context, userID string, eventID int, attendance *bool, award *xp_model.Award) (bool, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return false, err
	}
	params := sqlc.SetSignUpAttendanceParams{UserID: uid, EventID: int32(eventID)}
	if attendance != nil {
		params.Attendance = pgtype.Bool{Bool: *attendance, Valid: true}
	}
	var rows int64
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var txErr error
		rows, txErr = r.queries.WithTx(tx).SetSignUpAttendance(ctx, params)
		if txErr != nil || rows == 0 || award == nil {
			return txErr
		}
		if attendance == nil || !attendanceBool(attendance) {
			return nil
		}
		entityID := eventID
		awardValue := *award
		awardValue.EntityID = &entityID
		_, txErr = awardXPTx(ctx, tx, uid, awardValue, eventAwardDate(time.Now(), r.location))
		return txErr
	})
	if err != nil {
		return false, fmt.Errorf("set attendance for event %d: %w", eventID, err)
	}
	return rows > 0, nil
}

func attendanceBool(attendance *bool) bool { return attendance != nil && *attendance }

func (r *SignUpRepository) CountSignUps(ctx context.Context, eventID int) (int, error) {
	count, err := r.queries.CountEventSignUps(ctx, int32(eventID))
	if err != nil {
		return 0, fmt.Errorf("count sign ups for event %d: %w", eventID, err)
	}
	return int(count), nil
}

func (r *SignUpRepository) IsSignedUp(ctx context.Context, userID string, eventID int) (bool, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return false, err
	}
	signedUp, err := r.queries.IsUserSignedUp(ctx, sqlc.IsUserSignedUpParams{UserID: uid, EventID: int32(eventID)})
	if err != nil {
		return false, fmt.Errorf("check sign up for user %s and event %d: %w", userID, eventID, err)
	}
	return signedUp, nil
}

func (r *SignUpRepository) GetAttendance(ctx context.Context, userID string, eventID int) (*bool, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return nil, err
	}
	attendance, err := r.queries.GetAttendance(ctx, sqlc.GetAttendanceParams{Userid: uid, Event: int32(eventID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("check attendance for user %s and event %d: %w", userID, eventID, err)
	}
	var ret *bool
	if attendance.Valid {
		b := attendance.Bool
		ret = &b
	}
	return ret, nil
}

func (r *SignUpRepository) ListUserEvents(ctx context.Context, userID string, dateRange signup_model.DateRange) ([]event_model.Event, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return nil, err
	}
	params := sqlc.ListUserSignedUpEventsParams{UserID: uid}
	if dateRange.From != nil {
		params.FromDate = pgtype.Timestamptz{
			Time:  *dateRange.From,
			Valid: true,
		}
	}
	if dateRange.To != nil {
		params.ToDate = pgtype.Timestamptz{
			Time:  *dateRange.To,
			Valid: true,
		}
	}
	rows, err := r.queries.ListUserSignedUpEvents(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list events of user %s: %w", userID, err)
	}
	events := signUpRowsToEvents(rows)
	return events, nil
}

func signUpRowsToEvents(rows []sqlc.ListUserSignedUpEventsRow) []event_model.Event {
	currentevent := sqlc.ListUserSignedUpEventsRow{}
	events := []event_model.Event{}
	cats := []string{}
	for _, row := range rows {
		if currentevent.ID == 0 {
			currentevent = row
		}
		if row.ID != currentevent.ID {
			events = append(events, toModelExtended(sqlc.GetEventRow{
				ID:           currentevent.ID,
				Title:        currentevent.Title,
				Subtitle:     currentevent.Subtitle,
				Description:  currentevent.Description,
				Schedule:     currentevent.Schedule,
				Tickets:      currentevent.Tickets,
				Url:          currentevent.Url,
				Ticketsurl:   currentevent.Ticketsurl,
				Free:         currentevent.Free,
				Permanent:    currentevent.Permanent,
				Modality:     currentevent.Modality,
				Relatedurls:  currentevent.Relatedurls,
				Urlnames:     currentevent.Urlnames,
				Images:       currentevent.Images,
				Videos:       currentevent.Videos,
				Email:        currentevent.Email,
				Phone:        currentevent.Phone,
				Activityurl:  currentevent.Activityurl,
				Startdate:    currentevent.Startdate,
				Enddate:      currentevent.Enddate,
				Place:        currentevent.Place,
				Latitude:     currentevent.Latitude,
				Longitude:    currentevent.Longitude,
				PostalCode:   currentevent.PostalCode,
				Municipality: currentevent.Municipality,
				Region:       currentevent.Region,
				Address:      currentevent.Address,
				Code:         currentevent.Code,
				Creator:      currentevent.Creator,
				Datecreated:  currentevent.Datecreated,
				State:        currentevent.State,
			}, cats))
			cats = []string{}
			currentevent = row
		}
		cats = append(cats, row.Category)
	}

	if currentevent.ID != 0 {
		events = append(events, toModelExtended(sqlc.GetEventRow{
			ID:           currentevent.ID,
			Title:        currentevent.Title,
			Subtitle:     currentevent.Subtitle,
			Description:  currentevent.Description,
			Schedule:     currentevent.Schedule,
			Tickets:      currentevent.Tickets,
			Url:          currentevent.Url,
			Ticketsurl:   currentevent.Ticketsurl,
			Free:         currentevent.Free,
			Permanent:    currentevent.Permanent,
			Modality:     currentevent.Modality,
			Relatedurls:  currentevent.Relatedurls,
			Urlnames:     currentevent.Urlnames,
			Images:       currentevent.Images,
			Videos:       currentevent.Videos,
			Email:        currentevent.Email,
			Phone:        currentevent.Phone,
			Activityurl:  currentevent.Activityurl,
			Startdate:    currentevent.Startdate,
			Enddate:      currentevent.Enddate,
			Place:        currentevent.Place,
			Latitude:     currentevent.Latitude,
			Longitude:    currentevent.Longitude,
			PostalCode:   currentevent.PostalCode,
			Municipality: currentevent.Municipality,
			Region:       currentevent.Region,
			Address:      currentevent.Address,
			Code:         currentevent.Code,
			Creator:      currentevent.Creator,
			Datecreated:  currentevent.Datecreated,
			State:        currentevent.State,
		}, cats))
	}

	return events
}

func (r *SignUpRepository) ListUserAttendedEvents(ctx context.Context, userID string, requesterID string, dateRange signup_model.DateRange) ([]event_model.Event, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return nil, err
	}
	user, err := r.queries.GetUserByUUID(ctx, uid)
	if err != nil {
		return nil, signup_repository.ErrUserNotFound
	}
	reqid, err := user_model.ParseID(requesterID)
	if err != nil {
		return nil, err
	}

	if uid != reqid {
		settingsrows, err := r.queries.GetSettings(ctx, user.Settings)
		if err != nil {
			return nil, err
		}
		settings := toSettings(settingsrows, "", false)
		if !settings.ShowPlans {
			return nil, signup_repository.ErrPrivatePlans
		}
		friends, err := r.queries.AreFriends(ctx, sqlc.AreFriendsParams{User1: uid, User2: reqid})
		if err != nil {
			return nil, err
		}
		if !friends {
			return nil, signup_repository.ErrPrivatePlans
		}
	}

	params := sqlc.ListUserAttendedEventsParams{UserID: uid}
	if dateRange.From != nil {
		params.FromDate = pgtype.Timestamptz{
			Time:  *dateRange.From,
			Valid: true,
		}
	}
	if dateRange.To != nil {
		params.ToDate = pgtype.Timestamptz{
			Time:  *dateRange.To,
			Valid: true,
		}
	}
	rows, err := r.queries.ListUserAttendedEvents(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list events of user %s: %w", userID, err)
	}
	signuprows := []sqlc.ListUserSignedUpEventsRow{}
	for _, row := range rows {
		signuprows = append(signuprows, sqlc.ListUserSignedUpEventsRow(row))
	}
	return signUpRowsToEvents(signuprows), nil
}

func (r *SignUpRepository) ListPendingGoogleExport(ctx context.Context, userID string) ([]event_model.Event, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListPendingGoogleExport(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("list events pending google export for user %s: %w", userID, err)
	}
	events := make([]event_model.Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, pendingExportEventToModel(row))
	}
	return events, nil
}

func (r *SignUpRepository) CountExportedGoogle(ctx context.Context, userID string) (int, error) {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return 0, err
	}
	count, err := r.queries.CountExportedGoogleEvents(ctx, uid)
	if err != nil {
		return 0, fmt.Errorf("count google exports of user %s: %w", userID, err)
	}
	return int(count), nil
}

func (r *SignUpRepository) MarkExportedGoogle(ctx context.Context, userID string, eventID int) error {
	uid, err := user_model.ParseID(userID)
	if err != nil {
		return err
	}
	if _, err := r.queries.MarkSignUpExportedGoogle(ctx, sqlc.MarkSignUpExportedGoogleParams{UserID: uid, EventID: int32(eventID)}); err != nil {
		return fmt.Errorf("mark event %d exported to google for user %s: %w", eventID, userID, err)
	}
	return nil
}

// pendingExportEventToModel reuses the agenda mapping. The two sqlc rows have the same fields.
func pendingExportEventToModel(row sqlc.ListPendingGoogleExportRow) event_model.Event {
	return signedUpEventToModel(sqlc.ListUserSignedUpEventsRow{
		ID:           row.ID,
		Title:        row.Title,
		Subtitle:     row.Subtitle,
		Description:  row.Description,
		Schedule:     row.Schedule,
		Url:          row.Url,
		Tickets:      row.Tickets,
		Ticketsurl:   row.Ticketsurl,
		Free:         row.Free,
		Permanent:    row.Permanent,
		Modality:     row.Modality,
		Images:       row.Images,
		Videos:       row.Videos,
		Email:        row.Email,
		Place:        row.Place,
		Latitude:     row.Latitude,
		Longitude:    row.Longitude,
		PostalCode:   row.PostalCode,
		Municipality: row.Municipality,
		Region:       row.Region,
		Address:      row.Address,
		Phone:        row.Phone,
		Activityurl:  row.Activityurl,
		Startdate:    row.Startdate,
		Enddate:      row.Enddate,
		Relatedurls:  row.Relatedurls,
		Urlnames:     row.Urlnames,
	})
}

// signedUpEventToModel reuses toModel so both queries map events the same way.
func signedUpEventToModel(row sqlc.ListUserSignedUpEventsRow) event_model.Event {
	return toModelExtended(sqlc.GetEventRow{
		ID:           row.ID,
		Title:        row.Title,
		Subtitle:     row.Subtitle,
		Description:  row.Description,
		Schedule:     row.Schedule,
		Url:          row.Url,
		Tickets:      row.Tickets,
		Ticketsurl:   row.Ticketsurl,
		Free:         row.Free,
		Permanent:    row.Permanent,
		Modality:     row.Modality,
		Relatedurls:  row.Relatedurls,
		Urlnames:     row.Urlnames,
		Images:       row.Images,
		Videos:       row.Videos,
		Email:        row.Email,
		Place:        row.Place,
		Latitude:     row.Latitude,
		Longitude:    row.Longitude,
		PostalCode:   row.PostalCode,
		Municipality: row.Municipality,
		Region:       row.Region,
		Address:      row.Address,
		Phone:        row.Phone,
		Activityurl:  row.Activityurl,
		Startdate:    row.Startdate,
		Enddate:      row.Enddate,
		Rating:       row.Rating,
		Creator:      row.Creator,
		Datecreated:  row.Datecreated,
		Code:         row.Code,
		State:        row.State,
	}, []string{})
}
