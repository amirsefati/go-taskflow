package repository

import (
    "context"

    "taskflow/internal/model"

    "gorm.io/gorm"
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
    return r.db.
        WithContext(ctx).
        Transaction(func(tx *gorm.DB) error {

            if err := tx.Create(project).Error; err != nil {
                return err
            }

            owner := model.User{
                ID: project.OwnerID,
            }

            return tx.
                Model(project).
                Association("Members").
                Append(&owner)
        })
}