package event_service

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"api-aprop/internal/models/event_model"
)

// htmlTagStart matches the start of an HTML tag, comment, doctype or processing instruction: a
// "<" followed directly by an ASCII letter, "/", "!" or "?". That is what an HTML parser reads as
// markup; "<" followed by anything else ("Nens <12 anys", "< 5 €") stays text, so it is allowed.
// TODO(DP-065): markup is rejected, not stripped or escaped on input.
var htmlTagStart = regexp.MustCompile(`<[A-Za-z/!?]`)

// eventTextField is a free-text field of an event and whether it may span several lines.
type eventTextField struct {
	field     string
	value     string
	multiline bool
}

// unofficialEventText lists the free-text fields of an unofficial event.
func unofficialEventText(e event_model.Event) []eventTextField {
	return []eventTextField{
		{"title", e.Title, false},
		{"subtitle", e.Subtitle, false},
		{"description", e.Description, true},
		{"schedule", e.Schedule, false},
		{"tickets", e.Tickets, true},
		{"url-names", e.URLnames, false},
		{"modality", e.Modality, false},
		{"email", e.Email, false},
		{"place", e.Place, false},
		{"postal-code", e.PostalCode, false},
		{"municipality", e.Municipality, false},
		{"region", e.Region, false},
		{"address", e.Address, false},
		{"phone", e.Phone, false},
	}
}

// eventLinkField is a link field of an event and whether it holds several comma-separated links.
type eventLinkField struct {
	field string
	value string
	list  bool
}

// unofficialEventLinks lists the link fields of an unofficial event. related-urls, images and
// videos can hold several links separated by commas, as the Generalitat data does.
func unofficialEventLinks(e event_model.Event) []eventLinkField {
	return []eventLinkField{
		{"url", e.URL, false},
		{"tickets-url", e.TicketsURL, false},
		{"related-urls", e.RelatedURLs, true},
		{"images", e.Images, true},
		{"videos", e.Videos, true},
	}
}

// normalizeEventText trims the text and turns Windows and old Mac line breaks into "\n", so the
// same text is stored whatever the client sends.
func normalizeEventText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.TrimSpace(s)
}

// validateUnofficialEventContent checks that no user text carries content that is dangerous when
// it is shown outside the Flutter app (the moderation webapp, e-mails or exports): invalid UTF-8,
// control and bidirectional-override characters, and HTML markup. Links must be http or https so
// a "javascript:" or "data:" link never reaches an href. Emojis and any other printable Unicode
// are allowed.
func validateUnofficialEventContent(e event_model.Event) error {
	for _, t := range unofficialEventText(e) {
		if err := checkSafeText(t.field, t.value, t.multiline); err != nil {
			return err
		}
	}
	for _, l := range unofficialEventLinks(e) {
		links := []string{l.value}
		if l.list {
			links = strings.Split(l.value, ",")
		}
		for _, link := range links {
			if err := checkSafeLink(l.field, strings.TrimSpace(link)); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkSafeText rejects invalid UTF-8, control characters (a line break and a tab are allowed in
// multiline fields), invisible bidirectional controls that can reorder what a moderator reads, and
// HTML markup.
func checkSafeText(field, value string, multiline bool) error {
	if !utf8.ValidString(value) {
		return fmt.Errorf("%w: %s is not valid UTF-8", ErrUnsafeEventText, field)
	}
	for _, r := range value {
		if multiline && (r == '\n' || r == '\t') {
			continue
		}
		if unicode.IsControl(r) || isBidiControl(r) {
			return fmt.Errorf("%w: %s contains control characters", ErrUnsafeEventText, field)
		}
	}
	if htmlTagStart.MatchString(value) {
		return fmt.Errorf("%w: %s cannot contain HTML markup", ErrUnsafeEventText, field)
	}
	return nil
}

// isBidiControl reports the explicit bidirectional formatting characters (LRE, RLE, PDF, LRO, RLO,
// LRI, RLI, FSI, PDI). Zero-width joiners and variation selectors are not included: emojis need them.
func isBidiControl(r rune) bool {
	return (r >= '\u202A' && r <= '\u202E') || (r >= '\u2066' && r <= '\u2069')
}

// checkSafeLink accepts an empty link. A non-empty one must be an absolute http or https URL
// without spaces, control characters or quotes that could break out of an HTML attribute.
func checkSafeLink(field, raw string) error {
	if raw == "" {
		return nil
	}
	if strings.ContainsAny(raw, " \"'<>`") {
		return fmt.Errorf("%w: %s must be an http or https url", ErrInvalidEventLink, field)
	}
	for _, r := range raw {
		if unicode.IsControl(r) || isBidiControl(r) {
			return fmt.Errorf("%w: %s must be an http or https url", ErrInvalidEventLink, field)
		}
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%w: %s must be an http or https url", ErrInvalidEventLink, field)
	}
	return nil
}
