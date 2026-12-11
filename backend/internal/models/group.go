package models

import "github.com/google/uuid"

// Колонка/Группа
type Group struct {
	BaseModel
	Name     string    `gorm:"size:200;not null" json:"name"`
	ViewID   uuid.UUID `gorm:"type:uuid;not null" json:"view_id"`
	Position int       `gorm:"not null;default:0" json:"position"`

	// Связи (Foreign Keys)
	View *View `gorm:"foreignKey:ViewID;references:ID" json:"view,omitempty"`
}

func (Group) ModelName() string {
	return "Group"
}

var InboxGroupID = uuid.UUID{0x49, 0x6e, 0x62, 0x6f, 0x78, 0x47, 0x40, 0x00, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00} // InboxGroup в байтах
