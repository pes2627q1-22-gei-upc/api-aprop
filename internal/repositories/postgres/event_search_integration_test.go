package postgres

import (
	"context"
	"testing"
	"time"

	"api-aprop/internal/models/event_model"
	"api-aprop/internal/repositories/translation_repository"
)

func TestEventRepository_Search_Integration(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	eventsRepo := NewEventRepository(pool)
	transRepo := NewTranslationRepository(pool)

	futureStart := time.Now().UTC().AddDate(0, 0, 5)
	futureEnd := futureStart.Add(3 * time.Hour)

	createEvent := func(title, desc, place, municipality string, code int64) int {
		t.Helper()
		created, err := eventsRepo.Create(event_model.Event{
			Title:        title,
			Description:  desc,
			Place:        place,
			Municipality: municipality,
			StartDate:    &futureStart,
			EndDate:      &futureEnd,
			Code:         code,
		}, true, nil)
		if err != nil {
			t.Fatalf("create event %q: %v", title, err)
		}
		return created.ID
	}

	expoID := createEvent(
		"Exposició «Violència Zero»",
		"Mostra d'art contemporani amb entrada 50% reduïda",
		"Plaça de la Vila",
		"Vilanova i la Geltrú",
		1001,
	)
	concertID := createEvent(
		"Cicle de concerts «Clau Gaudí»",
		"Actuació d'òpera i música de cambra",
		"Auditori Municipal",
		"Terrassa",
		1002,
	)
	// Event with "500" to verify LIKE wildcard escaping when searching "50%".
	otherID := createEvent(
		"Cursa dels 500 metres",
		"Activitat esportiva oberta",
		"Parc Central",
		"Mataró",
		1003,
	)
	_ = otherID

	// Event matching "concierto" only in translated description, to verify title (10) outranks description (2).
	descConcertID := createEvent(
		"Tarda al museu",
		"Trobada cultural oberta",
		"Museu Local",
		"Sabadell",
		1004,
	)

	// Spanish translations (full for expo and descConcert; title-only for concert).
	if err := transRepo.SaveTranslation(ctx, "es", expoID, translation_repository.Translation{
		Title:       "Exposición «Violencia Cero»",
		Description: "Muestra de arte contemporáneo",
		SourceHash:  "hash-expo-es",
	}); err != nil {
		t.Fatalf("save es translation for expo: %v", err)
	}
	if err := transRepo.SaveTranslation(ctx, "es", concertID, translation_repository.Translation{
		Title:       "Ciclo de conciertos «Clave Gaudí»",
		Description: "", // Simulates a title-only cached row (e.g. from notifications)
		SourceHash:  "hash-concert-es",
	}); err != nil {
		t.Fatalf("save es translation for concert: %v", err)
	}
	if err := transRepo.SaveTranslation(ctx, "es", descConcertID, translation_repository.Translation{
		Title:       "Tarde en el museo",
		Description: "Incluye un concierto acústico",
		SourceHash:  "hash-desc-concert-es",
	}); err != nil {
		t.Fatalf("save es translation for descConcert: %v", err)
	}

	// English translation only for expo.
	if err := transRepo.SaveTranslation(ctx, "en", expoID, translation_repository.Translation{
		Title:       "Zero Violence Exhibition",
		Description: "Contemporary art showcase",
		SourceHash:  "hash-expo-en",
	}); err != nil {
		t.Fatalf("save en translation for expo: %v", err)
	}

	tests := []struct {
		name      string
		query     string
		lang      string
		wantIDs   []int
		wantTotal int64
	}{
		{
			name:      "catalan title without accent matches accented title",
			query:     "exposicio",
			lang:      "ca",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
		{
			name:      "catalan description without accent matches accented description",
			query:     "musica",
			lang:      "ca",
			wantIDs:   []int{concertID},
			wantTotal: 1,
		},
		{
			name:      "place without cedilla matches Plaça",
			query:     "placa",
			lang:      "ca",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
		{
			name:      "municipality without accent matches Geltrú",
			query:     "geltru",
			lang:      "ca",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
		{
			name:      "catalan search ignores Spanish translation",
			query:     "concierto",
			lang:      "ca",
			wantIDs:   []int{},
			wantTotal: 0,
		},
		{
			name:      "spanish search matches translated title and description ordered by relevance",
			query:     "concierto",
			lang:      "es",
			wantIDs:   []int{concertID, descConcertID},
			wantTotal: 2,
		},
		{
			name:      "spanish search matches translated title without accent",
			query:     "exposicion",
			lang:      "es",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
		{
			name:      "spanish search matches translated title with accent",
			query:     "exposición",
			lang:      "es",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
		{
			name:      "spanish search matches translated description without accent",
			query:     "contemporaneo",
			lang:      "es",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
		{
			name:      "spanish search still matches original catalan description when translation description is empty",
			query:     "opera",
			lang:      "es",
			wantIDs:   []int{concertID},
			wantTotal: 1,
		},
		{
			name:      "spanish search does not leak english translation",
			query:     "exhibition",
			lang:      "es",
			wantIDs:   []int{},
			wantTotal: 0,
		},
		{
			name:      "english search matches translated title",
			query:     "exhibition",
			lang:      "en",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
		{
			name:      "english search matches translated description",
			query:     "showcase",
			lang:      "en",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
		{
			name:      "like wildcard percent is escaped literally",
			query:     "50%",
			lang:      "ca",
			wantIDs:   []int{expoID},
			wantTotal: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := eventsRepo.Search(ctx, tt.query, tt.lang, 0, 20)
			if err != nil {
				t.Fatalf("Search(%q, %q): %v", tt.query, tt.lang, err)
			}
			if res.Total != tt.wantTotal {
				t.Errorf("Total = %d, want %d", res.Total, tt.wantTotal)
			}
			if len(res.Events) != len(tt.wantIDs) {
				t.Fatalf("len(Events) = %d, want %d (events: %+v)", len(res.Events), len(tt.wantIDs), res.Events)
			}
			for i, wantID := range tt.wantIDs {
				if res.Events[i].ID != wantID {
					t.Errorf("Events[%d].ID = %d, want %d", i, res.Events[i].ID, wantID)
				}
			}
		})
	}
}
