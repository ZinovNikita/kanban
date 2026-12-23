package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Теги
type Tags []string

func (t Tags) Value() (driver.Value, error) {
	return json.Marshal(t)
}

func (t *Tags) Scan(v any) error {
	var b []byte
	switch val := v.(type) {
	case []byte:
		b = val
	case string:
		b = []byte(val)
	default:
		return fmt.Errorf("неподдерживаемый тип для Tags: %T", v)
	}
	return json.Unmarshal(b, t)
}

// Чеклист
type ChecklistItem struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type ChecklistItems []ChecklistItem

func (c ChecklistItems) Value() (driver.Value, error) {
	return json.Marshal(c)
}

func (c *ChecklistItems) Scan(v any) error {
	var b []byte
	switch val := v.(type) {
	case []byte:
		b = val
	case string:
		b = []byte(val)
	default:
		return fmt.Errorf("неподдерживаемый тип для ChecklistItems: %T", v)
	}
	return json.Unmarshal(b, c)
}

// ValidateChecklist — вызывай в handler'е перед сохранением
func ValidateChecklist(c ChecklistItems) error {
	if len(c) > 100 {
		return fmt.Errorf("слишком много пунктов: %d", len(c))
	}
	seen := make(map[string]struct{}, len(c))
	for i, item := range c {
		text := strings.TrimSpace(item.Text)
		if text == "" {
			return fmt.Errorf("пункт %d: текст не может быть пустым", i)
		}
		if len(text) > 255 {
			return fmt.Errorf("пункт %d: текст длиннее 255 символов", i)
		}
		if _, dup := seen[text]; dup {
			return fmt.Errorf("пункт %d: дубликат %q", i, text)
		}
		seen[text] = struct{}{}
	}
	return nil
}

// Карточка/Задача
type Task struct {
	BaseModel
	Title       string         `gorm:"size:255;not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	GroupID     uuid.UUID      `gorm:"type:uuid;not null" json:"group_id"`
	ExecutorID  *uuid.UUID     `gorm:"type:uuid" json:"executor_id"`       // nullable: исполнитель может быть не назначен
	Deadline    *time.Time     `json:"deadline"`                           // nullable: срок может быть не задан
	Position    float64        `gorm:"not null;default:0" json:"position"` // порядок внутри колонки
	Tags        Tags           `gorm:"type:jsonb;not null;default:'[]'" json:"tags"`
	Checklist   ChecklistItems `gorm:"type:jsonb;not null;default:'[]'" json:"checklist"`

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

func AccessibleTo(userID uuid.UUID) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Joins(`JOIN groups g ON g.id = tasks.group_id
			JOIN views v ON v.id = g.view_id`).
			Where(`v.created_by_id = ?
				OR EXISTS (SELECT 1 FROM accesses a WHERE a.view_id = v.id AND a.user_id = ?)
				OR (tasks.group_id = ? and (tasks.created_by_id = ? or tasks.executor_id = ?))`,
				userID, userID, InboxGroupID, userID, userID)
	}
}

func HasTaskAccess(db *gorm.DB, taskID, userID uuid.UUID) bool {
	var count int64
	err := db.Model(&Task{}).
		Scopes(AccessibleTo(userID)).
		Where("tasks.id = ?", taskID).
		Count(&count).Error
	return err == nil && count > 0
}
