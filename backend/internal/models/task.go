package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Карточка/Задача
type Task struct {
	BaseModel
	Title       string     `gorm:"size:255;not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	GroupID     uuid.UUID  `gorm:"type:uuid;not null" json:"group_id"`
	ExecutorID  *uuid.UUID `gorm:"type:uuid" json:"executor_id"`       // nullable: исполнитель может быть не назначен
	Deadline    *time.Time `json:"deadline"`                           // nullable: срок может быть не задан
	Position    float64    `gorm:"not null;default:0" json:"position"` // порядок внутри колонки

	// Связи (Foreign Keys)
	Group    *Group `gorm:"foreignKey:GroupID;references:ID" json:"group,omitempty"`
	Executor *User  `gorm:"foreignKey:ExecutorID;references:ID" json:"executor,omitempty"`
}

func (Task) ModelName() string {
	return "Task"
}

func ReindexGroup(db *gorm.DB, groupID uuid.UUID) error {
	var ids []uuid.UUID
	if err := db.Model(new(Task)).
		Where("group_id = ?", groupID).
		Order("position ASC").
		Pluck("id", &ids).Error; err != nil {
		return err
	}
	for i, id := range ids {
		if err := db.Model(new(Task)).
			Where("id = ?", id).
			Update("position", float64(i+1)*1000).Error; err != nil {
			return err
		}
	}
	return nil
}

func HasTaskAccess(db *gorm.DB, taskID, userID uuid.UUID) bool {
	var count int64
	err := db.Model(&Task{}).
		Where("tasks.id = ?", taskID).
		Joins(`JOIN groups g ON g.id = tasks.group_id JOIN views v ON v.id = g.view_id
		AND (v.created_by_id = ? OR EXISTS (SELECT 1 FROM accesses a WHERE a.view_id = v.id AND a.user_id = ?))`, userID, userID).
		Count(&count).Error
	return err == nil && count > 0
}
