package google_calendar_client

import (
	"context"
	"sync"
)

// Fake records CreateEvent calls. FailAfter, when greater than zero, makes that call
// (1-based) and the ones after it return Err. Otherwise every call returns Err.
type Fake struct {
	mu        sync.Mutex
	Events    []Event
	Tokens    []string
	Err       error
	FailAfter int
}

var _ Client = (*Fake)(nil)

func (f *Fake) CreateEvent(_ context.Context, accessToken string, event Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Events = append(f.Events, event)
	f.Tokens = append(f.Tokens, accessToken)
	if f.FailAfter > 0 {
		if len(f.Events) >= f.FailAfter {
			if f.Err != nil {
				return f.Err
			}
			return ErrRequestFailed
		}
		return nil
	}
	return f.Err
}
