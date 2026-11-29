package dto

import "time"

type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=3,max=200" minLength:"3" maxLength:"200" example:"Write release notes"`
	Description string     `json:"description" binding:"max=5000" required:"false" maxLength:"5000" nullable:"true"`
	DueAt       *time.Time `json:"due_at" required:"false"`
	AssigneeIDs []uint     `json:"assignee_ids" binding:"max=50,dive,gt=0" required:"false" maxItems:"50" minimum:"1" nullable:"true" doc:"IDs of current project members"`
}

type UpdateTaskRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=3,max=200" required:"false" minLength:"3" maxLength:"200" nullable:"true"`
	Description *string `json:"description" binding:"omitempty,max=5000" required:"false" maxLength:"5000" nullable:"true"`
	Status      *string `json:"status" binding:"omitempty,oneof=todo in_progress done" required:"false" enum:"todo,in_progress,done"`
}

type AssignTaskRequest struct {
	UserIDs []uint `json:"user_ids" binding:"required,max=50,dive,gt=0" maxItems:"50" minimum:"1" nullable:"false" doc:"IDs of current project members" example:"[2]"`
}

type CreateCommentRequest struct {
	Body string `json:"body" binding:"required,min=1,max=5000" minLength:"1" maxLength:"5000" example:"The release notes are ready for review."`
}
