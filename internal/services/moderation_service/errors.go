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
	// ErrInvalidScan is returned when the nsfwjs analysis of an image is not valid.
	ErrInvalidScan = errors.New("invalid image scan")
	// ErrImageChanged is returned when the analysed image is not the current image of the event.
	ErrImageChanged = errors.New("the analysed image is not the current image of the event")

	ErrInvalidUserID = errors.New("invalid user id")
	ErrUserNotFound  = errors.New("user not found")
	// ErrSelfModeration is returned when a moderator deactivates or reactivates their own account (R14).
	ErrSelfModeration = errors.New("moderators cannot deactivate nor reactivate themselves")
	// ErrTargetIsAdmin is returned when a moderator deactivates another moderator: the role has to be removed first.
	ErrTargetIsAdmin = errors.New("moderators cannot deactivate other moderators")
	// ErrUserDeactivated is returned when the user is already deactivated.
	ErrUserDeactivated = errors.New("user is already deactivated")
	// ErrUserNotDeactivated is returned when reactivating a user that is not deactivated.
	ErrUserNotDeactivated = errors.New("user is not deactivated")

	ErrReportNotFound = errors.New("report not found")
	// ErrInvalidDecision is returned when the decision on a report is not accept or reject.
	ErrInvalidDecision = errors.New("invalid decision")
	// ErrReportResolved is returned when the report is not pending anymore (R15).
	ErrReportResolved = errors.New("report is already resolved")
	// ErrOwnReport is returned when a moderator resolves a report against them or against an event they created (R14).
	ErrOwnReport = errors.New("moderators cannot resolve reports against themselves or their events")
)
