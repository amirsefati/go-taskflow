package repository

import (
	"context"

	"taskflow/internal/apperror"
	"taskflow/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(
	db *gorm.DB,
) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(
	ctx context.Context,
	project *model.Project,
) error {
	err := r.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {

			if err := tx.Create(project).Error; err != nil {
				return err
			}

			return tx.
				Table("project_members").
				Create(map[string]any{
					"project_id": project.ID,
					"user_id":    project.OwnerID,
				}).
				Error
		})

	return translateError(err)
}

func (r *ProjectRepository) FindByID(
	ctx context.Context,
	id uint,
) (*model.Project, error) {
	var project model.Project

	err := r.db.
		WithContext(ctx).
		Preload("Owner").
		Preload("Members").
		First(&project, id).
		Error

	if err != nil {
		return nil, translateError(err)
	}

	return &project, nil
}

func (r *ProjectRepository) FindByUser(
	ctx context.Context,
	userID uint,
) ([]model.Project, error) {
	projects := make([]model.Project, 0)

	err := r.db.
		WithContext(ctx).
		Model(&model.Project{}).
		Joins(`
            JOIN project_members pm
            ON pm.project_id = projects.id
        `).
		Where("pm.user_id = ?", userID).
		Select("projects.*").
		Order("projects.id DESC").
		Limit(100).
		Find(&projects).
		Error

	return projects, translateError(err)
}

func (r *ProjectRepository) Update(
	ctx context.Context,
	id uint,
	fields map[string]any,
) error {
	if len(fields) == 0 {
		return nil
	}

	result := r.db.
		WithContext(ctx).
		Model(&model.Project{}).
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

func (r *ProjectRepository) IsOwner(
	ctx context.Context,
	projectID uint,
	userID uint,
) (bool, error) {
	var exists bool

	err := r.db.
		WithContext(ctx).
		Raw(`
            SELECT EXISTS (
                SELECT 1
                FROM projects
                WHERE id = ?
                AND owner_id = ?
            )
        `, projectID, userID).
		Scan(&exists).
		Error

	return exists, translateError(err)
}

func (r *ProjectRepository) IsMember(
	ctx context.Context,
	projectID uint,
	userID uint,
) (bool, error) {
	var exists bool

	err := r.db.
		WithContext(ctx).
		Raw(`
            SELECT EXISTS (
                SELECT 1
                FROM project_members
                WHERE project_id = ?
                AND user_id = ?
            )
        `, projectID, userID).
		Scan(&exists).
		Error

	return exists, translateError(err)
}

func (r *ProjectRepository) AddMember(
	ctx context.Context,
	projectID uint,
	userID uint,
) error {
	err := r.db.
		WithContext(ctx).
		Table("project_members").
		Clauses(clause.OnConflict{
			DoNothing: true,
		}).
		Create(map[string]any{
			"project_id": projectID,
			"user_id":    userID,
		}).
		Error

	return translateError(err)
}

func (r *ProjectRepository) Delete(
	ctx context.Context,
	projectID uint,
) error {
	err := r.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {

			if err := tx.Exec(`
                DELETE FROM task_assignees
                WHERE task_id IN (
                    SELECT id FROM tasks
                    WHERE project_id = ?
                )
            `, projectID).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
                DELETE FROM comments
                WHERE task_id IN (
                    SELECT id FROM tasks
                    WHERE project_id = ?
                )
            `, projectID).Error; err != nil {
				return err
			}

			if err := tx.
				Where("project_id = ?", projectID).
				Delete(&model.Task{}).
				Error; err != nil {
				return err
			}

			if err := tx.Exec(`
                DELETE FROM project_members
                WHERE project_id = ?
            `, projectID).Error; err != nil {
				return err
			}

			result := tx.Delete(
				&model.Project{},
				projectID,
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
