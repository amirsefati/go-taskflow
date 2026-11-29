package handler

import (
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"taskflow/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func init() {
	// Register JSON names before Gin validates and caches any request types.
	if engine, ok := binding.Validator.Engine().(*validator.Validate); ok {
		engine.RegisterTagNameFunc(func(field reflect.StructField) string {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "-" {
				return ""
			}
			return name
		})
	}
}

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
		response.ValidationError(c, err)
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
