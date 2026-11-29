package dto

import "time"

type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=3,max=200"`
	Description string     `json:"description" binding:"max=5000"`
	DueAt       *time.Time `json:"due_at"`
	AssigneeIDs []uint     `json:"assignee_ids" binding:"max=50,dive,gt=0"`
}

type UpdateTaskRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=3,max=200"`
	Description *string `json:"description" binding:"omitempty,max=5000"`
	Status      *string `json:"status" binding:"omitempty,oneof=todo in_progress done"`
}

type AssignTaskRequest struct {
	UserIDs []uint `json:"user_ids" binding:"required,max=50,dive,gt=0"`
}

type CreateCommentRequest struct {
	Body string `json:"body" binding:"required,min=1,max=5000"`
}
