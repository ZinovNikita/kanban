package models

import "github.com/google/uuid"

// Комментарии к карточке
type Comment struct {
	BaseModel
	TaskID  uuid.UUID `gorm:"type:uuid;not null" json:"task_id"`
	Comment string    `gorm:"type:text" json:"comment"`

	// Связи (Foreign Keys)
	Task *Task `gorm:"foreignKey:TaskID;references:ID" json:"task,omitempty"`
}
