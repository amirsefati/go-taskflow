package model

import (
	"time"
)

type Project struct {
	ID uint `gorm:"PrimaryKey" json:"id"`

	Name        string `gorm:"size:150" json:"name"`
	Description string `gorm:"size:200" json:""`

	OwnerID uint  `gorm:"index;not null" json:"owner_id"`
	Owner   *User `gorm:"foreignKey:OwnerID;constraint:OnDelete:RESTRICT" json:"owner,omitempty"`

	Members []User `gorm:"many2many:project_members" json:"members,omitonly"`

	Tasks []Task `gorm:"foreignKey:ProjectID;constraint:OnDelete:CASCADE" json:"tasks,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
