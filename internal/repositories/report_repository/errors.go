package report_repository

import "errors"

var (
	ErrReportNotFound = errors.New("report not found")
	ErrUserNotFound   = errors.New("user not found")
	ErrEventNotFound  = errors.New("event not found")
	// ErrAlreadyReported is returned when the reporter already has a pending report against the same user or event.
	ErrAlreadyReported = errors.New("already reported")
)
