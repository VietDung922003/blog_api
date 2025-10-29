package entity

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Post struct {
	Id      string `json:"post_id" gorm:"type:uuid;primaryKey"`
	Title   string `json:"title"`
	Content string `json:"content"`
	//User    User   `json:"user_id"`
}

func (p *Post) BeforeCreate(tx *gorm.DB) (err error) {
	if p.Id == "" {
		p.Id = uuid.NewString()
	}
	return
}