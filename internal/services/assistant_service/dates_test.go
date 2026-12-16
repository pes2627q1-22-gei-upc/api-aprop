package assistant_service

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/clients/groq_client"
	"api-aprop/internal/models/event_model"
)

func dateUTC(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func TestFormatEventDates(t *testing.T) {
	tests := []struct {
		name      string
		start     *time.Time
		end       *time.Time
		permanent bool
		want      string
	}{
		{
			name:  "single day with matching start and end",
			start: ptr(dateUTC(2026, time.December, 30)),
			end:   ptr(dateUTC(2026, time.December, 30)),
			want:  "30 December 2026",
		},
		{
			name:  "single day with different times on same calendar day",
			start: ptr(time.Date(2026, time.December, 30, 10, 0, 0, 0, time.UTC)),
			end:   ptr(time.Date(2026, time.December, 30, 21, 30, 0, 0, time.UTC)),
			want:  "30 December 2026",
		},
		{
			name:  "single day with start only",
			start: ptr(dateUTC(2026, time.December, 30)),
			want:  "30 December 2026",
		},
		{
			name:  "same month range",
			start: ptr(dateUTC(2026, time.December, 30)),
			end:   ptr(dateUTC(2026, time.December, 31)),
			want:  "30 to 31 December 2026",
		},
		{
			name:  "cross month same year range",
			start: ptr(dateUTC(2026, time.October, 30)),
			end:   ptr(dateUTC(2026, time.November, 2)),
			want:  "30 October to 2 November 2026",
		},
		{
			name:  "cross year range",
			start: ptr(dateUTC(2026, time.December, 28)),
			end:   ptr(dateUTC(2027, time.January, 3)),
			want:  "28 December 2026 to 3 January 2027",
		},
		{
			name:  "leap day range",
			start: ptr(dateUTC(2028, time.February, 28)),
			end:   ptr(dateUTC(2028, time.February, 29)),
			want:  "28 to 29 February 2028",
		},
		{
			name:      "permanent with start date",
			start:     ptr(dateUTC(2026, time.January, 15)),
			permanent: true,
			want:      "permanent (from 15 January 2026)",
		},
		{
			name:      "permanent without dates",
			permanent: true,
			want:      "permanent",
		},
		{
			name: "end date only",
			end:  ptr(dateUTC(2026, time.December, 31)),
			want: "until 31 December 2026",
		},
		{
			name: "undated non-permanent",
			want: "",
		},
		{
			name:  "inverted dates fall back to start date",
			start: ptr(dateUTC(2026, time.December, 31)),
			end:   ptr(dateUTC(2026, time.December, 30)),
			want:  "31 December 2026",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatEventDates(tc.start, tc.end, tc.permanent); got != tc.want {
				t.Errorf("formatEventDates() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestToSummary_IncludesHumanReadableDates(t *testing.T) {
	ev := event_model.Event{
		ID:        42,
		Title:     "Concert de Cap d'Any",
		StartDate: ptr(dateUTC(2026, time.December, 30)),
		EndDate:   ptr(dateUTC(2026, time.December, 31)),
		Free:      pgtype.Bool{Bool: true, Valid: true},
	}
	summary := toSummary(ev)
	if summary.StartDate != "2026-12-30" || summary.EndDate != "2026-12-31" {
		t.Fatalf("iso dates = %q / %q", summary.StartDate, summary.EndDate)
	}
	if summary.Dates != "30 to 31 December 2026" {
		t.Fatalf("dates = %q, want %q", summary.Dates, "30 to 31 December 2026")
	}
	if summary.Permanent {
		t.Fatalf("permanent = true, want false")
	}

	raw, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("marshal summary: %v", err)
	}
	jsonText := string(raw)
	if !strings.Contains(jsonText, `"dates":"30 to 31 December 2026"`) {
		t.Errorf("json missing human-readable dates: %s", jsonText)
	}
	if strings.Contains(jsonText, `"permanent"`) {
		t.Errorf("non-permanent event should omit permanent flag: %s", jsonText)
	}
}

func TestSystemInstruction_IncludesDateFormattingRules(t *testing.T) {
	prompt := systemInstruction(fixedNow)
	requiredSnippets := []string{
		"dilluns 2026-10-19 (19 October 2026",
		"Date and date-range formatting",
		"30-31-12-2026",
		"del 30 al 31 de desembre de 2026",
		"del 30 al 31 de diciembre de 2026",
		"30 to 31 December 2026",
		"del 28 de desembre de 2026 al 3 de gener de 2027",
		"never invent a date",
	}
	for _, s := range requiredSnippets {
		if !strings.Contains(prompt, s) {
			t.Errorf("systemInstruction missing %q", s)
		}
	}
}

func TestSanitizeReplyDates(t *testing.T) {
	tests := []struct {
		name     string
		userText string
		reply    string
		want     string
	}{
		{
			name:     "catalan exact reported bug with del",
			userText: "concerts a Barcelona a finals d'any",
			reply:    "He entès: concerts a Barcelona del 30-31-12-2026.\n- **Concert de Cap d'Any**: del 30-31-12-2026.",
			want:     "He entès: concerts a Barcelona del 30 al 31 de desembre de 2026.\n- **Concert de Cap d'Any**: del 30 al 31 de desembre de 2026.",
		},
		{
			name:     "catalan capitalized leading Del",
			userText: "activitats a Girona",
			reply:    "Del 30-31-12-2026 tens aquestes opcions a Girona.",
			want:     "Del 30 al 31 de desembre de 2026 tens aquestes opcions a Girona.",
		},
		{
			name:     "catalan bare token in parentheses",
			userText: "concerts a Girona",
			reply:    "- **Concert de Cap d'Any** (30-31-12-2026) a Girona.",
			want:     "- **Concert de Cap d'Any** (del 30 al 31 de desembre de 2026) a Girona.",
		},
		{
			name:     "catalan slash and en-dash variants",
			userText: "exposicions a Girona",
			reply:    "Activitats del 30-31/12/2026 i també (30–31.12.2026) o 30/31/12/2026.",
			want:     "Activitats del 30 al 31 de desembre de 2026 i també (del 30 al 31 de desembre de 2026) o del 30 al 31 de desembre de 2026.",
		},
		{
			name:     "catalan elisions for day 1 and 11 and vowel months",
			userText: "exposicions a Girona",
			reply:    "Del 1-11-10-2026 a Girona. De l'1-3-04-2026 a Reus. El 1-1-08-2026 a Vic.",
			want:     "De l'1 a l'11 d'octubre de 2026 a Girona. De l'1 al 3 d'abril de 2026 a Reus. L'1 d'agost de 2026 a Vic.",
		},
		{
			name:     "catalan merged ISO day range",
			userText: "activitats a Reus",
			reply:    "Aquí tens activitats del 2026-12-30-31 i també 2026-12-30/31 a Reus.",
			want:     "Aquí tens activitats del 30 al 31 de desembre de 2026 i també del 30 al 31 de desembre de 2026 a Reus.",
		},
		{
			name:     "spanish reply with merged date range",
			userText: "conciertos en Barcelona",
			reply:    "Tienes estas actividades en Barcelona del 30-31-12-2026.",
			want:     "Tienes estas actividades en Barcelona del 30 al 31 de diciembre de 2026.",
		},
		{
			name:     "english reply with from and on prepositions",
			userText: "concerts in Girona",
			reply:    "Here are events from 30-31-12-2026 and shows on 10-12/05/2026 in Girona.",
			want:     "Here are events from 30 to 31 December 2026 and shows from 10 to 12 May 2026 in Girona.",
		},
		{
			name:     "english reply preserves preposition on euro and ISO merged ranges",
			userText: "concerts in Girona",
			reply:    "Concert on 30-31/12/2026 in Girona and recital on 2026-12-30/31.",
			want:     "Concert from 30 to 31 December 2026 in Girona and recital from 30 to 31 December 2026.",
		},
		{
			name:     "english spaced ISO slash form stays unrewritten consistently with tight merged patterns",
			userText: "concerts in Girona",
			reply:    "Concert on 2026-12-30 / 31 in Girona.",
			want:     "Concert on 2026-12-30 / 31 in Girona.",
		},
		{
			name:     "leaves valid prose untouched",
			userText: "concerts a Girona",
			reply:    "He entès: concerts a Girona del 30 al 31 de desembre de 2026.",
			want:     "He entès: concerts a Girona del 30 al 31 de desembre de 2026.",
		},
		{
			name:     "leaves impossible calendar range untouched for validator",
			userText: "concerts a Girona",
			reply:    "Activitats del 30-31-02-2026 a Girona.",
			want:     "Activitats del 30-31-02-2026 a Girona.",
		},
		{
			name:     "does not corrupt ISO date followed by spaced time",
			userText: "concerts a Girona",
			reply:    "Concert el 2026-12-01 - 20:00 a Girona.",
			want:     "Concert el 2026-12-01 - 20:00 a Girona.",
		},
		{
			name:     "does not corrupt ISO date glued to time with colon or dot",
			userText: "concerts a Girona",
			reply:    "Concert el 2026-12-01-20:00 i el 2026-12-01-20.00 a Girona.",
			want:     "Concert el 2026-12-01-20:00 i el 2026-12-01-20.00 a Girona.",
		},
		{
			name:     "does not rewrite spaced price or count before dotted date",
			userText: "concerts a Girona",
			reply:    "Entrades 10 - 12.12.2026 a Girona.",
			want:     "Entrades 10 - 12.12.2026 a Girona.",
		},
		{
			name:     "does not rewrite merged tokens glued to time or decimal prefix",
			userText: "concerts a Girona",
			reply:    "Hora 12:30-31-12-2026 i codi 10.12-13-12-2026.",
			want:     "Hora 12:30-31-12-2026 i codi 10.12-13-12-2026.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := sanitizeReplyDates(tc.reply, tc.userText); got != tc.want {
				t.Errorf("sanitizeReplyDates() =\n  %q\nwant:\n  %q", got, tc.want)
			}
		})
	}
}

func TestValidateReplyDates(t *testing.T) {
	tests := []struct {
		name       string
		userText   string
		reply      string
		wantIssues []string
	}{
		{
			name:       "valid catalan spanish english dates and leap year",
			userText:   "concerts",
			reply:      "Del 30 al 31 de desembre de 2026, el 29 de febrer de 2028, del 28 de diciembre de 2026 al 3 de enero de 2027, 28 December 2026 to 3 January 2027.",
			wantIssues: nil,
		},
		{
			name:       "no false positive on month-year or english modal verb may",
			userText:   "events in February 2026",
			reply:      "In February 2026, visitors aged 18 to 35 may attend free exhibitions on 15 May 2026.",
			wantIssues: nil,
		},
		{
			name:       "flags raw merged euro range",
			userText:   "concerts",
			reply:      "Concert del 30-31-12-2026.",
			wantIssues: []string{"30-31-12-2026"},
		},
		{
			name:       "flags impossible merged range in february",
			userText:   "concerts",
			reply:      "Activitats del 30-31-02-2026.",
			wantIssues: []string{"30-31-02-2026"},
		},
		{
			name:       "flags reversed merged range",
			userText:   "concerts",
			reply:      "Activitats del 31-30-12-2026.",
			wantIssues: []string{"31-30-12-2026"},
		},
		{
			name:       "flags impossible numeric dates including US month-day swap",
			userText:   "concerts",
			reply:      "Dates: 31/02/2026, 2026-02-29, 12/30/2026.",
			wantIssues: []string{"2026-02-29", "31/02/2026", "12/30/2026"},
		},
		{
			name:       "flags impossible natural dates across languages",
			userText:   "concerts",
			reply:      "El 30 de febrer, el 31 d'abril de 2026, el 31 de junio y el 29 de febrer de 2026, April 31, 2026.",
			wantIssues: []string{"30 de febrer", "31 d'abril de 2026", "31 de junio", "29 de febrer de 2026", "April 31, 2026"},
		},
		{
			name:       "ignores impossible date quoted directly from user prompt",
			userText:   "concerts el 30 de febrer a Girona",
			reply:      "El 30 de febrer no existeix al calendari. Vols buscar un altre dia de febrer?",
			wantIssues: nil,
		},
		{
			name:       "no false positive on phone numbers and implausible merged numeric codes",
			userText:   "concerts a Barcelona",
			reply:      "Telèfon: 93-12-34-5678, extensió 93-05-06-2026 o +34 93 123 45 67, codi 10-20-34-2026.",
			wantIssues: nil,
		},
		{
			name:       "no false positive on non-date quantities next to month names",
			userText:   "concerts in June",
			reply:      "In June 40 musicians will perform at the festival, with 50 April passes reserved.",
			wantIssues: nil,
		},
		{
			name:       "no false positive on times and ISO dates paired with times",
			userText:   "concerts a Girona",
			reply:      "Concert el 2026-12-01 - 20:00 a Girona, horari 19:30-21:00, sessió 2026-12-01-20:00 i 2026-12-01-20.00.",
			wantIssues: nil,
		},
		{
			name:       "no false positive on prices and ticket counts",
			userText:   "concerts a Girona",
			reply:      "Entrades 10 - 12.12.2026, preu 12.50€ o 10-15€ (abonament 25,50€).",
			wantIssues: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := validateReplyDates(tc.reply, tc.userText)
			if !slices.Equal(got, tc.wantIssues) {
				t.Errorf("validateReplyDates() = %v, want %v", got, tc.wantIssues)
			}
		})
	}
}

func TestSendMessage_DateRangeEvalCases(t *testing.T) {
	t.Run("tool payload exposes human-readable dates for ranges, permanent and undated events", func(t *testing.T) {
		cat := newTitledCatalogue(
			event_model.Event{
				ID:        101,
				Title:     "Festival de Cap d'Any",
				StartDate: ptr(dateUTC(2026, time.December, 30)),
				EndDate:   ptr(dateUTC(2026, time.December, 31)),
			},
			event_model.Event{
				ID:        102,
				Title:     "Cicle d'Hivern",
				StartDate: ptr(dateUTC(2026, time.December, 28)),
				EndDate:   ptr(dateUTC(2027, time.January, 3)),
			},
			event_model.Event{
				ID:        103,
				Title:     "Exposició Permanent",
				Permanent: pgtype.Bool{Bool: true, Valid: true},
			},
			event_model.Event{
				ID:    104,
				Title: "Taller obert",
			},
		)
		ai := &fakeGroq{responses: searchTurn(
			`{"category":"concert","municipality":"Barcelona","from":"2026-12-30","to":"2026-12-31"}`,
			"He entès: concerts a Barcelona del 30 al 31 de desembre de 2026.\n- **Festival de Cap d'Any** (del 30 al 31 de desembre de 2026)\n- **Cicle d'Hivern** (del 28 de desembre de 2026 al 3 de gener de 2027)\n[RECOMMENDED_IDS: 101, 102]",
		)}

		exchange := sendAssistantMessage(t, &fakeChatbotRepository{}, cat, ai, "concerts a Barcelona el 30 i 31 de desembre")

		toolMsg := ai.requests[1].Messages[len(ai.requests[1].Messages)-1]
		var payload struct {
			Events []EventSummary `json:"events"`
		}
		if err := json.Unmarshal([]byte(toolMsg.Content), &payload); err != nil {
			t.Fatalf("unmarshal tool payload: %v", err)
		}
		if len(payload.Events) != 4 {
			t.Fatalf("events = %d, want 4", len(payload.Events))
		}
		wantDates := []string{
			"30 to 31 December 2026",
			"28 December 2026 to 3 January 2027",
			"permanent",
			"",
		}
		for i, want := range wantDates {
			if payload.Events[i].Dates != want {
				t.Errorf("event[%d].Dates = %q, want %q", i, payload.Events[i].Dates, want)
			}
		}
		if !payload.Events[2].Permanent {
			t.Errorf("event[2].Permanent = false, want true")
		}
		if got := eventIDs(exchange.AssistantMessage.RecommendedEvents); !slices.Equal(got, []int{101, 102}) {
			t.Errorf("recommended IDs = %v, want [101 102]", got)
		}
	})

	t.Run("malformed merged numeric date range in model reply is sanitized without extra LLM call", func(t *testing.T) {
		cat := newTitledCatalogue(event_model.Event{
			ID:        201,
			Title:     "Concert de Cap d'Any",
			StartDate: ptr(dateUTC(2026, time.December, 30)),
			EndDate:   ptr(dateUTC(2026, time.December, 31)),
		})
		ai := &fakeGroq{responses: searchTurn(
			`{"category":"concert","municipality":"Girona","from":"2026-12-30","to":"2026-12-31"}`,
			"He entès: concerts a Girona del 30-31-12-2026.\n- **Concert de Cap d'Any** (30-31-12-2026)\n[RECOMMENDED_IDS: 201]",
		)}

		exchange := sendAssistantMessage(t, &fakeChatbotRepository{}, cat, ai, "concerts a Girona a finals de desembre")
		reply := exchange.AssistantMessage

		if strings.Contains(reply.Text, "30-31-12-2026") {
			t.Fatalf("malformed date must be sanitized: %q", reply.Text)
		}
		if !strings.Contains(reply.Text, "del 30 al 31 de desembre de 2026") {
			t.Errorf("reply should contain natural-language range: %q", reply.Text)
		}
		if len(ai.requests) != 2 {
			t.Errorf("sanitizable range should not trigger an extra LLM call, got %d requests", len(ai.requests))
		}
		if got := eventIDs(reply.RecommendedEvents); !slices.Equal(got, []int{201}) {
			t.Errorf("recommended IDs = %v, want [201]", got)
		}
	})

	t.Run("impossible calendar date triggers one corrective retry and does not persist correction prompt", func(t *testing.T) {
		cat := newTitledCatalogue(event_model.Event{
			ID:        301,
			Title:     "Jazz d'Hivern",
			StartDate: ptr(dateUTC(2026, time.February, 28)),
			EndDate:   ptr(dateUTC(2026, time.February, 28)),
		})
		repo := &fakeChatbotRepository{}
		ai := &fakeGroq{responses: []groq_client.ChatCompletionResponse{
			functionCall("c1", ToolSearchEvents, `{"category":"concert","municipality":"Girona","from":"2026-02-28","to":"2026-02-28"}`),
			textReply("Et recomano **Jazz d'Hivern** el 31 de febrer de 2026.\n[RECOMMENDED_IDS: 301]"),
			textReply("Et recomano **Jazz d'Hivern** el 28 de febrer de 2026.\n[RECOMMENDED_IDS: 301]"),
		}}

		exchange := sendAssistantMessage(t, repo, cat, ai, "concerts a Girona a finals de febrer")
		reply := exchange.AssistantMessage

		if len(ai.requests) != 3 {
			t.Fatalf("expected corrective retry (3 requests), got %d", len(ai.requests))
		}
		lastPrompt := ai.requests[2].Messages[len(ai.requests[2].Messages)-1].Content
		if !strings.Contains(lastPrompt, "31 de febrer de 2026") {
			t.Errorf("correction prompt should name the invalid date: %q", lastPrompt)
		}
		if !strings.Contains(reply.Text, "28 de febrer de 2026") || strings.Contains(reply.Text, "31 de febrer") {
			t.Errorf("final reply = %q", reply.Text)
		}
		if got := eventIDs(reply.RecommendedEvents); !slices.Equal(got, []int{301}) {
			t.Errorf("recommended IDs = %v, want [301]", got)
		}
		if len(repo.saved) != 2 {
			t.Fatalf("saved messages = %d, want 2 (correction prompt must not be persisted)", len(repo.saved))
		}
		for _, m := range repo.saved {
			if strings.Contains(m.Text, "Your previous draft") {
				t.Errorf("correction prompt was persisted to history: %q", m.Text)
			}
		}
	})

	t.Run("corrective retry failure returns kept sanitized draft instead of error", func(t *testing.T) {
		cat := newTitledCatalogue(event_model.Event{
			ID:        302,
			Title:     "Jazz d'Hivern",
			StartDate: ptr(dateUTC(2026, time.February, 28)),
			EndDate:   ptr(dateUTC(2026, time.February, 28)),
		})
		repo := &fakeChatbotRepository{}
		// Only 2 scripted responses: the 3rd ChatCompletion call (the corrective retry) fails with an error.
		ai := &fakeGroq{responses: []groq_client.ChatCompletionResponse{
			functionCall("c1", ToolSearchEvents, `{"category":"concert","municipality":"Girona","from":"2026-02-28","to":"2026-02-28"}`),
			textReply("Activitats del 30-31-12-2026 i **Jazz d'Hivern** el 31 de febrer de 2026.\n[RECOMMENDED_IDS: 302]"),
		}}

		exchange := sendAssistantMessage(t, repo, cat, ai, "concerts a Girona a finals de febrer")
		reply := exchange.AssistantMessage

		if len(ai.requests) != 3 {
			t.Fatalf("expected 3 requests including failed retry, got %d", len(ai.requests))
		}
		if !strings.Contains(reply.Text, "del 30 al 31 de desembre de 2026") {
			t.Errorf("kept draft should remain sanitized: %q", reply.Text)
		}
		if !strings.Contains(reply.Text, "Jazz d'Hivern") {
			t.Errorf("kept draft missing content: %q", reply.Text)
		}
		if got := eventIDs(reply.RecommendedEvents); !slices.Equal(got, []int{302}) {
			t.Errorf("recommended IDs = %v, want [302]", got)
		}
		if len(repo.saved) != 2 {
			t.Fatalf("saved messages = %d, want 2", len(repo.saved))
		}
		for _, m := range repo.saved {
			if strings.Contains(m.Text, "Your previous draft") {
				t.Errorf("correction prompt was persisted to history: %q", m.Text)
			}
		}
	})

	t.Run("corrective retry exhausting maxToolRounds returns kept draft instead of error", func(t *testing.T) {
		cat := newTitledCatalogue(event_model.Event{
			ID:        303,
			Title:     "Jazz d'Hivern",
			StartDate: ptr(dateUTC(2026, time.February, 28)),
			EndDate:   ptr(dateUTC(2026, time.February, 28)),
		})
		repo := &fakeChatbotRepository{}
		ai := &fakeGroq{responses: []groq_client.ChatCompletionResponse{
			functionCall("c1", ToolSearchEvents, `{"category":"concert","municipality":"Girona","from":"2026-02-28","to":"2026-02-28"}`),
			textReply("Et recomano **Jazz d'Hivern** el 31 de febrer de 2026.\n[RECOMMENDED_IDS: 303]"),
			functionCall("c2", ToolSearchEvents, `{"category":"concert","municipality":"Girona","from":"2026-02-28","to":"2026-02-28"}`),
			functionCall("c3", ToolSearchEvents, `{"category":"concert","municipality":"Girona","from":"2026-02-28","to":"2026-02-28"}`),
		}}

		exchange := sendAssistantMessage(t, repo, cat, ai, "concerts a Girona a finals de febrer")
		reply := exchange.AssistantMessage

		if len(ai.requests) != maxToolRounds {
			t.Fatalf("expected %d requests, got %d", maxToolRounds, len(ai.requests))
		}
		if !strings.Contains(reply.Text, "Jazz d'Hivern") {
			t.Errorf("expected kept draft reply, got %q", reply.Text)
		}
		if got := eventIDs(reply.RecommendedEvents); !slices.Equal(got, []int{303}) {
			t.Errorf("recommended IDs = %v, want [303]", got)
		}
		if len(repo.saved) != 2 {
			t.Fatalf("saved messages = %d, want 2", len(repo.saved))
		}
		for _, m := range repo.saved {
			if strings.Contains(m.Text, "Your previous draft") {
				t.Errorf("correction prompt was persisted to history: %q", m.Text)
			}
		}
	})

	t.Run("corrective retry staying invalid stops after one retry and does not persist prompt", func(t *testing.T) {
		cat := newTitledCatalogue(event_model.Event{
			ID:        304,
			Title:     "Jazz d'Hivern",
			StartDate: ptr(dateUTC(2026, time.February, 28)),
			EndDate:   ptr(dateUTC(2026, time.February, 28)),
		})
		repo := &fakeChatbotRepository{}
		ai := &fakeGroq{responses: []groq_client.ChatCompletionResponse{
			functionCall("c1", ToolSearchEvents, `{"category":"concert","municipality":"Girona","from":"2026-02-28","to":"2026-02-28"}`),
			textReply("Et recomano **Jazz d'Hivern** el 31 de febrer de 2026.\n[RECOMMENDED_IDS: 304]"),
			textReply("Et recomano **Jazz d'Hivern** el 30 de febrer de 2026.\n[RECOMMENDED_IDS: 304]"),
		}}

		exchange := sendAssistantMessage(t, repo, cat, ai, "concerts a Girona a finals de febrer")
		reply := exchange.AssistantMessage

		if len(ai.requests) != 3 {
			t.Fatalf("expected at most one corrective retry (3 requests), got %d", len(ai.requests))
		}
		if !strings.Contains(reply.Text, "30 de febrer de 2026") {
			t.Errorf("expected retry reply to be returned after single retry, got %q", reply.Text)
		}
		if got := eventIDs(reply.RecommendedEvents); !slices.Equal(got, []int{304}) {
			t.Errorf("recommended IDs = %v, want [304]", got)
		}
		if len(repo.saved) != 2 {
			t.Fatalf("saved messages = %d, want 2", len(repo.saved))
		}
		for _, m := range repo.saved {
			if strings.Contains(m.Text, "Your previous draft") {
				t.Errorf("correction prompt was persisted to history: %q", m.Text)
			}
		}
	})

	t.Run("impossible date asked by user does not trigger retry when explained", func(t *testing.T) {
		ai := &fakeGroq{responses: []groq_client.ChatCompletionResponse{
			textReply("El 30 de febrer no existeix al calendari. Vols buscar concerts per a un altre dia?\n[RECOMMENDED_IDS: none]"),
		}}

		exchange := sendAssistantMessage(t, &fakeChatbotRepository{}, newTitledCatalogue(), ai, "concerts el 30 de febrer a Girona")
		if len(ai.requests) != 1 {
			t.Errorf("should not retry when explaining user's impossible date, got %d requests", len(ai.requests))
		}
		if !strings.Contains(exchange.AssistantMessage.Text, "30 de febrer") {
			t.Errorf("unexpected reply: %q", exchange.AssistantMessage.Text)
		}
	})
}
