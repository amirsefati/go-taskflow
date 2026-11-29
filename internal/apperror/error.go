package apperror

import "errors"

var (
	ErrNotFound = errors.New("resource not found")

	ErrConflict = errors.New("resource already exists")

	ErrUnauthorized = errors.New("unauthorized")

	ErrForbidden = errors.New("access denied")

	ErrInvalidInput = errors.New("invalid input")
)
