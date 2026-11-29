package response

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"taskflow/internal/apperror"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, APIResponse{
		Success: true,
		Data:    data,
	})
}

func Fail(
	c *gin.Context,
	status int,
	code string,
	message string,
) {
	c.AbortWithStatusJSON(status, APIResponse{
		Success: false,
		Error: &ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func HandleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperror.ErrNotFound):
		Fail(c, http.StatusNotFound,
			"NOT_FOUND", "Resource not found")

	case errors.Is(err, apperror.ErrConflict):
		Fail(c, http.StatusConflict,
			"CONFLICT", "Resource already exists")

	case errors.Is(err, apperror.ErrUnauthorized):
		Fail(c, http.StatusUnauthorized,
			"UNAUTHORIZED", "Authentication required or invalid credentials")

	case errors.Is(err, apperror.ErrForbidden):
		Fail(c, http.StatusForbidden,
			"FORBIDDEN", "Access denied")

	case errors.Is(err, apperror.ErrInvalidInput):
		Fail(c, http.StatusBadRequest,
			"INVALID_INPUT", "Invalid request data")

	case errors.Is(err, context.DeadlineExceeded):
		Fail(c, http.StatusGatewayTimeout,
			"TIMEOUT", "Operation timed out")

	default:
		slog.Error("request failed",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"error_type", fmtErrorType(err),
		)

		Fail(c, http.StatusInternalServerError,
			"INTERNAL_ERROR", "Something went wrong")
	}
}

func fmtErrorType(err error) string {
	return "unexpected_application_error"
}
