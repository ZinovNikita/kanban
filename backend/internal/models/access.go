package models

import "github.com/google/uuid"

// Доступ к предсталвениям
type Access struct {
	BaseModel
	ViewID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_access_view_user" json:"view_id"`
	UserID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_access_view_user" json:"user_id"`

	// Связи (Foreign Keys)
	View   *View     `gorm:"foreignKey:ViewID;references:ID" json:"view,omitempty"`
	User   *User     `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}
