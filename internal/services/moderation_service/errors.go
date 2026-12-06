package moderation_service

import "errors"

var (
	ErrInvalidEventID = errors.New("invalid event id")
	ErrInvalidFilter  = errors.New("invalid filter")
	// ErrInvalidReason is returned when the reason of a withdrawal is empty or too long.
	ErrInvalidReason = errors.New("invalid reason")
	ErrEventNotFound = errors.New("event not found")
	// ErrNotUnofficial is returned for official and external events: they are never reviewed nor withdrawn (R7).
	ErrNotUnofficial = errors.New("official and external events cannot be moderated")
	// ErrOwnEvent is returned when a moderator reviews an unofficial event they created (R14).
	ErrOwnEvent = errors.New("moderators cannot review their own events")
	// ErrEventWithdrawn is returned when the event is already withdrawn.
	ErrEventWithdrawn = errors.New("event is already withdrawn")
)
