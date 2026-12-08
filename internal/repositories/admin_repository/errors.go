package admin_repository

import "errors"

// ErrUserNotFound is returned when the user does not exist.
var ErrUserNotFound = errors.New("user not found")
