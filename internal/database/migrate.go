package database

import (
	"taskflow/internal/model"

    "gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &model.User{},
        &model.Profile{},
        &model.Project{},
        &model.Task{},
        &model.Comment{},
    )
}