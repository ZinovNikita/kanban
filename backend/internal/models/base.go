package models

import (
	"time"
	"github.com/google/uuid"
)

// Базовые поля для всех моделей: ID, createdAt, updatedAt
type BaseModel struct {
	ID        	uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt 	time.Time  `json:"created_at"`
	CreatedByID *uuid.UUID `gorm:"type:uuid" json:"created_by_id"`
	UpdatedAt 	time.Time  `json:"updated_at"`
	UpdatedByID *uuid.UUID `gorm:"type:uuid" json:"updated_by_id"`

	// Связи (Foreign Keys)
	CreatedBy 		*User  	 `gorm:"foreignKey:CreatedByID" json:"created_by,omitempty"`
	UpdatedBy 		*User  	 `gorm:"foreignKey:UpdatedByID" json:"updated_by,omitempty"`
}
