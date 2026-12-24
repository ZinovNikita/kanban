package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// Колонки/Группы
type Groups []string

func (g Groups) Value() (driver.Value, error) {
	return json.Marshal(g)
}

func (g *Groups) Scan(v any) error {
	var b []byte
	switch val := v.(type) {
	case []byte:
		b = val
	case string:
		b = []byte(val)
	default:
		return errors.New("неподдерживаемый тип для Tags")
	}
	return json.Unmarshal(b, g)
}

// Шаблон доски
type Template struct {
	BaseModel
	Name   string `gorm:"type:text" json:"name"`
	Groups Groups `gorm:"type:jsonb;not null;default:'[]'" json:"groups"`
}
