package handler

import (
	"net/http"

	"taskflow/internal/dto"
	"taskflow/internal/middleware"
	"taskflow/internal/service"

	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	service *service.ProjectService
}

func NewProjectHandler(
	service *service.ProjectService,
) *ProjectHandler {
	return &ProjectHandler{service: service}
}

func (h *ProjectHandler) Create(c *gin.Context) {
	req, ok := bindJSON[dto.CreateProjectRequest](c)

	if !ok {
		return
	}

	project, err := h.service.Create(
		c.Request.Context(),
		middleware.GetUserID(c),
		req,
	)

	finish(c, http.StatusCreated, project, err)
}

func (h *ProjectHandler) List(c *gin.Context) {
	projects, err := h.service.List(
		c.Request.Context(),
		middleware.GetUserID(c),
	)

	finish(c, http.StatusOK, projects, err)
}

func (h *ProjectHandler) Get(c *gin.Context) {
	id, ok := parseID(c, "id")

	if !ok {
		return
	}

	project, err := h.service.Get(
		c.Request.Context(),
		id,
		middleware.GetUserID(c),
	)

	finish(c, http.StatusOK, project, err)
}

func (h *ProjectHandler) Update(c *gin.Context) {
	id, ok := parseID(c, "id")

	if !ok {
		return
	}

	req, ok := bindJSON[dto.UpdateProjectRequest](c)

	if !ok {
		return
	}

	err := h.service.Update(
		c.Request.Context(),
		id,
		middleware.GetUserID(c),
		req,
	)

	finish(c, http.StatusOK, gin.H{
		"message": "Project updated",
	}, err)
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	id, ok := parseID(c, "id")

	if !ok {
		return
	}

	err := h.service.Delete(
		c.Request.Context(),
		id,
		middleware.GetUserID(c),
	)

	finish(c, http.StatusOK, gin.H{
		"message": "Project deleted",
	}, err)
}

func (h *ProjectHandler) AddMember(c *gin.Context) {
	id, ok := parseID(c, "id")

	if !ok {
		return
	}

	req, ok := bindJSON[dto.AddMemberRequest](c)

	if !ok {
		return
	}

	err := h.service.AddMember(
		c.Request.Context(),
		id,
		middleware.GetUserID(c),
		req.UserID,
	)

	finish(c, http.StatusOK, gin.H{
		"message": "Member added",
	}, err)
}
