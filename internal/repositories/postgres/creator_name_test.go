package postgres

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/repositories/postgres/sqlc"
)

func assertCreator(t *testing.T, got event_model.Event, wantName *string, wantReliability *float32) {
	t.Helper()
	if (got.CreatorName == nil) != (wantName == nil) || (wantName != nil && *got.CreatorName != *wantName) {
		t.Errorf("event %d CreatorName = %v, want %v", got.ID, optionalValue(got.CreatorName), optionalValue(wantName))
	}
	if (got.CreatorReliability == nil) != (wantReliability == nil) ||
		(wantReliability != nil && *got.CreatorReliability != *wantReliability) {
		t.Errorf("event %d CreatorReliability = %v, want %v", got.ID, got.CreatorReliability, wantReliability)
	}
}

func optionalValue[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func valuePtr[T any](v T) *T { return &v }

func TestToModelExtended_CreatorFields(t *testing.T) {
	creator := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	tests := []struct {
		name            string
		row             sqlc.GetEventRow
		wantName        *string
		wantReliability *float32
	}{
		{
			name: "unofficial event with name and rating",
			row: sqlc.GetEventRow{
				ID: 1, Creator: creator,
				CreatorName: toText("Marta Puig"), CreatorUsername: toText("martapuig"),
				CreatorReliability: pgtype.Float4{Float32: 4.5, Valid: true},
			},
			wantName:        valuePtr("Marta Puig"),
			wantReliability: valuePtr(float32(4.5)),
		},
		{
			name: "unofficial event without name falls back to the username and has no rating",
			row: sqlc.GetEventRow{
				ID: 2, Creator: creator,
				CreatorName: pgtype.Text{String: "  ", Valid: true}, CreatorUsername: toText("martapuig"),
			},
			wantName: valuePtr("martapuig"),
		},
		{
			name: "unofficial event whose creator row is missing keeps the fields null",
			row:  sqlc.GetEventRow{ID: 3, Creator: creator},
		},
		{
			name: "official event never returns creator fields",
			row: sqlc.GetEventRow{
				ID: 4, Code: pgtype.Int8{Int64: 100, Valid: true},
				CreatorName: toText("Marta Puig"), CreatorUsername: toText("martapuig"),
				CreatorReliability: pgtype.Float4{Float32: 4.5, Valid: true},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertCreator(t, toModelExtended(tt.row, nil), tt.wantName, tt.wantReliability)
		})
	}
}

// The listings map their own sqlc rows to GetEventRow: each converter must keep the creator columns (issue #391).
func TestEventRowConverters_KeepCreatorFields(t *testing.T) {
	creator := pgtype.UUID{Bytes: [16]byte{2}, Valid: true}
	name := toText("Marta Puig")
	username := toText("martapuig")
	reliability := pgtype.Float4{Float32: 3.75, Valid: true}
	wantName := valuePtr("Marta Puig")
	wantReliability := valuePtr(float32(3.75))

	t.Run("GET /events/popular", func(t *testing.T) {
		row := getPopularToGetEventRow(sqlc.GetPopularEventsRow{
			ID: 1, Creator: creator, CreatorName: name, CreatorUsername: username, CreatorReliability: reliability,
		})
		assertCreator(t, toModelExtended(row, nil), wantName, wantReliability)
	})
	t.Run("GET /events/search", func(t *testing.T) {
		row := toGetEventRow(sqlc.SearchEventsWithRelevanceRow{
			ID: 2, Creator: creator, CreatorName: name, CreatorUsername: username, CreatorReliability: reliability,
		})
		assertCreator(t, toModelExtended(row, nil), wantName, wantReliability)
	})
	t.Run("GET /events/recommended", func(t *testing.T) {
		got := groupRecommendedEventRows([]sqlc.ListRecommendedEventsRow{{
			ID: 3, Creator: creator, CreatorName: name, CreatorUsername: username, CreatorReliability: reliability,
		}})
		if len(got) != 1 {
			t.Fatalf("got %d events, want 1", len(got))
		}
		assertCreator(t, got[0], wantName, wantReliability)
	})
	t.Run("GET /users/{id}/signups", func(t *testing.T) {
		got := signUpRowsToEvents([]sqlc.ListUserSignedUpEventsRow{
			{ID: 4, Creator: creator, CreatorName: name, CreatorUsername: username, CreatorReliability: reliability, Category: toText("Música")},
			{ID: 4, Creator: creator, CreatorName: name, CreatorUsername: username, CreatorReliability: reliability, Category: toText("Teatre")},
			{ID: 5, Code: pgtype.Int8{Int64: 100, Valid: true}, Category: toText("Música")},
		})
		if len(got) != 2 {
			t.Fatalf("got %d events, want 2", len(got))
		}
		assertCreator(t, got[0], wantName, wantReliability)
		assertCreator(t, got[1], nil, nil)
	})
	t.Run("signed-up event detail", func(t *testing.T) {
		got := signedUpEventToModel(sqlc.ListUserSignedUpEventsRow{
			ID: 6, Creator: creator, CreatorName: name, CreatorUsername: username, CreatorReliability: reliability,
		})
		assertCreator(t, got, wantName, wantReliability)
	})
	t.Run("GET /users/{id}/created-events", func(t *testing.T) {
		got := createdEventToModel(sqlc.ListUserCreatedEventsRow{
			ID: 7, Creator: creator, CreatorName: name, CreatorUsername: username, CreatorReliability: reliability,
			State: sqlc.UnofficialeventstateActive,
		})
		assertCreator(t, got, wantName, wantReliability)
	})
}
