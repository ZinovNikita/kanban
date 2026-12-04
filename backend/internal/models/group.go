package models

import "github.com/google/uuid"

// Колонка/Группа
type Group struct {
	BaseModel
	Name 				string 		 `gorm:"size:200;not null" json:"name"`
	ViewID      uuid.UUID  `gorm:"type:uuid;not null" json:"view_id"`
	Position 		int        `gorm:"not null;default:0" json:"position"`

	// Связи (Foreign Keys)
	View     		*View  		 `gorm:"foreignKey:ViewID;references:ID" json:"view,omitempty"`
}

func (Group) ModelName() string{
	return "Group"
}