package dto

type CreateProjectRequest struct {
	Name string `json:"name" binding:"required,min=3,max=150" minLength:"3" maxLength:"150" example:"Website redesign"`

	Description string `json:"description" binding:"max=5000" required:"false" maxLength:"5000" nullable:"true"`
}

type UpdateProjectRequest struct {
	Name *string `json:"name" binding:"omitempty,min=3,max=150" required:"false" minLength:"3" maxLength:"150" nullable:"true"`

	Description *string `json:"description" binding:"omitempty,max=5000" required:"false" maxLength:"5000" nullable:"true"`
}

type AddMemberRequest struct {
	UserID uint `json:"user_id" binding:"required,gt=0" minimum:"1" example:"2"`
}
