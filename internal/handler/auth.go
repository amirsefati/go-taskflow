package handler

import (
	"net/http"

	"taskflow/internal/dto"
	"taskflow/internal/middleware"
	"taskflow/internal/response"
	"taskflow/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(
	service *service.AuthService,
) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"Invalid registration data",
		)

		return
	}

	user, err := h.service.Register(
		c.Request.Context(),
		req,
	)

	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"Invalid login data",
		)

		return
	}

	result, err := h.service.Login(
		c.Request.Context(),
		req,
	)

	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, result)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)

	user, err := h.service.Me(
		c.Request.Context(),
		userID,
	)

	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, user)
}
