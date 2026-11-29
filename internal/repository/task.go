package repository

import (
	"context"

	"taskflow/internal/apperror"
	"taskflow/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(
	db *gorm.DB,
) *TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

func validateAssignees(
	tx *gorm.DB,
	projectID uint,
	userIDs []uint,
) ([]uint, error) {
	unique := make(map[uint]struct{})
	ids := make([]uint, 0, len(userIDs))

	for _, id := range userIDs {
		if _, exists := unique[id]; !exists {
			unique[id] = struct{}{}

			ids = append(ids, id)
		}
	}

	if len(ids) == 0 {
		return ids, nil
	}

	var count int64

	err := tx.
		Table("project_members").
		Where("project_id = ?", projectID).
		Where("user_id IN ?", ids).
		Count(&count).
		Error

	if err != nil {
		return nil, err
	}

	if count != int64(len(ids)) {
		return nil, apperror.ErrAssigneeNotProjectMember
	}

	return ids, nil
}

func (r *TaskRepository) Create(
	ctx context.Context,
	task *model.Task,
	userIDs []uint,
) error {
	err := r.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {

			ids, err := validateAssignees(
				tx,
				task.ProjectID,
				userIDs,
			)

			if err != nil {
				return err
			}

			if err := tx.Create(task).Error; err != nil {
				return err
			}

			return insertAssignees(
				tx,
				task.ID,
				ids,
			)
		})

	return translateError(err)
}

func insertAssignees(
	tx *gorm.DB,
	taskID uint,
	ids []uint,
) error {
	if len(ids) == 0 {
		return nil
	}

	rows := make([]map[string]any, 0, len(ids))

	for _, userID := range ids {
		rows = append(rows, map[string]any{
			"task_id": taskID,
			"user_id": userID,
		})
	}

	return tx.
		Table("task_assignees").
		Clauses(clause.OnConflict{
			DoNothing: true,
		}).
		Create(rows).
		Error
}

func (r *TaskRepository) FindByID(
	ctx context.Context,
	id uint,
) (*model.Task, error) {
	var task model.Task

	err := r.db.
		WithContext(ctx).
		First(&task, id).
		Error

	if err != nil {
		return nil, translateError(err)
	}

	return &task, nil
}

func (r *TaskRepository) FindDetails(
	ctx context.Context,
	id uint,
) (*model.Task, error) {
	var task model.Task

	err := r.db.
		WithContext(ctx).
		Preload("Assignees").
		Preload("Comments").
		Preload("Comments.Author").
		First(&task, id).
		Error

	if err != nil {
		return nil, translateError(err)
	}

	return &task, nil
}

func (r *TaskRepository) FindByProject(
	ctx context.Context,
	projectID uint,
) ([]model.Task, error) {
	tasks := make([]model.Task, 0)

	err := r.db.
		WithContext(ctx).
		Where("project_id = ?", projectID).
		Preload("Assignees").
		Order("id DESC").
		Limit(100).
		Find(&tasks).
		Error

	return tasks, translateError(err)
}

func (r *TaskRepository) Update(
	ctx context.Context,
	id uint,
	fields map[string]any,
) error {
	if len(fields) == 0 {
		return nil
	}

	result := r.db.
		WithContext(ctx).
		Model(&model.Task{}).
		Where("id = ?", id).
		Updates(fields)

	if result.Error != nil {
		return translateError(result.Error)
	}

	if result.RowsAffected == 0 {
		return apperror.ErrNotFound
	}

	return nil
}

func (r *TaskRepository) AssignUsers(
	ctx context.Context,
	taskID uint,
	projectID uint,
	userIDs []uint,
) error {
	err := r.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {

			ids, err := validateAssignees(
				tx,
				projectID,
				userIDs,
			)

			if err != nil {
				return err
			}

			return insertAssignees(
				tx,
				taskID,
				ids,
			)
		})

	return translateError(err)
}

func (r *TaskRepository) CreateComment(
	ctx context.Context,
	comment *model.Comment,
) error {
	err := r.db.
		WithContext(ctx).
		Create(comment).
		Error

	return translateError(err)
}

func (r *TaskRepository) Delete(
	ctx context.Context,
	taskID uint,
) error {
	err := r.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {

			if err := tx.Exec(`
                DELETE FROM task_assignees
                WHERE task_id = ?
            `, taskID).Error; err != nil {
				return err
			}

			if err := tx.
				Where("task_id = ?", taskID).
				Delete(&model.Comment{}).
				Error; err != nil {
				return err
			}

			result := tx.Delete(
				&model.Task{},
				taskID,
			)

			if result.Error != nil {
				return result.Error
			}

			if result.RowsAffected == 0 {
				return apperror.ErrNotFound
			}

			return nil
		})

	return translateError(err)
}
