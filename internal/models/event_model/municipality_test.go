package event_model

import "testing"

func TestNormalizeMunicipality(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty", raw: "", want: ""},
		{name: "whitespace", raw: "   ", want: ""},
		{name: "gencat tarrega", raw: "agenda:ubicacions/lleida/urgell/tarrega", want: "Tàrrega"},
		{name: "gencat cadaques", raw: "agenda:ubicacions/girona/alt-emporda/cadaques", want: "Cadaqués"},
		{name: "gencat comma in slug", raw: "agenda:ubicacions/girona/baix-emporda/cruilles,-monells-i-sant-sadurni-de-l-heura", want: "Cruïlles, Monells i Sant Sadurní de l’Heura"},
		{name: "gencat llica de vall", raw: "agenda:ubicacions/barcelona/valles-oriental/llica-de-vall", want: "Lliçà de Vall"},
		{name: "gencat sant julia de ramis", raw: "agenda:ubicacions/girona/girones/sant-julia-de-ramis", want: "Sant Julià de Ramis"},
		{name: "gencat sant marti vell", raw: "agenda:ubicacions/girona/girones/sant-marti-vell", want: "Sant Martí Vell"},
		{name: "gencat alcano", raw: "agenda:ubicacions/lleida/segria/alcano", want: "Alcanó"},
		{name: "gencat tarres", raw: "agenda:ubicacions/lleida/garrigues/tarres", want: "Tarrés"},
		{name: "gencat benavent de segria", raw: "agenda:ubicacions/lleida/segria/benavent-de-segria", want: "Benavent de Segrià"},
		{name: "gencat outside catalonia placeholder", raw: "agenda:ubicacions/fora-de-catalunya/fora-estat-espanyol", want: ""},
		{name: "gencat inside spain outside catalonia placeholder", raw: "agenda:ubicacions/fora-de-catalunya/dins-estat-espanyol", want: ""},
		{name: "plain unaccented tarrega", raw: "Tarrega", want: "Tàrrega"},
		{name: "plain unaccented cadaques", raw: "Cadaques", want: "Cadaqués"},
		{name: "plain unaccented mataro", raw: "Mataro", want: "Mataró"},
		{name: "bare slug with trailing digit", raw: "el_vendrell0", want: "El Vendrell"},
		{name: "bare slug underscores", raw: "sant_pol_de_mar", want: "Sant Pol de Mar"},
		{name: "bare slug polinya", raw: "polinya", want: "Polinyà"},
		{name: "bare slug perpinya", raw: "perpinya", want: "Perpinyà"},
		{name: "plain locality outside catalonia", raw: "Lleó", want: "Lleó"},
		{name: "plain locality ceret", raw: "Ceret", want: "Ceret"},
		{name: "multi-locality slash string preserved", raw: "Cistierna / Astorga / La Bañeza", want: "Cistierna / Astorga / La Bañeza"},
		{name: "custom free text preserved", raw: "Sagrada Familia, Barcelona", want: "Sagrada Familia, Barcelona"},
		{name: "paris accent", raw: "Paris", want: "París"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeMunicipality(tt.raw); got != tt.want {
				t.Errorf("NormalizeMunicipality(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestResolveGencatMunicipality(t *testing.T) {
	tests := []struct {
		name      string
		municipi  string
		localitat string
		comarca   string
		want      string
	}{
		{
			name:      "municipi slug preferred over hamlet localitat",
			municipi:  "agenda:ubicacions/lleida/urgell/tarrega",
			localitat: "Altet",
			comarca:   "agenda:ubicacions/lleida/urgell",
			want:      "Tàrrega",
		},
		{
			name:      "falls back to localitat when municipi is empty (Casa Botines Gaudi)",
			municipi:  "",
			localitat: "Lleó",
			comarca:   "",
			want:      "Lleó",
		},
		{
			name:      "falls back to localitat when municipi is empty (Museu d'Art Modern)",
			municipi:  "",
			localitat: "Ceret",
			comarca:   "",
			want:      "Ceret",
		},
		{
			name:      "falls back to localitat when municipi is fora-de-catalunya placeholder",
			municipi:  "agenda:ubicacions/fora-de-catalunya/fora-estat-espanyol",
			localitat: "Paris",
			comarca:   "",
			want:      "París",
		},
		{
			name:      "falls back to bare comarca town slug when municipi and localitat are empty",
			municipi:  "",
			localitat: "",
			comarca:   "polinya",
			want:      "Polinyà",
		},
		{
			name:      "does not promote agenda taxonomy comarca when municipi and localitat are empty",
			municipi:  "",
			localitat: "",
			comarca:   "agenda:ubicacions/barcelona",
			want:      "",
		},
		{
			name: "all empty returns empty",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolveGencatMunicipality(tt.municipi, tt.localitat, tt.comarca); got != tt.want {
				t.Errorf("ResolveGencatMunicipality(%q, %q, %q) = %q, want %q", tt.municipi, tt.localitat, tt.comarca, got, tt.want)
			}
		})
	}
}
