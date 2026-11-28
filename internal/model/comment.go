package model

import "time"

type Comment struct {
    ID uint `gorm:"primaryKey" json:"id"`

    Body string `gorm:"type:text;not null" json:"body"`

    TaskID uint `gorm:"index;not null" json:"task_id"`

    UserID uint `gorm:"index;not null" json:"user_id"`

    Author *User `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"author,omitempty"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}