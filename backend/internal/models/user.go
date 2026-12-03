package models

type User struct {
	BaseModel
	Email    string `gorm:"uniqueIndex;size:255;not null" json:"email"`
	Name     string `gorm:"size:100;not null" json:"name"`
	Password string `gorm:"size:255;not null" json:"-"`
}

func (User) ModelName() string{
	return "User"
}
