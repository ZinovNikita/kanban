package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Колонка/Группа
type Group struct {
	BaseModel
	Name   string    `gorm:"size:200;not null" json:"name"`
	ViewID uuid.UUID `gorm:"type:uuid;not null" json:"view_id"`

	// Связи (Foreign Keys)
	View *View `gorm:"foreignKey:ViewID;references:ID" json:"view,omitempty"`
}

func (Group) ModelName() string {
	return "Group"
}

var InboxGroupID = uuid.UUID{0x49, 0x6e, 0x62, 0x6f, 0x78, 0x47, 0x40, 0x00, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00} // InboxGroup в байтах

func AccessibleGroups(userID uuid.UUID) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(`groups.id = ?
			OR EXISTS (SELECT 1 FROM views v WHERE v.id = groups.view_id AND v.created_by_id = ?)
			OR EXISTS (SELECT 1 FROM accesses a WHERE a.view_id = groups.view_id AND a.user_id = ?)`,
			InboxGroupID, userID, userID)
	}
}
