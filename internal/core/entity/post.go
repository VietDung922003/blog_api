package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Post struct {
	Id      string `json:"post_id" gorm:"type:uuid;primaryKey"`
	Title   string `json:"title"`
	Content string `json:"content"`
	PublishDate time.Time `json:"publish_date" gorm:"autoCreateTime"`
	UserId string `json:"user_id" gorm:"type:uuid;not null"`
}

func (p *Post) BeforeCreate(tx *gorm.DB) (err error) {
	if p.Id == "" {
		p.Id = uuid.NewString()
	}
	return
}

