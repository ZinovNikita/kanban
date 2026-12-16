package models

import (
	"github.com/google/uuid"
)

type Attachment struct {
	BaseModel
	ModelName  string    `gorm:"size:100;not null;index" json:"model_name"`
	EntityID   uuid.UUID `gorm:"type:uuid;not null;index" json:"entity_id"`
	FileName   string    `gorm:"size:255;not null" json:"file_name"`
	StorageKey string    `gorm:"size:255;not null" json:"storage_key"`
	MimeType   string    `gorm:"size:80;not null" json:"mime_type"`
	Size       int64     `gorm:"not null" json:"size"`
}
