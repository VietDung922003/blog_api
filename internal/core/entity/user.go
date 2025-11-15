package entity

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	Id       string `json:"user_id" gorm:"type:uuid;primaryKey"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Bio      string `json:"bio"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.Id == "" {
		u.Id = uuid.NewString()
	}
	return
}