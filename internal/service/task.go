package service

import (
	"context"
	"errors"
	"strings"

	"taskflow/internal/apperror"
	"taskflow/internal/dto"
	"taskflow/internal/model"
	"taskflow/internal/repository"
)

type TaskService struct {
	tasks    *repository.TaskRepository
	projects *ProjectService
}

func NewTaskService(
	tasks *repository.TaskRepository,
	projects *ProjectService,
) *TaskService {
	return &TaskService{
		tasks:    tasks,
		projects: projects,
	}
}

func (s *TaskService) Create(
	ctx context.Context,
	projectID uint,
	userID uint,
	req dto.CreateTaskRequest,
) (*model.Task, error) {
	if err := s.projects.RequireMember(
		ctx,
		projectID,
		userID,
	); err != nil {
		return nil, err
	}

	title := strings.TrimSpace(req.Title)

	if len([]rune(title)) < 3 {
		return nil, apperror.ErrInvalidInput
	}

	task := &model.Task{
		Title:       title,
		Description: req.Description,
		ProjectID:   projectID,
		Status:      model.StatusTodo,
		DueAt:       req.DueAt,
	}

	if err := s.tasks.Create(
		ctx,
		task,
		req.AssigneeIDs,
	); err != nil {
		if errors.Is(err, apperror.ErrAssigneeNotProjectMember) {
			return nil, &apperror.InvalidFieldError{
				Field:   "assignee_ids",
				Message: apperror.ErrAssigneeNotProjectMember.Error(),
			}
		}
		return nil, err
	}

	return task, nil
}

func (s *TaskService) authorizedTask(
	ctx context.Context,
	taskID uint,
	userID uint,
) (*model.Task, error) {
	task, err := s.tasks.FindByID(ctx, taskID)

	if err != nil {
		return nil, err
	}

	if err := s.projects.RequireMember(
		ctx,
		task.ProjectID,
		userID,
	); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) Get(
	ctx context.Context,
	taskID uint,
	userID uint,
) (*model.Task, error) {
	if _, err := s.authorizedTask(
		ctx, taskID, userID,
	); err != nil {
		return nil, err
	}

	return s.tasks.FindDetails(ctx, taskID)
}

func (s *TaskService) List(
	ctx context.Context,
	projectID uint,
	userID uint,
) ([]model.Task, error) {
	if err := s.projects.RequireMember(
		ctx, projectID, userID,
	); err != nil {
		return nil, err
	}

	return s.tasks.FindByProject(ctx, projectID)
}

func (s *TaskService) Update(
	ctx context.Context,
	taskID uint,
	userID uint,
	req dto.UpdateTaskRequest,
) error {
	if _, err := s.authorizedTask(
		ctx, taskID, userID,
	); err != nil {
		return err
	}

	fields := make(map[string]any)

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)

		if len([]rune(title)) < 3 {
			return apperror.ErrInvalidInput
		}

		fields["title"] = title
	}

	if req.Description != nil {
		fields["description"] = *req.Description
	}

	if req.Status != nil {
		status := model.TaskStatus(*req.Status)

		switch status {
		case model.StatusTodo,
			model.StatusInProgress,
			model.StatusDone:

			fields["status"] = status

		default:
			return apperror.ErrInvalidInput
		}
	}

	return s.tasks.Update(ctx, taskID, fields)
}

func (s *TaskService) Assign(
	ctx context.Context,
	taskID uint,
	userID uint,
	req dto.AssignTaskRequest,
) error {
	task, err := s.authorizedTask(
		ctx,
		taskID,
		userID,
	)

	if err != nil {
		return err
	}

	err = s.tasks.AssignUsers(
		ctx,
		task.ID,
		task.ProjectID,
		req.UserIDs,
	)
	if errors.Is(err, apperror.ErrAssigneeNotProjectMember) {
		return &apperror.InvalidFieldError{
			Field:   "user_ids",
			Message: apperror.ErrAssigneeNotProjectMember.Error(),
		}
	}
	return err
}

func (s *TaskService) AddComment(
	ctx context.Context,
	taskID uint,
	userID uint,
	req dto.CreateCommentRequest,
) (*model.Comment, error) {
	if _, err := s.authorizedTask(
		ctx, taskID, userID,
	); err != nil {
		return nil, err
	}

	body := strings.TrimSpace(req.Body)

	if body == "" {
		return nil, apperror.ErrInvalidInput
	}

	comment := &model.Comment{
		TaskID: taskID,
		UserID: userID,
		Body:   body,
	}

	if err := s.tasks.CreateComment(
		ctx,
		comment,
	); err != nil {
		return nil, err
	}

	return comment, nil
}

func (s *TaskService) Delete(
	ctx context.Context,
	taskID uint,
	userID uint,
) error {
	task, err := s.authorizedTask(
		ctx, taskID, userID,
	)

	if err != nil {
		return err
	}

	if err := s.projects.RequireOwner(
		ctx,
		task.ProjectID,
		userID,
	); err != nil {
		return err
	}

	return s.tasks.Delete(ctx, taskID)
}
