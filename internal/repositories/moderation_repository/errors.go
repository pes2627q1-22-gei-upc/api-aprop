package moderation_repository

import "errors"

var (
	ErrEventNotFound = errors.New("event not found")
	// ErrNotUnofficial is returned when the event exists but is official or external.
	ErrNotUnofficial = errors.New("event is not unofficial")
	// ErrImageChanged is returned when the analysed image is no longer the image of the event.
	ErrImageChanged   = errors.New("the image of the event changed")
	ErrUserNotFound   = errors.New("user not found")
	ErrReportNotFound = errors.New("report not found")
)
