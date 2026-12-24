package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Доступ к предсталвениям
type Access struct {
	BaseModel
	ViewID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_access_view_user" json:"view_id"`
	UserID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_access_view_user" json:"user_id"`

	// Связи (Foreign Keys)
	View *View `gorm:"foreignKey:ViewID;references:ID" json:"view,omitempty"`
	User *User `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}

func GetViewUsers(db *gorm.DB, viewID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	if err := db.Model(new(Access)).
		Where("view_id = ?", viewID).
		Pluck("user_id", &ids).Error; err != nil {
		return nil, err
	}
	var item View
	if err := db.First(&item, "id = ?", viewID).Error; err != nil {
		return nil, err
	}
	if item.CreatedByID != nil {
		ids = append(ids, *item.CreatedByID)
	}
	return ids, nil
}
