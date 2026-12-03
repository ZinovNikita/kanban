package models

// Доска/Представление
type View struct {
	BaseModel
	Name 			string 		 `gorm:"size:200;not null" json:"name"`
}

func (View) ModelName() string{
	return "View"
}
