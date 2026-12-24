package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Доска/Представление
type View struct {
	BaseModel
	Name string `gorm:"size:200;not null" json:"name"`
}

func (View) ModelName() string {
	return "View"
}

var InboxViewID = uuid.UUID{0x49, 0x6e, 0x62, 0x6f, 0x78, 0x56, 0x40, 0x00, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00} // InboxView в байтах

func AccessibleViews(userID uuid.UUID) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(`views.created_by_id = ?
			OR EXISTS (SELECT 1 FROM accesses a WHERE a.view_id = views.id AND a.user_id = ?)
			OR views.id = ?`,
			userID, userID, InboxViewID)
	}
}
