package handler

import (
	"net/http"
	"strconv"

	"taskflow/internal/response"

	"github.com/gin-gonic/gin"
)

func parseID(
	c *gin.Context,
	key string,
) (uint, bool) {
	id, err := strconv.ParseUint(
		c.Param(key),
		10,
		strconv.IntSize,
	)

	if err != nil || id == 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"INVALID_ID",
			"Invalid resource ID",
		)

		return 0, false
	}

	return uint(id), true
}

func bindJSON[T any](
	c *gin.Context,
) (T, bool) {
	var req T

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"Invalid request body",
		)

		return req, false
	}

	return req, true
}

func finish(
	c *gin.Context,
	status int,
	data any,
	err error,
) {
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, status, data)
}
