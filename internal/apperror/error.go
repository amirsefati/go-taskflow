package apperror

import "errors"

var (
	ErrNotFound = errors.New("resource not found")

	ErrConflict = errors.New("resource already exists")

	ErrUnauthorized = errors.New("unauthorized")

	ErrForbidden = errors.New("access denied")

	ErrInvalidInput = errors.New("invalid input")

	ErrAssigneeNotProjectMember = errors.New("All assignees must be members of the project")
)

type InvalidFieldError struct {
	Field   string
	Message string
}

func (e *InvalidFieldError) Error() string {
	return e.Field + ": " + e.Message
}

func (e *InvalidFieldError) Unwrap() error {
	return ErrInvalidInput
}
