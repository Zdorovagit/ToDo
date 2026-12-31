package errCore

import "errors"

var (
	ErrInvalidNewUsername = errors.New("User must have a name")
	ErrInvalidNewPassword = errors.New(`User must have a password longer than 8 characters
		and have numbers in it`)
	ErrInvalidNewEmail = errors.New("User must have an email")
)
