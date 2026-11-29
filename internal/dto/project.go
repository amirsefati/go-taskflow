package dto

type CreateProjectRequest struct {
	Name string `json:"name" binding:"required,min=3,max=150"`

	Description string `json:"description" binding:"max=5000"`
}

type UpdateProjectRequest struct {
	Name *string `json:"name" binding:"omitempty,min=3,max=150"`

	Description *string `json:"description" binding:"omitempty,max=5000"`
}

type AddMemberRequest struct {
	UserID uint `json:"user_id" binding:"required,gt=0"`
}
