package repository

import (
	"context"

	"taskflow/internal/model"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(
		ctx context.Context,
		user *model.User,
	) error

	FindByEmail(
		ctx context.Context,
		email string,
	) (*model.User, error)

	FindByID(
		ctx context.Context,
		id uint,
	) (*model.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Create(
	ctx context.Context,
	user *model.User,
) error {
	err := r.db.
		WithContext(ctx).
		Create(user).
		Error

	return translateError(err)
}

func (r *userRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*model.User, error) {
	var user model.User

	err := r.db.
		WithContext(ctx).
		Where("email = ?", email).
		First(&user).
		Error

	if err != nil {
		return nil, translateError(err)
	}

	return &user, nil
}

func (r *userRepository) FindByID(
	ctx context.Context,
	id uint,
) (*model.User, error) {
	var user model.User

	err := r.db.
		WithContext(ctx).
		First(&user, id).
		Error

	if err != nil {
		return nil, translateError(err)
	}

	return &user, nil
}
