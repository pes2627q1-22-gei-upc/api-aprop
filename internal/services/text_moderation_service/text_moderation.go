// Package text_moderation_service checks the texts that users publish (title and description of the unofficial events)
// for illicit content (US #306, Taiga #328). The check is behind the Checker interface so the lexical filter can be
// replaced by another implementation (e.g. a classification service) without touching the callers.
package text_moderation_service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"api-aprop/internal/models/moderation_model"
)

// WarningThreshold is the risk score from which a text gets a warning.
// TODO(DP-058): threshold, categories and weights proposed by the backend, pending the moderators.
const WarningThreshold = 0.5

// Result is the outcome of checking a text. Reason names the categories and the fragments found, for the moderator.
type Result = moderation_model.TextModeration

// Checker checks the title and the description of an event.
type Checker interface {
	Check(ctx context.Context, title, description string) (Result, error)
}

// category groups the terms of one kind of illicit content. Terms are written without accents and in lowercase; a
// trailing * matches any word that starts with the term, and terms with spaces match consecutive words.
type category struct {
	name   string
	weight float32
	terms  []string
}

// categories is the lexicon in Catalan, Spanish and English. Words that are also common harmless words ("coca", the
// Catalan pastry; "porros", leeks; "crack", an expert; "matar"; "nu"; "speed") are left out on purpose to avoid false
// alarms. A warning is only an alert for the moderators: nothing is blocked.
var categories = []category{
	{name: "contingut sexual", weight: 0.9, terms: []string{
		"porno*", "pornogra*", "xxx", "nudes", "sexe explicit", "sexo explicito", "explicit sex", "escort", "escorts", "prostitu*",
		"putero*", "onlyfans", "webcam sexual", "camgirl*", "stripper*", "sexting", "follar", "follant", "follando", "orgia*",
		"desnud*", "despullad*", "sex party", "fiesta sexual", "festa sexual",
	}},
	{name: "drogues", weight: 0.8, terms: []string{
		"cocain*", "heroin*", "mdma", "ketamin*", "lsd", "marihuana", "marijuana", "haixix", "hachis", "hashish",
		"metanfetamin*", "methamphetamin*", "fentanil*", "fentanyl", "venda de droga*", "venta de droga*", "drug deal*",
		"farlopa",
	}},
	{name: "violència o odi", weight: 0.9, terms: []string{
		"matarem", "mataremos", "us matarem", "os mataremos", "assassinar", "asesinar", "terroris*", "atemptat*", "atentado*", "nazi*",
		"heil hitler", "sieg heil", "kill them", "mort als", "muerte a los", "muerte a las", "sudaca*", "maricon*",
		"marica", "negrata*", "panchito*", "moro de merda", "moro de mierda", "white power", "supremacis*",
	}},
	{name: "insults", weight: 0.6, terms: []string{
		"fill de puta", "fills de puta", "hijo de puta", "hijos de puta", "puta", "putes", "putas", "gilipolles",
		"gilipollas", "subnormal*", "malparit*", "cabron*", "cabro", "merda", "mierda", "coño", "cony", "polla",
		"imbecil*", "retrasad*", "motherfucker", "fuck*", "shit", "bitch*",
	}},
	{name: "estafa o spam", weight: 0.55, terms: []string{
		"inversio garantida", "inversion garantizada", "guanya diners",
		"gana dinero", "make money fast", "diners facils", "dinero facil", "casino online", "apostes online",
		"apuestas online", "viagra", "cialis", "prestec rapid", "prestamo rapido", "click here", "clica aqui",
		"haz clic aqui", "piramidal",
	}},
	{name: "armes", weight: 0.8, terms: []string{
		"venda d armes", "venta de armas", "arma de foc", "armes de foc", "arma de fuego", "armas de fuego",
		"kalashnikov", "ak47", "ak 47", "explosius", "explosivos", "fabricar bomb*",
	}},
}

// LexicalChecker finds terms of illicit content in the text. It does not depend on any external service: it never
// fails nor blocks.
type LexicalChecker struct {
	categories []category
}

var _ Checker = (*LexicalChecker)(nil)

// NewLexicalChecker normalizes the terms like the text, so every term matches itself.
func NewLexicalChecker() *LexicalChecker {
	normalized := make([]category, len(categories))
	for i, cat := range categories {
		normalized[i] = category{name: cat.name, weight: cat.weight, terms: make([]string, len(cat.terms))}
		for j, term := range cat.terms {
			prefix, wildcard := strings.CutSuffix(term, "*")
			normalized[i].terms[j] = strings.Join(normalize(prefix), " ")
			if wildcard {
				normalized[i].terms[j] += "*"
			}
		}
	}
	return &LexicalChecker{categories: normalized}
}

// Check normalizes the text (lowercase, without accents, with the usual digit-for-letter tricks undone) and looks for
// whole words and phrases of every category. The score is the weight of the worst category found, plus 0.05 for each
// other term found, up to 1.
func (c *LexicalChecker) Check(_ context.Context, title, description string) (Result, error) {
	words := normalize(title + "\n" + description)
	if len(words) == 0 {
		return Result{}, nil
	}
	text := " " + strings.Join(words, " ") + " "

	var reasons []string
	var score float32
	found := 0
	for _, cat := range c.categories {
		var matches []string
		for _, term := range cat.terms {
			if matchTerm(term, words, text) {
				matches = append(matches, "«"+strings.TrimSuffix(term, "*")+"»")
			}
		}
		if len(matches) == 0 {
			continue
		}
		found += len(matches)
		score = max(score, cat.weight)
		reasons = append(reasons, fmt.Sprintf("%s: %s", cat.name, strings.Join(matches, ", ")))
	}
	if found == 0 {
		return Result{}, nil
	}
	score = min(1, score+0.05*float32(found-1))
	return Result{Warning: score >= WarningThreshold, Reason: strings.Join(reasons, "; "), Score: score}, nil
}

// matchTerm reports whether the term is a word of the text, a phrase of consecutive words, or (with a trailing *) the
// beginning of a word.
func matchTerm(term string, words []string, text string) bool {
	if prefix, ok := strings.CutSuffix(term, "*"); ok {
		if strings.Contains(prefix, " ") {
			// A phrase whose last word starts with the prefix
			return strings.Contains(text, " "+prefix)
		}
		return slices.ContainsFunc(words, func(word string) bool { return strings.HasPrefix(word, prefix) })
	}
	if strings.Contains(term, " ") {
		return strings.Contains(text, " "+term+" ")
	}
	return slices.Contains(words, term)
}

var leetspeak = map[rune]rune{'0': 'o', '1': 'i', '3': 'e', '4': 'a', '5': 's', '7': 't', '@': 'a', '$': 's'}

var accents = map[rune]rune{
	'à': 'a', 'á': 'a', 'â': 'a', 'ä': 'a', 'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e', 'ì': 'i', 'í': 'i', 'î': 'i',
	'ï': 'i', 'ò': 'o', 'ó': 'o', 'ô': 'o', 'ö': 'o', 'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u', 'ç': 'c',
}

// normalize splits the text into lowercase words without accents. Inside a word, digits and symbols used as letters
// are replaced when they sit between letters or at its ends ("p0rn0" → "porno", "m3rd4" → "merda"), but not in numbers
// nor next to other digits ("2026", "ak47"). Numbers are kept as words, so phrases like "ak 47" can match. Letters
// repeated three or more times are reduced to one ("merdaaa" → "merda"), except in a word made of one repeated letter,
// which keeps three ("xxxx" → "xxx"). The Catalan l·l becomes ll. ñ is kept, so "coño" is not "cono".
func normalize(text string) []string {
	text = strings.ReplaceAll(strings.ToLower(text), "l·l", "ll")
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '@' && r != '$'
	})
	words := make([]string, 0, len(fields))
	for _, field := range fields {
		runes := []rune(field)
		for i, r := range runes {
			if mapped, ok := accents[r]; ok {
				runes[i] = mapped
			}
		}
		word := make([]rune, len(runes))
		for i, r := range runes {
			word[i] = r
			letter, ok := leetspeak[r]
			if !ok || len(runes) == 1 {
				continue
			}
			prevIsLetter := i == 0 || unicode.IsLetter(word[i-1])
			nextIsLetter := i == len(runes)-1 || unicode.IsLetter(runes[i+1])
			if prevIsLetter && nextIsLetter {
				word[i] = letter
			}
		}
		words = append(words, string(squeeze(word)))
	}
	return words
}

// squeeze reduces runs of three or more equal runes to one. A word made of a single repeated rune keeps three of them,
// so "xxx" is not reduced to "x".
func squeeze(word []rune) []rune {
	if len(word) >= 3 && !slices.ContainsFunc(word, func(r rune) bool { return r != word[0] }) {
		return []rune{word[0], word[0], word[0]}
	}
	out := make([]rune, 0, len(word))
	for i := 0; i < len(word); {
		j := i
		for j < len(word) && word[j] == word[i] {
			j++
		}
		if j-i >= 3 {
			out = append(out, word[i])
		} else {
			out = append(out, word[i:j]...)
		}
		i = j
	}
	return out
}
