package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/postgres/sqlc"
)

type fakeAttendanceRow struct {
	val pgtype.Bool
	err error
}

func (r fakeAttendanceRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) == 1 {
		if ptr, ok := dest[0].(*pgtype.Bool); ok {
			*ptr = r.val
		}
	}
	return nil
}

type fakeAttendanceDB struct {
	row pgx.Row
}

func (db fakeAttendanceDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (db fakeAttendanceDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

func (db fakeAttendanceDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return db.row
}

func TestSignUpRepository_GetAttendance(t *testing.T) {
	const validUserID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	dbErr := errors.New("connection lost")
	yes := true
	no := false

	tests := []struct {
		name    string
		userID  string
		row     fakeAttendanceRow
		want    *bool
		wantErr error
	}{
		{
			name:   "no rows returns nil attendance without error",
			userID: validUserID,
			row:    fakeAttendanceRow{err: pgx.ErrNoRows},
			want:   nil,
		},
		{
			name:   "null attendance returns nil",
			userID: validUserID,
			row:    fakeAttendanceRow{val: pgtype.Bool{Valid: false}},
			want:   nil,
		},
		{
			name:   "true attendance",
			userID: validUserID,
			row:    fakeAttendanceRow{val: pgtype.Bool{Bool: true, Valid: true}},
			want:   &yes,
		},
		{
			name:   "false attendance",
			userID: validUserID,
			row:    fakeAttendanceRow{val: pgtype.Bool{Bool: false, Valid: true}},
			want:   &no,
		},
		{
			name:    "db error is propagated",
			userID:  validUserID,
			row:     fakeAttendanceRow{err: dbErr},
			wantErr: dbErr,
		},
		{
			name:    "invalid user id returns error",
			userID:  "not-a-uuid",
			wantErr: user_model.ErrInvalidID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &SignUpRepository{queries: sqlc.New(fakeAttendanceDB{row: tt.row})}

			got, err := repo.GetAttendance(context.Background(), tt.userID, 7)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			switch {
			case got == nil && tt.want == nil:
			case got == nil || tt.want == nil:
				t.Fatalf("attendance = %v, want %v", got, tt.want)
			case *got != *tt.want:
				t.Fatalf("attendance = %v, want %v", *got, *tt.want)
			}
		})
	}
}
