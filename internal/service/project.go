package service

import (
	"context"
	"strings"

	"taskflow/internal/apperror"
	"taskflow/internal/dto"
	"taskflow/internal/model"
	"taskflow/internal/repository"
)

type ProjectService struct {
	projects *repository.ProjectRepository
	users    repository.UserRepository
}

func NewProjectService(
	projects *repository.ProjectRepository,
	users repository.UserRepository,
) *ProjectService {
	return &ProjectService{
		projects: projects,
		users:    users,
	}
}

func (s *ProjectService) Create(
	ctx context.Context,
	userID uint,
	req dto.CreateProjectRequest,
) (*model.Project, error) {
	name := strings.TrimSpace(req.Name)

	if len([]rune(name)) < 3 {
		return nil, apperror.ErrInvalidInput
	}

	project := &model.Project{
		Name:        name,
		Description: req.Description,
		OwnerID:     userID,
	}

	if err := s.projects.Create(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

func (s *ProjectService) List(
	ctx context.Context,
	userID uint,
) ([]model.Project, error) {
	return s.projects.FindByUser(ctx, userID)
}

func (s *ProjectService) RequireMember(
	ctx context.Context,
	projectID uint,
	userID uint,
) error {
	allowed, err := s.projects.IsMember(
		ctx,
		projectID,
		userID,
	)

	if err != nil {
		return err
	}

	if !allowed {
		return apperror.ErrForbidden
	}

	return nil
}

func (s *ProjectService) RequireOwner(
	ctx context.Context,
	projectID uint,
	userID uint,
) error {
	allowed, err := s.projects.IsOwner(
		ctx,
		projectID,
		userID,
	)

	if err != nil {
		return err
	}

	if !allowed {
		return apperror.ErrForbidden
	}

	return nil
}

func (s *ProjectService) Get(
	ctx context.Context,
	projectID uint,
	userID uint,
) (*model.Project, error) {
	if err := s.RequireMember(
		ctx, projectID, userID,
	); err != nil {
		return nil, err
	}

	return s.projects.FindByID(ctx, projectID)
}

func (s *ProjectService) Update(
	ctx context.Context,
	projectID uint,
	userID uint,
	req dto.UpdateProjectRequest,
) error {
	if err := s.RequireOwner(
		ctx, projectID, userID,
	); err != nil {
		return err
	}

	fields := make(map[string]any)

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)

		if len([]rune(name)) < 3 {
			return apperror.ErrInvalidInput
		}

		fields["name"] = name
	}

	if req.Description != nil {
		fields["description"] = *req.Description
	}

	return s.projects.Update(
		ctx,
		projectID,
		fields,
	)
}

func (s *ProjectService) Delete(
	ctx context.Context,
	projectID uint,
	userID uint,
) error {
	if err := s.RequireOwner(
		ctx, projectID, userID,
	); err != nil {
		return err
	}

	return s.projects.Delete(ctx, projectID)
}

func (s *ProjectService) AddMember(
	ctx context.Context,
	projectID uint,
	ownerID uint,
	memberID uint,
) error {
	if err := s.RequireOwner(
		ctx, projectID, ownerID,
	); err != nil {
		return err
	}

	if _, err := s.users.FindByID(
		ctx, memberID,
	); err != nil {
		return err
	}

	return s.projects.AddMember(
		ctx,
		projectID,
		memberID,
	)
}
