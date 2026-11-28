package repository

import (
	"context"
	"gorm.io/gorm"
	"taskflow/internal/model"
)

type TaskRepository interface {
	Create(ctx context.Context, task *model.Task) error
	FindByID(ctx context.Context, id uint) (*model.Task, error)
	FindByProject(ctx context.Context, projectID uint) ([]model.Task, error)
	UpdateStatus(ctx context.Context, id uint, status model.TaskStatus) error
	Delete(ctx context.Context, id uint) error
}

type taskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{
		db: db,
	}
}

func (r *taskRepository) Create(
	ctx context.Context,
	task *model.Task,
) error {
	return r.db.
		WithContext(ctx).
		Create(task).
		Error
}

func (r *taskRepository) FindByID(
	ctx context.Context,
	id uint,
) (*model.Task, error) {
	var task model.Task

	err := r.db.
		WithContext(ctx).
		Preload("Assignees").
		Preload("Comments").
		First(&task, id).
		Error

	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (r *taskRepository) FindByProject(
	ctx context.Context,
	projectID uint,
) ([]model.Task, error) {
	var tasks []model.Task

	err := r.db.
		WithContext(ctx).
		Where("project_id = ?", projectID).
		Order("id DESC").
		Preload("Assignees").
		Find(&tasks).
		Error

	return tasks, err
}

func (r *taskRepository) UpdateStatus(
	ctx context.Context,
	id uint,
	status model.TaskStatus,
) error {
	result := r.db.
		WithContext(ctx).
		Model(&model.Task{}).
		Where("id = ?", id).
		Update("status", status)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *taskRepository) Delete(
	ctx context.Context,
	id uint,
) error {
	result := r.db.
		WithContext(ctx).
		Delete(&model.Task{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
