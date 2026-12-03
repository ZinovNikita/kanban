package models

import "github.com/google/uuid"

// Колонка/Группа
type Access struct {
	BaseModel
	ViewID      uuid.UUID `gorm:"type:uuid;not null" json:"view_id"`
	UserID 			uuid.UUID `gorm:"type:uuid" json:"user_id"`

	// Связи (Foreign Keys)
	View     		*View  		`gorm:"foreignKey:ViewID" json:"view,omitempty"`
	User 				*User  	 	`gorm:"foreignKey:UserID" json:"user,omitempty"`
}
