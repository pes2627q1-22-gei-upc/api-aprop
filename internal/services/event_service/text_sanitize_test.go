package event_service

import (
	"errors"
	"testing"
	"time"

	"api-aprop/internal/models/event_model"
)

// TestUnofficialEventContent covers #299: markup, control characters and non-http links are
// rejected on POST/PUT /events, while emojis and ordinary punctuation are kept.
func TestUnofficialEventContent(t *testing.T) {
	future := time.Now().UTC().Add(48 * time.Hour)
	base := event_model.Event{
		Title:       "Títol",
		Description: "Descripció",
		Categories:  []string{"Música"},
		StartDate:   &future,
	}
	with := func(change func(*event_model.Event)) event_model.Event {
		e := base
		change(&e)
		normalizeUnofficialEvent(&e)
		return e
	}

	tests := []struct {
		name   string
		event  event_model.Event
		wantIs error
	}{
		{"emojis in title and description", with(func(e *event_model.Event) {
			e.Title = "Concert 🎉🎸 a la plaça"
			e.Description = "Porteu cadira 🪑\n👨‍👩‍👧 Activitat familiar ❤️"
		}), nil},
		{"less-than that is not markup", with(func(e *event_model.Event) {
			e.Title = "Nens <12 anys i preu < 5 €"
			e.Description = "Si x<3 i y>2 & co."
		}), nil},
		{"multiline description with tabs and CRLF", with(func(e *event_model.Event) {
			e.Description = "Primera línia\r\n\tSegona línia"
		}), nil},
		{"https links", with(func(e *event_model.Event) {
			e.URL = "https://exemple.cat/acte?id=1&lang=ca"
			e.TicketsURL = "http://entrades.cat"
			e.RelatedURLs = "https://a.cat, https://b.cat/x"
		}), nil},

		{"script tag in title", with(func(e *event_model.Event) {
			e.Title = "<script>alert(1)</script>"
		}), ErrUnsafeEventText},
		{"img onerror in title with emojis", with(func(e *event_model.Event) {
			e.Title = "🎉 <img src=x onerror=alert(1)> 🎉"
		}), ErrUnsafeEventText},
		{"closing tag in description", with(func(e *event_model.Event) {
			e.Description = "Text</textarea><svg onload=alert(1)>"
		}), ErrUnsafeEventText},
		{"html comment in subtitle", with(func(e *event_model.Event) {
			e.Subtitle = "<!-- x -->"
		}), ErrUnsafeEventText},
		{"markup in municipality", with(func(e *event_model.Event) {
			e.Municipality = "<b>Girona</b>"
		}), ErrUnsafeEventText},
		{"markup in url-names", with(func(e *event_model.Event) {
			e.URLnames = "<a href=x>web</a>"
		}), ErrUnsafeEventText},
		{"newline in title", with(func(e *event_model.Event) {
			e.Title = "Línia 1\nLínia 2"
		}), ErrUnsafeEventText},
		{"NUL in description", with(func(e *event_model.Event) {
			e.Description = "abc\x00def"
		}), ErrUnsafeEventText},
		{"escape sequence in place", with(func(e *event_model.Event) {
			e.Place = "Sala \x1b[31m"
		}), ErrUnsafeEventText},
		{"right-to-left override in title", with(func(e *event_model.Event) {
			e.Title = "Concert \u202Egnp.exe"
		}), ErrUnsafeEventText},
		{"invalid UTF-8 in address", with(func(e *event_model.Event) {
			e.Address = "Carrer \xff"
		}), ErrUnsafeEventText},

		{"javascript url", with(func(e *event_model.Event) {
			e.URL = "javascript:alert(1)"
		}), ErrInvalidEventLink},
		{"data url in tickets-url", with(func(e *event_model.Event) {
			e.TicketsURL = "data:text/html,<script>alert(1)</script>"
		}), ErrInvalidEventLink},
		{"attribute break-out in images", with(func(e *event_model.Event) {
			e.Images = `https://x.cat/a.png" onerror="alert(1)`
		}), ErrInvalidEventLink},
		{"javascript among related-urls", with(func(e *event_model.Event) {
			e.RelatedURLs = "https://a.cat,javascript:alert(1)"
		}), ErrInvalidEventLink},
		{"relative video", with(func(e *event_model.Event) {
			e.Videos = "/videos/1.mp4"
		}), ErrInvalidEventLink},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateUnofficialEvent(tt.event, ptr(time.Now().UTC()))
			if tt.wantIs == nil {
				if err != nil {
					t.Fatalf("validateUnofficialEvent() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tt.wantIs) {
				t.Fatalf("validateUnofficialEvent() = %v, want %v", err, tt.wantIs)
			}
		})
	}
}

func TestNormalizeUnofficialEventText(t *testing.T) {
	e := event_model.Event{
		Title:       "  Concert 🎶  ",
		Description: "\r\nLínia 1\r\nLínia 2\rLínia 3\n ",
		Subtitle:    " Subtítol ",
		TicketsURL:  " https://entrades.cat ",
	}
	normalizeUnofficialEvent(&e)

	if e.Title != "Concert 🎶" {
		t.Errorf("title = %q", e.Title)
	}
	if e.Description != "Línia 1\nLínia 2\nLínia 3" {
		t.Errorf("description = %q", e.Description)
	}
	if e.Subtitle != "Subtítol" || e.TicketsURL != "https://entrades.cat" {
		t.Errorf("subtitle = %q, tickets-url = %q", e.Subtitle, e.TicketsURL)
	}
}
