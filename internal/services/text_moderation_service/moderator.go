package text_moderation_service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"api-aprop/internal/models/moderation_model"
)

// BackfillBatchSize is how many unchecked events Backfill reads at once.
const BackfillBatchSize = 100

// maxBackfillFailures stops Backfill when the checker or the store is down, without one bad text blocking the others.
const maxBackfillFailures = 5

// Store saves the result of the check in the event, for the priority list of the admin webapp.
type Store interface {
	SetTextModeration(ctx context.Context, id int, result moderation_model.TextModeration) error
	// ListUncheckedTexts returns up to limit unofficial events whose text was never checked.
	ListUncheckedTexts(ctx context.Context, limit int) ([]moderation_model.EventText, error)
}

// Moderator checks the text of the unofficial events and stores the result.
type Moderator struct {
	checker Checker
	store   Store
}

func NewModerator(checker Checker, store Store) *Moderator {
	return &Moderator{checker: checker, store: store}
}

// Moderate checks the title and the description of the event and stores the result. A warning never blocks the event:
// it only puts it in the priority list of the moderators.
func (m *Moderator) Moderate(ctx context.Context, id int, title, description string) error {
	result, err := m.checker.Check(ctx, title, description)
	if err != nil {
		return fmt.Errorf("check the text of event %d: %w", id, err)
	}
	if err := m.store.SetTextModeration(ctx, id, result); err != nil {
		return fmt.Errorf("store the text moderation of event %d: %w", id, err)
	}
	if result.Warning {
		slog.Info("text moderation warning", "event", id, "score", result.Score, "reason", result.Reason)
	}
	return nil
}

// Backfill checks the unofficial events that were never checked (those created before the automatic check existed or
// while it was off or failed). It returns how many events it checked; the ones that fail stay unchecked for the next run.
func (m *Moderator) Backfill(ctx context.Context) (int, error) {
	checked := 0
	var failures []error
	for {
		texts, err := m.store.ListUncheckedTexts(ctx, BackfillBatchSize)
		if err != nil {
			return checked, fmt.Errorf("list unchecked texts: %w", err)
		}
		for _, text := range texts {
			if err := m.Moderate(ctx, text.ID, text.Title, text.Description); err != nil {
				failures = append(failures, err)
				if len(failures) == maxBackfillFailures {
					return checked, errors.Join(failures...)
				}
				continue
			}
			checked++
		}
		// After a failure the next batch would list the same event again
		if len(texts) < BackfillBatchSize || len(failures) > 0 {
			return checked, errors.Join(failures...)
		}
	}
}
