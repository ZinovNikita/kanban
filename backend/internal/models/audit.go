package models

import (
	"github.com/google/uuid"
)

// Изменения Моделей
type Audit struct {
	BaseModel
	ModelName string    `gorm:"size:100;not null;index" json:"table_name"` // например, "tasks"
	EntityID  uuid.UUID `gorm:"type:uuid;not null;index" json:"entity_id"` // ID изменённой записи
	Action    string    `gorm:"size:20;not null;index" json:"action"`      // "create", "update", "delete"
}
