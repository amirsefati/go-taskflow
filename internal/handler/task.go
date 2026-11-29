package handler

import (
	"net/http"

	"taskflow/internal/dto"
	"taskflow/internal/middleware"
	"taskflow/internal/service"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(
	service *service.TaskService,
) *TaskHandler {
	return &TaskHandler{
		service: service,
	}
}

func (h *TaskHandler) Create(c *gin.Context) {
	projectID, ok := parseID(c, "id")

	if !ok {
		return
	}

	req, ok := bindJSON[dto.CreateTaskRequest](c)

	if !ok {
		return
	}

	task, err := h.service.Create(
		c.Request.Context(),
		projectID,
		middleware.GetUserID(c),
		req,
	)

	finish(c, http.StatusCreated, task, err)
}

func (h *TaskHandler) List(c *gin.Context) {
	projectID, ok := parseID(c, "id")

	if !ok {
		return
	}

	tasks, err := h.service.List(
		c.Request.Context(),
		projectID,
		middleware.GetUserID(c),
	)

	finish(c, http.StatusOK, tasks, err)
}

func (h *TaskHandler) Get(c *gin.Context) {
	taskID, ok := parseID(c, "id")

	if !ok {
		return
	}

	task, err := h.service.Get(
		c.Request.Context(),
		taskID,
		middleware.GetUserID(c),
	)

	finish(c, http.StatusOK, task, err)
}

func (h *TaskHandler) Update(c *gin.Context) {
	taskID, ok := parseID(c, "id")

	if !ok {
		return
	}

	req, ok := bindJSON[dto.UpdateTaskRequest](c)

	if !ok {
		return
	}

	err := h.service.Update(
		c.Request.Context(),
		taskID,
		middleware.GetUserID(c),
		req,
	)

	finish(c, http.StatusOK, gin.H{
		"message": "Task updated",
	}, err)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	taskID, ok := parseID(c, "id")

	if !ok {
		return
	}

	err := h.service.Delete(
		c.Request.Context(),
		taskID,
		middleware.GetUserID(c),
	)

	finish(c, http.StatusOK, gin.H{
		"message": "Task deleted",
	}, err)
}

func (h *TaskHandler) Assign(c *gin.Context) {
	taskID, ok := parseID(c, "id")

	if !ok {
		return
	}

	req, ok := bindJSON[dto.AssignTaskRequest](c)

	if !ok {
		return
	}

	err := h.service.Assign(
		c.Request.Context(),
		taskID,
		middleware.GetUserID(c),
		req,
	)

	finish(c, http.StatusOK, gin.H{
		"message": "Users assigned",
	}, err)
}

func (h *TaskHandler) AddComment(c *gin.Context) {
	taskID, ok := parseID(c, "id")

	if !ok {
		return
	}

	req, ok := bindJSON[dto.CreateCommentRequest](c)

	if !ok {
		return
	}

	comment, err := h.service.AddComment(
		c.Request.Context(),
		taskID,
		middleware.GetUserID(c),
		req,
	)

	finish(c, http.StatusCreated, comment, err)
}
