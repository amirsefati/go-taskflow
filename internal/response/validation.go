package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func ValidationError(c *gin.Context, err error) {
	var validationErrors validator.ValidationErrors

	var details []FieldError

	if errors.As(err, &validationErrors) {
		for _, e := range validationErrors {
			details = append(details, FieldError{
				Field:   e.Field(),
				Message: validationMessage(e),
			})
		}
	}

	message := "Request validation failed"

	if len(details) == 0 {
		message = "Invalid JSON or field type"
	}

	fail(c, http.StatusBadRequest, ErrorBody{
		Code:    "VALIDATION_ERROR",
		Message: message,
		Details: details,
	})
}

func validationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"

	case "min":
		return "Minimum allowed value or length is " + e.Param()

	case "max":
		return "Maximum allowed value or length is " + e.Param()

	case "email":
		return "Invalid email address"

	case "gt":
		return "Must be greater than " + e.Param()

	case "oneof":
		return "Allowed values: " + e.Param()

	default:
		return "Invalid field value"
	}
}
