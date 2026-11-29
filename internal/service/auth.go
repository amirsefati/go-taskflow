package service

import (
	"context"
	"errors"
	"strings"

	"taskflow/internal/apperror"
	"taskflow/internal/dto"
	"taskflow/internal/model"
	"taskflow/internal/repository"
	"taskflow/internal/security"
)

type AuthService struct {
	users repository.UserRepository
	jwt   *security.JWTManager
}

func NewAuthService(
	users repository.UserRepository,
	jwt *security.JWTManager,
) *AuthService {
	return &AuthService{
		users: users,
		jwt:   jwt,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	req dto.RegisterRequest,
) (*dto.UserResponse, error) {
	name := strings.TrimSpace(req.Name)

	email := strings.ToLower(
		strings.TrimSpace(req.Email),
	)

	if len([]rune(name)) < 2 {
		return nil, apperror.ErrInvalidInput
	}

	hash, err := security.HashPassword(req.Password)

	if err != nil {
		return nil, err
	}

	user := model.User{
		Name:         name,
		Email:        email,
		PasswordHash: hash,
	}

	if err := s.users.Create(ctx, &user); err != nil {
		return nil, err
	}

	result := toUserResponse(&user)

	return &result, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	req dto.LoginRequest,
) (*dto.AuthResponse, error) {
	email := strings.ToLower(
		strings.TrimSpace(req.Email),
	)

	user, err := s.users.FindByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			return nil, apperror.ErrUnauthorized
		}

		return nil, err
	}

	if !security.CheckPassword(
		req.Password,
		user.PasswordHash,
	) {
		return nil, apperror.ErrUnauthorized
	}

	token, err := s.jwt.Generate(user.ID)

	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   s.jwt.ExpiresIn(),
		User:        toUserResponse(user),
	}, nil
}

func (s *AuthService) Me(
	ctx context.Context,
	userID uint,
) (*dto.UserResponse, error) {
	user, err := s.users.FindByID(ctx, userID)

	if err != nil {
		return nil, err
	}

	result := toUserResponse(user)

	return &result, nil
}

func toUserResponse(user *model.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}
}
