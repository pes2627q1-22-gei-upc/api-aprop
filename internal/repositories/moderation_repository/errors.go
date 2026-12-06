package moderation_repository

import "errors"

var (
	ErrEventNotFound = errors.New("event not found")
	// ErrNotUnofficial is returned when the event exists but is official or external.
	ErrNotUnofficial = errors.New("event is not unofficial")
)
