package models

import "github.com/google/uuid"

// Доска/Представление
type View struct {
	BaseModel
	Name 			string 		 `gorm:"size:200;not null" json:"name"`
	OwnerID  *uuid.UUID	 `gorm:"type:uuid" json:"executor_id"`          // nullable: исполнитель может быть не назначен

	// Связи (Foreign Keys)
	Owner 		*User  		 `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
}
