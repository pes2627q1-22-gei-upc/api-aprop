package signup_repository

import "errors"

var (
	ErrEventNotFound = errors.New("event not found")
	ErrUserNotFound  = errors.New("user not found")
	ErrPrivatePlans  = errors.New("target user's plans are private to you")
)
