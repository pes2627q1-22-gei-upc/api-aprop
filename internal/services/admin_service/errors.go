package admin_service

import "errors"

var (
	ErrInvalidUserID = errors.New("invalid user id")
	// ErrUserNotFound is returned when the requester is not a user of the database.
	ErrUserNotFound = errors.New("user not found")
	// ErrNotAdmin is returned when the requester does not have the moderator role (Users.IsAdmin).
	ErrNotAdmin = errors.New("admin role required")
	// ErrAccountNotActive is returned when the moderator account is not Active (e.g. Deactivated).
	ErrAccountNotActive = errors.New("account is not active")
)
