package event_service

import (
	"errors"

	"api-aprop/internal/models/user_model"
)

var (
	ErrEventNotFound           = errors.New("event not found")
	ErrCategoryNotFound        = errors.New("category not found")
	ErrInvalidFilter           = errors.New("invalid filter or page parameters")
	ErrInvalidEvent            = errors.New("invalid event")
	ErrInvalidEventTitle       = errors.New("event title is required")
	ErrInvalidEventDescription = errors.New("event description is required")
	ErrInvalidEventCategory    = errors.New("event requires at least one category")
	ErrTooManyCategories       = errors.New("too many categories")
	ErrEventFieldTooLong       = errors.New("event field exceeds the maximum length")
	ErrInvalidActivityURL      = errors.New("invalid activity url")
	ErrInvalidEventDates       = errors.New("invalid event dates: start date must be in the future and end date after start date")
	ErrInvalidCoordinates      = errors.New("coordinates are out of valid range")
	ErrInvalidBoundingBox      = errors.New("invalid bounding box")
	ErrInvalidUserID           = user_model.ErrInvalidID
	ErrInvalidContentType      = errors.New("invalid content type, must be image/jpeg, image/png, or image/webp")
	ErrImageUploadFailed       = errors.New("failed to upload event image")
	// ErrImageStorageUnavailable means the image storage is not configured (SUPABASE_URL and SUPABASE_SECRET_KEY).
	ErrImageStorageUnavailable = errors.New("event image storage is not configured")
	// ErrEventNotActive means the unofficial event is not Active (e.g. it was withdrawn), so it cannot be modified.
	ErrEventNotActive = errors.New("event is not active")
	// ErrEventFinished means the event already finished, so it cannot be cancelled.
	ErrEventFinished      = errors.New("event has already finished")
	ErrCategoryNotAllowed = errors.New("you are not allowed to add this category")
	// ErrUnsafeEventText means a text field has HTML markup, control characters or invalid UTF-8 (#299).
	ErrUnsafeEventText = errors.New("event field contains forbidden content")
	// ErrInvalidEventLink means a link field is not an http or https url (#299).
	ErrInvalidEventLink = errors.New("invalid event link")
)
