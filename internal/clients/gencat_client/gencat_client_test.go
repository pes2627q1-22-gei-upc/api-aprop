package gencat_client

import (
	"testing"
	"time"
)

func TestMapEvent_PreservesTimestamps(t *testing.T) {
	e := mapEvent(map[string]any{
		"codi":       "12345",
		"denominaci": "Concert de tardor",
		"data_inici": "2027-01-15T18:00:00.000",
		"data_fi":    "2027-01-15T21:30:00Z",
	})

	wantStart := time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2027, 1, 15, 21, 30, 0, 0, time.UTC)
	if !e.StartDate.Equal(wantStart) {
		t.Errorf("StartDate = %v, want %v", e.StartDate, wantStart)
	}
	if !e.EndDate.Equal(wantEnd) {
		t.Errorf("EndDate = %v, want %v", e.EndDate, wantEnd)
	}
}

func TestMapEvent_LegacyDateOnly(t *testing.T) {
	e := mapEvent(map[string]any{
		"denominaci": "Exposició",
		"data_inici": "2027-01-15",
		"data_fi":    "2027-02-15",
	})

	wantStart := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2027, 2, 15, 0, 0, 0, 0, time.UTC)
	if !e.StartDate.Equal(wantStart) {
		t.Errorf("StartDate = %v, want %v", e.StartDate, wantStart)
	}
	if !e.EndDate.Equal(wantEnd) {
		t.Errorf("EndDate = %v, want %v", e.EndDate, wantEnd)
	}
}

func TestMapEvent_NormalizesMunicipalityAndUsesLocalitatFallback(t *testing.T) {
	tests := []struct {
		name             string
		raw              map[string]any
		wantMunicipality string
		wantPlace        string
		wantRegion       string
	}{
		{
			name: "tarrega slug gets Catalan accent",
			raw: map[string]any{
				"denominaci": "Festa Major",
				"municipi":   "agenda:ubicacions/lleida/urgell/tarrega",
				"comarca":    "agenda:ubicacions/lleida/urgell",
				"espai":      "Teatre Ateneu",
			},
			wantMunicipality: "Tàrrega",
			wantPlace:        "Teatre Ateneu",
			wantRegion:       "agenda:ubicacions/lleida/urgell",
		},
		{
			name: "cadaques slug gets Catalan accent",
			raw: map[string]any{
				"denominaci": "Festival",
				"municipi":   "agenda:ubicacions/girona/alt-emporda/cadaques",
				"comarca":    "agenda:ubicacions/girona/alt-emporda",
				"espai":      "Societat L'Amistat",
			},
			wantMunicipality: "Cadaqués",
			wantPlace:        "Societat L'Amistat",
			wantRegion:       "agenda:ubicacions/girona/alt-emporda",
		},
		{
			name: "missing municipi uses localitat instead of leaving place as fallback (Casa Botines Gaudi)",
			raw: map[string]any{
				"denominaci": "Cicle de concerts Clave Gaudí",
				"localitat":  "Lleó",
				"espai":      "Casa Botines Gaudí",
			},
			wantMunicipality: "Lleó",
			wantPlace:        "Casa Botines Gaudí",
		},
		{
			name: "missing municipi uses localitat (Museu d'Art Modern)",
			raw: map[string]any{
				"denominaci": "Exposició Picabia",
				"localitat":  "Ceret",
				"espai":      "Museu d'Art Modern",
			},
			wantMunicipality: "Ceret",
			wantPlace:        "Museu d'Art Modern",
		},
		{
			name: "bare comarca slug resolved when municipi and localitat missing",
			raw: map[string]any{
				"denominaci": "Hora del conte",
				"comarca":    "polinya",
				"espai":      "Biblioteca de Polinyà",
			},
			wantMunicipality: "Polinyà",
			wantPlace:        "Biblioteca de Polinyà",
			wantRegion:       "polinya",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := mapEvent(tt.raw)
			if e.Municipality != tt.wantMunicipality {
				t.Errorf("Municipality = %q, want %q", e.Municipality, tt.wantMunicipality)
			}
			if e.Place != tt.wantPlace {
				t.Errorf("Place = %q, want %q", e.Place, tt.wantPlace)
			}
			if e.Region != tt.wantRegion {
				t.Errorf("Region = %q, want %q", e.Region, tt.wantRegion)
			}
		})
	}
}
