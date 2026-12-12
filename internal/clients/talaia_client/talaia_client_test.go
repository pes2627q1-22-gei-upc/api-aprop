package talaia_client

import (
	"testing"
	"time"
)

func TestMapEvent_PreservesTimestamps(t *testing.T) {
	id, e := mapEvent(map[string]any{
		"id":    "astro-1",
		"nom":   "Eclipsi lunar",
		"inici": "2027-01-15T18:00:00Z",
		"fi":    "2027-01-15T22:15:00.000Z",
		"maxim": "2027-01-15T20:05:00Z",
		"tipus": "eclipsi",
	})

	if id != "astro-1" {
		t.Fatalf("id = %q, want astro-1", id)
	}
	wantStart := time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2027, 1, 15, 22, 15, 0, 0, time.UTC)
	if !e.StartDate.Equal(wantStart) {
		t.Errorf("StartDate = %v, want %v", e.StartDate, wantStart)
	}
	if !e.EndDate.Equal(wantEnd) {
		t.Errorf("EndDate = %v, want %v", e.EndDate, wantEnd)
	}
	if e.Schedule != "Moment màxim: 15 de Gener 2027, 20:05 UTC" {
		t.Errorf("Schedule = %q", e.Schedule)
	}
}

func TestMapEvent_AccentedCategoriesAndMunicipality(t *testing.T) {
	_, e := mapEvent(map[string]any{
		"id":    "astro-2",
		"nom":   "Conjunció de Venus i Júpiter",
		"tipus": "conjuncio",
		"ubicacio": map[string]any{
			"nom":      "Centre d'Observació de l'Univers",
			"municipi": "Ager",
		},
	})

	if len(e.Categories) != 2 {
		t.Fatalf("Categories = %v, want 2 items", e.Categories)
	}
	if e.Categories[0] != "talaia:ambits/astronòmic" {
		t.Errorf("Categories[0] = %q, want %q", e.Categories[0], "talaia:ambits/astronòmic")
	}
	if e.Categories[1] != "talaia:categories/conjunció" {
		t.Errorf("Categories[1] = %q, want %q", e.Categories[1], "talaia:categories/conjunció")
	}
	if e.Place != "Centre d'Observació de l'Univers" {
		t.Errorf("Place = %q, want venue name preserved", e.Place)
	}
	if e.Municipality != "Àger" {
		t.Errorf("Municipality = %q, want %q", e.Municipality, "Àger")
	}
}
