package model

import "time"

type TaskStatus string

const (
    StatusTodo       TaskStatus = "todo"
    StatusInProgress TaskStatus = "in_progress"
    StatusDone       TaskStatus = "done"
)

type Task struct {
    ID uint `gorm:"primaryKey" json:"id"`

    Title string `gorm:"size:200;not null" json:"title"`

    Description string `gorm:"type:text" json:"description"`

    Status TaskStatus `gorm:"size:20;not null;default:todo;check:task_status,status IN ('todo','in_progress','done')" json:"status"`

    ProjectID uint `gorm:"index;not null" json:"project_id"`

    Assignees []User `gorm:"many2many:task_assignees" json:"assignees,omitempty"`

    Comments []Comment `gorm:"foreignKey:TaskID;constraint:OnDelete:CASCADE" json:"comments,omitempty"`

    DueAt *time.Time `json:"due_at"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}