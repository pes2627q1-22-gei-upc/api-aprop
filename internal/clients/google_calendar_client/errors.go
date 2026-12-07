package google_calendar_client

import "errors"

var (
	// ErrMissingToken is returned when the access token is empty.
	ErrMissingToken = errors.New("missing google access token")
	// ErrUnauthorized means Google rejected the OAuth access token.
	ErrUnauthorized = errors.New("google token rejected")
	// ErrAlreadyExists means the deterministic event ID is already in the calendar.
	ErrAlreadyExists = errors.New("google calendar event already exists")
	// ErrRequestFailed is returned when Google Calendar fails for a reason other than token rejection or a duplicate ID.
	ErrRequestFailed = errors.New("google calendar request failed")
)
