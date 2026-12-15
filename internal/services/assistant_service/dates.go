package assistant_service

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type replyLanguage int

const (
	langCA replyLanguage = iota
	langES
	langEN
)

var (
	catalanMonths = [13]string{
		"", "gener", "febrer", "març", "abril", "maig", "juny",
		"juliol", "agost", "setembre", "octubre", "novembre", "desembre",
	}
	spanishMonths = [13]string{
		"", "enero", "febrero", "marzo", "abril", "mayo", "junio",
		"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
	}

	// monthLookup maps normalized month names in Catalan, Spanish and English to time.Month.
	monthLookup = map[string]time.Month{
		// Catalan
		"gener": time.January, "febrer": time.February, "març": time.March, "marc": time.March,
		"abril": time.April, "maig": time.May, "juny": time.June, "juliol": time.July,
		"agost": time.August, "setembre": time.September, "octubre": time.October,
		"novembre": time.November, "desembre": time.December,
		// Spanish
		"enero": time.January, "febrero": time.February, "marzo": time.March,
		"mayo": time.May, "junio": time.June, "julio": time.July,
		"agosto": time.August, "septiembre": time.September, "setiembre": time.September,
		"noviembre": time.November, "diciembre": time.December,
		// English
		"january": time.January, "february": time.February, "march": time.March,
		"april": time.April, "may": time.May, "june": time.June, "july": time.July,
		"august": time.August, "september": time.September, "october": time.October,
		"november": time.November, "december": time.December,
	}

	// Ambiguous English words that are only treated as months without a Romance preposition
	// when capitalized (e.g. "30 May", not "35 may attend").
	ambiguousLowerMonths = map[string]struct{}{
		"may":   {},
		"march": {},
	}

	// Distinct word signals per language for natural-language date rewriting (no cross-language overlap).
	catalanSignals = wordSet(
		"aquest", "aquesta", "aquests", "aquestes", "tens", "activitats", "activitat",
		"recomano", "trobat", "gratuït", "gratuïta", "gratuïts", "opcions", "pots",
		"amb", "què", "setmana", "demà", "avui", "gener", "febrer", "març", "maig",
		"juny", "juliol", "setembre", "novembre", "desembre", "exposicions", "teatre",
		"dansa", "ciutat", "entès", "més", "els", "les", "dels", "també", "hi", "cap",
	)
	spanishSignals = wordSet(
		"este", "esta", "estos", "estas", "tienes", "actividades", "actividad",
		"recomiendo", "encontrado", "gratuito", "gratuita", "gratuitos", "opciones",
		"puedes", "con", "para", "qué", "cómo", "semana", "mañana", "hoy", "enero",
		"febrero", "marzo", "mayo", "junio", "julio", "septiembre", "noviembre",
		"diciembre", "exposiciones", "teatro", "danza", "ciudad", "entendido", "más",
		"las", "los", "también", "hay", "fin",
	)
	englishSignals = wordSet(
		"the", "here", "are", "activities", "activity", "events", "event", "recommend",
		"found", "free", "options", "you", "can", "with", "for", "what", "how", "in",
		"weekend", "tomorrow", "today", "january", "february", "march", "april", "may",
		"june", "july", "august", "september", "october", "november", "december",
		"exhibitions", "theatre", "theater", "dance", "city", "this", "these", "from",
		"understood", "there", "shows",
	)

	// Merged European day-range tokens such as "30-31-12-2026", "30-31/12/2026", "30/31/12/2026" or "30–31.12.2026".
	mergedEuroDatePattern = regexp.MustCompile(`(\d{1,2})[-–/](\d{1,2})([-/.])(\d{1,2})[-/.](\d{4})`)
	// Merged ISO day-range tokens such as "2026-12-30-31" or "2026-12-30/31".
	mergedISODatePattern = regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})[-–/](\d{1,2})`)

	// Numeric dates validated for calendar correctness.
	isoDatePattern  = regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)
	euroDatePattern = regexp.MustCompile(`(\d{1,2})([-/])(\d{1,2})[-/](\d{4})`)

	// Natural-language dates in Catalan, Spanish and English.
	monthAlternation = `gener|febrer|març|marc|abril|maig|juny|juliol|agost|setembre|octubre|novembre|desembre|` +
		`enero|febrero|marzo|mayo|junio|julio|agosto|septiembre|setiembre|noviembre|diciembre|` +
		`january|february|march|april|may|june|july|august|september|october|november|december`
	dayFirstNaturalPattern   = regexp.MustCompile(`(?i)(\d{1,2})(?:st|nd|rd|th)?\s+(?:(de\s+|d['’]))?(` + monthAlternation + `)(?:\s+(?:(?:de|del)\s+)?(\d{4}))?`)
	monthFirstNaturalPattern = regexp.MustCompile(`(?i)(` + monthAlternation + `)\s+(\d{1,2})(?:st|nd|rd|th)?(?:\s*,\s*(\d{4}))?`)

	// Leading prepositions folded when replacing a merged numeric range so we never emit "Del del 30...".
	leadingDatePreps = []string{
		"els dies ", "el dia ", "los días ", "los dias ", "el día ",
		"de l'", "de l’", "del ", "els ", "los ", "el ", "from ", "on ",
	}
)

func wordSet(words ...string) map[string]struct{} {
	s := make(map[string]struct{}, len(words))
	for _, w := range words {
		s[w] = struct{}{}
	}
	return s
}

// formatHumanDate formats a date unambiguously with a spelled-out English month name, e.g. "30 December 2026".
func formatHumanDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return fmt.Sprintf("%d %s %d", t.Day(), t.Month().String(), t.Year())
}

// formatEventDates formats an event's start/end dates and permanence into an unambiguous
// human-readable string for tool results so the model does not need to assemble numeric ranges.
func formatEventDates(start, end time.Time, permanent bool) string {
	switch {
	case start.IsZero() && end.IsZero():
		if permanent {
			return "permanent"
		}
		return ""
	case !start.IsZero() && end.IsZero():
		if permanent {
			return fmt.Sprintf("permanent (from %s)", formatHumanDate(start))
		}
		return formatHumanDate(start)
	case start.IsZero() && !end.IsZero():
		return fmt.Sprintf("until %s", formatHumanDate(end))
	}

	sy, sm, sd := start.Date()
	ey, em, ed := end.Date()
	startDay := time.Date(sy, sm, sd, 0, 0, 0, 0, time.UTC)
	endDay := time.Date(ey, em, ed, 0, 0, 0, 0, time.UTC)

	if !endDay.After(startDay) {
		return formatHumanDate(start)
	}
	if sy == ey && sm == em {
		return fmt.Sprintf("%d to %d %s %d", sd, ed, sm.String(), sy)
	}
	if sy == ey {
		return fmt.Sprintf("%d %s to %d %s %d", sd, sm.String(), ed, em.String(), ey)
	}
	return fmt.Sprintf("%d %s %d to %d %s %d", sd, sm.String(), sy, ed, em.String(), ey)
}

func isValidCalendarDate(year, month, day int) bool {
	if year < 1 || month < 1 || month > 12 || day < 1 {
		return false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Year() == year && int(t.Month()) == month && t.Day() == day
}

func maxDaysInMonth(year int, month time.Month) int {
	if year == 0 {
		// Without a year, allow Feb 29 (leap years) but reject Feb 30+.
		year = 2024
	}
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func detectReplyLanguage(replyText, userText string) replyLanguage {
	if lang, ok := scoreLanguage(replyText); ok {
		return lang
	}
	if lang, ok := scoreLanguage(userText); ok {
		return lang
	}
	return langCA
}

func scoreLanguage(text string) (replyLanguage, bool) {
	var ca, es, en int
	for _, tok := range splitWords(text) {
		if _, ok := catalanSignals[tok]; ok {
			ca++
		}
		if _, ok := spanishSignals[tok]; ok {
			es++
		}
		if _, ok := englishSignals[tok]; ok {
			en++
		}
	}
	if ca == 0 && es == 0 && en == 0 {
		return langCA, false
	}
	if en > ca && en > es {
		return langEN, true
	}
	if es > ca && es >= en {
		return langES, true
	}
	return langCA, true
}

func splitWords(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
}

// sanitizeReplyDates rewrites malformed merged numeric date ranges (such as "30-31-12-2026",
// "30-31/12/2026" or "2026-12-30-31") whose dates are valid calendar days into natural language
// matching the language of the reply. Invalid calendar dates are left untouched so
// validateReplyDates can flag them.
func sanitizeReplyDates(replyText, userText string) string {
	lang := detectReplyLanguage(replyText, userText)
	out := replaceMergedRanges(replyText, mergedEuroDatePattern, lang, parseEuroMerged)
	out = replaceMergedRanges(out, mergedISODatePattern, lang, parseISOMerged)
	return out
}

type parsedDayRange struct {
	year  int
	month int
	day1  int
	day2  int
	ok    bool
}

func parseEuroMerged(text string, loc []int) parsedDayRange {
	d1, err1 := strconv.Atoi(text[loc[2]:loc[3]])
	d2, err2 := strconv.Atoi(text[loc[4]:loc[5]])
	m, err3 := strconv.Atoi(text[loc[8]:loc[9]])
	y, err4 := strconv.Atoi(text[loc[10]:loc[11]])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return parsedDayRange{}
	}
	return parsedDayRange{year: y, month: m, day1: d1, day2: d2, ok: true}
}

func parseISOMerged(text string, loc []int) parsedDayRange {
	y, err1 := strconv.Atoi(text[loc[2]:loc[3]])
	m, err2 := strconv.Atoi(text[loc[4]:loc[5]])
	d1, err3 := strconv.Atoi(text[loc[6]:loc[7]])
	d2, err4 := strconv.Atoi(text[loc[8]:loc[9]])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return parsedDayRange{}
	}
	return parsedDayRange{year: y, month: m, day1: d1, day2: d2, ok: true}
}

func replaceMergedRanges(
	text string,
	pattern *regexp.Regexp,
	lang replyLanguage,
	parse func(string, []int) parsedDayRange,
) string {
	matches := pattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}

	var b strings.Builder
	last := 0
	for _, loc := range matches {
		start, end := loc[0], loc[1]
		if start < last {
			continue
		}
		if !hasDateBoundaries(text, start, end) {
			continue
		}
		r := parse(text, loc)
		if !r.ok || r.year < 2000 || r.year > 2100 || r.day1 > r.day2 ||
			!isValidCalendarDate(r.year, r.month, r.day1) || !isValidCalendarDate(r.year, r.month, r.day2) {
			continue
		}

		replaceStart := start
		prep := ""
		capitalize := false
		if prepStart, matchedPrep := findLeadingPrep(text, last, start); prepStart >= last {
			replaceStart = prepStart
			prep = strings.ToLower(matchedPrep)
			first, _ := utf8.DecodeRuneInString(matchedPrep)
			capitalize = unicode.IsUpper(first)
		}

		formatted := formatNaturalSameMonthRange(r.year, r.month, r.day1, r.day2, lang, prep)
		if capitalize {
			formatted = capitalizeFirst(formatted)
		}

		b.WriteString(text[last:replaceStart])
		b.WriteString(formatted)
		last = end
	}
	if last == 0 {
		return text
	}
	b.WriteString(text[last:])
	return b.String()
}

func hasDateBoundaries(text string, start, end int) bool {
	if start > 0 {
		prev, size := utf8.DecodeLastRuneInString(text[:start])
		if isDateTokenAdjacent(prev) {
			return false
		}
		// Treat ':' and '.' as adjacent when glued to a surrounding token (e.g. "12:30-...", "10.12-...")
		// without rejecting normal punctuation such as sentence-ending periods or label colons.
		if (prev == ':' || prev == '.') && start-size > 0 {
			before, _ := utf8.DecodeLastRuneInString(text[:start-size])
			if unicode.IsDigit(before) || (prev == '.' && unicode.IsLetter(before)) {
				return false
			}
		}
	}
	if end < len(text) {
		next, size := utf8.DecodeRuneInString(text[end:])
		if isDateTokenAdjacent(next) {
			return false
		}
		if (next == ':' || next == '.') && end+size < len(text) {
			after, _ := utf8.DecodeRuneInString(text[end+size:])
			if unicode.IsDigit(after) || (next == '.' && unicode.IsLetter(after)) {
				return false
			}
		}
	}
	return true
}

func isDateTokenAdjacent(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '–' || r == '/'
}

func findLeadingPrep(text string, minStart, tokenStart int) (int, string) {
	prefix := text[minStart:tokenStart]
	lowerPrefix := strings.ToLower(prefix)
	for _, prep := range leadingDatePreps {
		if !strings.HasSuffix(lowerPrefix, prep) {
			continue
		}
		prepStart := tokenStart - len(prep)
		if prepStart < minStart {
			continue
		}
		if prepStart > 0 {
			before, _ := utf8.DecodeLastRuneInString(text[:prepStart])
			if isWordChar(before) {
				continue
			}
		}
		return prepStart, text[prepStart:tokenStart]
	}
	return -1, ""
}

func formatNaturalSameMonthRange(year, month, day1, day2 int, lang replyLanguage, leadingPrep string) string {
	switch lang {
	case langES:
		mName := spanishMonths[month]
		if day1 == day2 {
			if leadingPrep == "del " {
				return fmt.Sprintf("del %d de %s de %d", day1, mName, year)
			}
			return fmt.Sprintf("el %d de %s de %d", day1, mName, year)
		}
		return fmt.Sprintf("del %d al %d de %s de %d", day1, day2, mName, year)
	case langEN:
		mName := time.Month(month).String()
		if day1 == day2 {
			if leadingPrep == "on " {
				return fmt.Sprintf("on %d %s %d", day1, mName, year)
			}
			return fmt.Sprintf("%d %s %d", day1, mName, year)
		}
		if leadingPrep == "from " || leadingPrep == "on " {
			return fmt.Sprintf("from %d to %d %s %d", day1, day2, mName, year)
		}
		return fmt.Sprintf("%d to %d %s %d", day1, day2, mName, year)
	default: // langCA
		mPart := catalanMonthPrep(month)
		if day1 == day2 {
			if leadingPrep == "del " || leadingPrep == "de l'" || leadingPrep == "de l’" {
				return fmt.Sprintf("%s %s de %d", catalanDayPrep("de", day1), mPart, year)
			}
			return fmt.Sprintf("%s %s de %d", catalanSingleDay(day1), mPart, year)
		}
		return fmt.Sprintf("%s %s %s de %d", catalanDayPrep("de", day1), catalanDayPrep("a", day2), mPart, year)
	}
}

func catalanMonthPrep(month int) string {
	name := catalanMonths[month]
	switch time.Month(month) {
	case time.April, time.August, time.October:
		return "d'" + name
	default:
		return "de " + name
	}
}

func catalanDayPrep(prep string, day int) string {
	if day == 1 || day == 11 {
		return fmt.Sprintf("%s l'%d", prep, day)
	}
	if prep == "de" {
		return fmt.Sprintf("del %d", day)
	}
	return fmt.Sprintf("al %d", day)
}

func catalanSingleDay(day int) string {
	if day == 1 || day == 11 {
		return fmt.Sprintf("l'%d", day)
	}
	return fmt.Sprintf("el %d", day)
}

func capitalizeFirst(s string) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// validateReplyDates detects malformed numeric date ranges or impossible calendar dates
// (e.g. "30-31-02-2026", "31/02/2026", "30 de febrer") in an assistant reply.
// Tokens already written by the user in userText are ignored so the assistant can explain
// why a user-supplied date does not exist without triggering a retry.
func validateReplyDates(replyText, userText string) []string {
	lowerUser := strings.ToLower(userText)
	var issues []string
	seen := make(map[string]struct{})
	addIssue := func(tok string) {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			return
		}
		lowerTok := strings.ToLower(tok)
		if lowerUser != "" && strings.Contains(lowerUser, lowerTok) {
			return
		}
		if _, dup := seen[lowerTok]; dup {
			return
		}
		seen[lowerTok] = struct{}{}
		issues = append(issues, tok)
	}

	// 1. Any plausible merged numeric range still present is malformed/invalid.
	for _, spec := range []struct {
		pattern *regexp.Regexp
		parse   func(string, []int) parsedDayRange
	}{
		{mergedEuroDatePattern, parseEuroMerged},
		{mergedISODatePattern, parseISOMerged},
	} {
		for _, loc := range spec.pattern.FindAllStringSubmatchIndex(replyText, -1) {
			if !hasDateBoundaries(replyText, loc[0], loc[1]) {
				continue
			}
			if isPlausibleMergedDate(spec.parse(replyText, loc)) {
				addIssue(replyText[loc[0]:loc[1]])
			}
		}
	}

	// 2. ISO dates YYYY-MM-DD with invalid month or day.
	for _, loc := range isoDatePattern.FindAllStringSubmatchIndex(replyText, -1) {
		if !hasDateBoundaries(replyText, loc[0], loc[1]) {
			continue
		}
		y, _ := strconv.Atoi(replyText[loc[2]:loc[3]])
		m, _ := strconv.Atoi(replyText[loc[4]:loc[5]])
		d, _ := strconv.Atoi(replyText[loc[6]:loc[7]])
		if y >= 2000 && y <= 2100 && !isValidCalendarDate(y, m, d) {
			addIssue(replyText[loc[0]:loc[1]])
		}
	}

	// 3. European numeric dates DD/MM/YYYY or DD-MM-YYYY with invalid month or day.
	for _, loc := range euroDatePattern.FindAllStringSubmatchIndex(replyText, -1) {
		if !hasDateBoundaries(replyText, loc[0], loc[1]) {
			continue
		}
		d, _ := strconv.Atoi(replyText[loc[2]:loc[3]])
		m, _ := strconv.Atoi(replyText[loc[6]:loc[7]])
		y, _ := strconv.Atoi(replyText[loc[8]:loc[9]])
		if y >= 2000 && y <= 2100 && !isValidCalendarDate(y, m, d) {
			addIssue(replyText[loc[0]:loc[1]])
		}
	}

	// 4. Natural-language day-first dates (CA/ES/EN), e.g. "30 de febrer", "31 d'abril", "30 February".
	for _, loc := range dayFirstNaturalPattern.FindAllStringSubmatchIndex(replyText, -1) {
		if !hasWordBoundaries(replyText, loc[0], loc[1]) {
			continue
		}
		hasPrep := loc[4] != -1
		monthRaw := replyText[loc[6]:loc[7]]
		if !hasPrep && isAmbiguousLowerMonth(monthRaw) {
			continue
		}
		month, ok := monthLookup[strings.ToLower(monthRaw)]
		if !ok {
			continue
		}
		day, _ := strconv.Atoi(replyText[loc[2]:loc[3]])
		year := 0
		if loc[8] != -1 {
			year, _ = strconv.Atoi(replyText[loc[8]:loc[9]])
		}
		if day <= 31 && (day < 1 || day > maxDaysInMonth(year, month)) {
			addIssue(replyText[loc[0]:loc[1]])
		}
	}

	// 5. Natural-language month-first dates (EN), e.g. "February 30", "April 31, 2026".
	for _, loc := range monthFirstNaturalPattern.FindAllStringSubmatchIndex(replyText, -1) {
		if !hasWordBoundaries(replyText, loc[0], loc[1]) {
			continue
		}
		monthRaw := replyText[loc[2]:loc[3]]
		if isAmbiguousLowerMonth(monthRaw) {
			continue
		}
		month, ok := monthLookup[strings.ToLower(monthRaw)]
		if !ok {
			continue
		}
		day, _ := strconv.Atoi(replyText[loc[4]:loc[5]])
		year := 0
		if loc[6] != -1 {
			year, _ = strconv.Atoi(replyText[loc[6]:loc[7]])
		}
		if day <= 31 && (day < 1 || day > maxDaysInMonth(year, month)) {
			addIssue(replyText[loc[0]:loc[1]])
		}
	}

	return issues
}

func isPlausibleMergedDate(r parsedDayRange) bool {
	return r.ok &&
		r.year >= 2000 && r.year <= 2100 &&
		r.month >= 1 && r.month <= 12 &&
		r.day1 >= 1 && r.day1 <= 31 &&
		r.day2 >= 1 && r.day2 <= 31
}

func hasWordBoundaries(text string, start, end int) bool {
	if start > 0 {
		prev, _ := utf8.DecodeLastRuneInString(text[:start])
		if isWordChar(prev) {
			return false
		}
	}
	if end < len(text) {
		next, _ := utf8.DecodeRuneInString(text[end:])
		if isWordChar(next) {
			return false
		}
	}
	return true
}

func isAmbiguousLowerMonth(raw string) bool {
	if _, ambiguous := ambiguousLowerMonths[strings.ToLower(raw)]; !ambiguous {
		return false
	}
	first, _ := utf8.DecodeRuneInString(raw)
	return !unicode.IsUpper(first)
}

func dateCorrectionPrompt(issues []string) string {
	return fmt.Sprintf(
		"Your previous draft contained invalid or malformed date(s): %s. "+
			"Rewrite the reply in the user's language using ONLY valid calendar dates taken from the tool results, "+
			"written in natural language with the month name (for example \"del 30 al 31 de desembre de 2026\" / "+
			"\"del 30 al 31 de diciembre de 2026\" / \"30 to 31 December 2026\"). "+
			"Keep the same recommended events and end with the [RECOMMENDED_IDS: ...] line.",
		strings.Join(issues, ", "),
	)
}
