package models

import (
	"time"
	"github.com/google/uuid"
)

// Карточка/Задача
type Task struct {
	BaseModel
	Title       string     `gorm:"size:255;not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	GroupID     uuid.UUID  `gorm:"type:uuid;not null" json:"group_id"`
	ExecutorID  *uuid.UUID `gorm:"type:uuid" json:"executor_id"`          // nullable: исполнитель может быть не назначен
	Deadline    *time.Time `json:"deadline"`                              // nullable: срок может быть не задан
	Position    float64    `gorm:"not null;default:0" json:"position"` // порядок внутри колонки

	// Связи (Foreign Keys)
	Group    		*Group 		 `gorm:"foreignKey:GroupID;references:ID" json:"group,omitempty"`
	Executor 		*User  		 `gorm:"foreignKey:ExecutorID;references:ID" json:"executor,omitempty"`
}

func (Task) ModelName() string{
	return "Session"
}
