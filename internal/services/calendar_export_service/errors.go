package calendar_export_service

import "errors"

// ErrGoogleCalendar is returned when Google Calendar rejects or does not complete the export.
// Events already created in the same call stay marked so a retry does not duplicate them.
var ErrGoogleCalendar = errors.New("google calendar export failed")
