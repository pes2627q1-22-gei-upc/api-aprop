package report_service

import "errors"

var (
	ErrInvalidUserID  = errors.New("invalid user id")
	ErrInvalidEventID = errors.New("invalid event id")
	// ErrInvalidReason is returned when the reason (motiu) is empty or too long.
	ErrInvalidReason = errors.New("invalid reason")
	// ErrInvalidFilter is returned when a filter or the page of GET /admin/reports cannot be used.
	ErrInvalidFilter = errors.New("invalid filter")
	// ErrSelfReport is returned when a user reports themselves (R14).
	ErrSelfReport = errors.New("you cannot report yourself")
	// ErrOwnEvent is returned when a user reports an unofficial event they created (R14).
	ErrOwnEvent = errors.New("you cannot report your own event")
	// ErrNotReportable is returned for official and external events: only unofficial events can be reported.
	ErrNotReportable = errors.New("only unofficial events can be reported")
	// ErrAlreadyReported is returned when the reporter already has a pending report against the same user or event.
	ErrAlreadyReported = errors.New("you already reported it and the report is pending")
	ErrUserNotFound    = errors.New("user not found")
	ErrEventNotFound   = errors.New("event not found")
	ErrReportNotFound  = errors.New("report not found")
)
