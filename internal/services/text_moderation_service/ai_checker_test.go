package text_moderation_service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"api-aprop/internal/clients/groq_client"
)

type fakeChat struct {
	answer   string
	err      error
	requests []groq_client.ChatCompletionRequest
}

func (f *fakeChat) ChatCompletion(ctx context.Context, req groq_client.ChatCompletionRequest) (groq_client.ChatCompletionResponse, error) {
	if _, ok := ctx.Deadline(); !ok {
		return groq_client.ChatCompletionResponse{}, errors.New("the call must have a timeout")
	}
	f.requests = append(f.requests, req)
	if f.err != nil {
		return groq_client.ChatCompletionResponse{}, f.err
	}
	return groq_client.ChatCompletionResponse{Choices: []groq_client.Choice{{Message: groq_client.AssistantMessage(f.answer)}}}, nil
}

func TestAICheckerLexiconDecidesFirst(t *testing.T) {
	chat := &fakeChat{answer: `{"categories": [], "fragment": ""}`}
	got, err := NewAIChecker(chat).Check(context.Background(), "Festa", "venda de cocaïna")
	if err != nil || !got.Warning || !strings.Contains(got.Reason, "drogues") || len(chat.requests) != 0 {
		t.Fatalf("Check = %+v, %v with %d calls; want the lexical warning without calling the model", got, err, len(chat.requests))
	}
}

func TestAICheckerAnswers(t *testing.T) {
	cases := []struct {
		name, answer, reason string
		score                float32
	}{
		{"clean", `{"categories": [], "fragment": ""}`, "", 0},
		{"one category", `{"categories": ["drogues"], "fragment": "pastilles per a tothom"}`, "IA: drogues: «pastilles per a tothom»", 0.8},
		{"worst category in a code block", "```json\n{\"categories\": [\"insults\", \"Violència o odi\"], \"fragment\": \"\"}\n```", "IA: insults, violència o odi", 0.9},
		{"unknown category", `{"categories": ["self-harm"], "fragment": "a\u0000b"}`, "IA: altres: «ab»", otherCategoryWeight},
		{"long fragment", `{"categories": ["insults"], "fragment": "` + strings.Repeat("à", 500) + `"}`, "IA: insults: «" + strings.Repeat("à", maxFragmentRunes) + "…»", 0.6},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			chat := &fakeChat{answer: c.answer}
			got, err := NewAIChecker(chat).Check(context.Background(), "Trobada", `al "parc"`)
			if err != nil || got.Warning != (c.score > 0) || got.Reason != c.reason || got.Score != c.score {
				t.Fatalf("Check = %+v, %v; want %q with score %v", got, err, c.reason, c.score)
			}
			if text := chat.requests[0].Messages[1].Content; text != `{"description":"al \"parc\"","title":"Trobada"}` {
				t.Fatalf("sent %s", text)
			}
		})
	}
}

// A failure must not be stored as a clean text: the event stays unchecked and Backfill tries again.
func TestAICheckerFailures(t *testing.T) {
	for _, chat := range []*fakeChat{{err: errors.New("429")}, {answer: "I can't help with that"}, {answer: `{"fragment": ""}`}, {answer: `{"categories": "x"}`}} {
		store := &fakeStore{}
		if err := NewModerator(NewAIChecker(chat), store).Moderate(context.Background(), 1, "Trobada", "al parc"); err == nil || len(store.stored) != 0 {
			t.Errorf("answer %q: err = %v, stored %v; want an error and nothing stored", chat.answer, err, store.stored)
		}
	}
}

func TestAICheckerEmptyText(t *testing.T) {
	chat := &fakeChat{}
	if got, err := NewAIChecker(chat).Check(context.Background(), " ", ""); err != nil || got.Warning || len(chat.requests) != 0 {
		t.Fatalf("Check = %+v, %v with %d calls; want nothing", got, err, len(chat.requests))
	}
}
