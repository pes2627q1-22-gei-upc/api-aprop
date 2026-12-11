package event_model

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// NormalizeMunicipality turns raw Gencat location tags (such as
// "agenda:ubicacions/lleida/urgell/tarrega") or unaccented Catalan municipality
// names ("Tarrega", "Cadaques") into canonical accented display names
// ("Tàrrega", "Cadaqués"). Non-municipality Gencat placeholders like
// "agenda:ubicacions/fora-de-catalunya/fora-estat-espanyol" return "".
// Plain names outside Catalonia (e.g. "Lleó", "Ceret", "Nova York") are
// returned trimmed as-is.
func NormalizeMunicipality(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "agenda:ubicacions/fora-de-catalunya") {
		return ""
	}
	isTaggedPath := strings.HasPrefix(lower, "agenda:") && strings.Contains(trimmed, "/")
	segment := trimmed
	if isTaggedPath {
		parts := strings.Split(trimmed, "/")
		segment = strings.TrimSpace(parts[len(parts)-1])
		if segment == "" {
			return ""
		}
	}
	slug := toLocationSlug(segment)
	if slug == "" {
		return ""
	}
	if known, ok := catalanLocations[slug]; ok {
		return known
	}
	// Gencat occasionally appends a numeric suffix to bare slugs (e.g. "el_vendrell0").
	if stripped := strings.TrimRight(slug, "0123456789"); stripped != "" && stripped != slug {
		if known, ok := catalanLocations[stripped]; ok {
			return known
		}
		slug = stripped
	}
	if !isTaggedPath && !strings.ContainsAny(trimmed, "-_") {
		return trimmed
	}
	return prettifyLocationSlug(slug)
}

// ResolveGencatMunicipality chooses the best municipality value from a Gencat
// record: it prefers the normalized "municipi" tag when it names a real
// municipality, falls back to "localitat" when "municipi" is empty or a
// "fora-de-catalunya" placeholder (avoiding venue names in place of the town),
// and finally falls back to a bare non-taxonomy "comarca" slug (e.g. "polinya").
func ResolveGencatMunicipality(municipi, localitat, comarca string) string {
	if resolved := NormalizeMunicipality(municipi); resolved != "" {
		return resolved
	}
	if resolved := NormalizeMunicipality(localitat); resolved != "" {
		return resolved
	}
	comarcaTrimmed := strings.TrimSpace(comarca)
	if comarcaTrimmed != "" && !strings.HasPrefix(strings.ToLower(comarcaTrimmed), "agenda:") {
		return NormalizeMunicipality(comarcaTrimmed)
	}
	return ""
}

func toLocationSlug(value string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	folded, _, err := transform.String(t, value)
	if err != nil {
		folded = value
	}
	folded = strings.ToLower(folded)
	var b strings.Builder
	b.Grow(len(folded))
	prevDash := true
	for _, r := range folded {
		switch {
		case r == '·':
			continue
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		case r == '-' || r == '_' || r == ',' || r == '\'' || r == '’' || r == '`' || unicode.IsSpace(r):
			if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

var locationLowercaseWords = map[string]bool{
	"de":   true,
	"del":  true,
	"dels": true,
	"la":   true,
	"les":  true,
	"el":   true,
	"els":  true,
	"i":    true,
	"e":    true,
}

var locationAccentedWordOverrides = map[string]string{
	"adria":      "Adrià",
	"barbara":    "Bàrbara",
	"barbera":    "Barberà",
	"barcelones": "Barcelonès",
	"bera":       "Berà",
	"bergueda":   "Berguedà",
	"besos":      "Besòs",
	"cami":       "Camí",
	"castello":   "Castelló",
	"cervello":   "Cervelló",
	"emporda":    "Empordà",
	"empuries":   "Empúries",
	"eulalia":    "Eulàlia",
	"francoli":   "Francolí",
	"fruitos":    "Fruitós",
	"gaia":       "Gaià",
	"girones":    "Gironès",
	"hipolit":    "Hipòlit",
	"julia":      "Julià",
	"jussa":      "Jussà",
	"llorenc":    "Llorenç",
	"llucanes":   "Lluçanès",
	"marti":      "Martí",
	"moianes":    "Moianès",
	"montgri":    "Montgrí",
	"montsia":    "Montsià",
	"penedes":    "Penedès",
	"quinti":     "Quintí",
	"ribagorca":  "Ribagorça",
	"ripolles":   "Ripollès",
	"sadurni":    "Sadurní",
	"segria":     "Segrià",
	"sobira":     "Sobirà",
	"solsones":   "Solsonès",
	"tarragones": "Tarragonès",
	"valles":     "Vallès",
	"vicenc":     "Vicenç",
	"voltrega":   "Voltregà",
}

func prettifyLocationSlug(slug string) string {
	rawWords := strings.Split(slug, "-")
	words := make([]string, 0, len(rawWords))
	for _, w := range rawWords {
		if w != "" {
			words = append(words, w)
		}
	}
	var b strings.Builder
	for i, w := range words {
		elided := (w == "l" || w == "d") && i+1 < len(words)
		keepLower := i > 0 && (elided || locationLowercaseWords[w])
		if keepLower {
			b.WriteString(w)
		} else if override, ok := locationAccentedWordOverrides[w]; ok {
			b.WriteString(override)
		} else {
			r := []rune(w)
			r[0] = unicode.ToUpper(r[0])
			b.WriteString(string(r))
		}
		if i+1 < len(words) {
			if elided {
				b.WriteString("’")
			} else {
				b.WriteByte(' ')
			}
		}
	}
	return b.String()
}
