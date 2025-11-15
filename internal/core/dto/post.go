package dto

import (
	"blog-api/internal/core/entity"
	"strings"
	"time"

	"errors"

	"github.com/google/uuid"
)

type PostDTO struct {
	Id string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	PublishDate string `json:"publish_date"`
}

func MapPostToDTO(post entity.Post) *PostDTO {
	day := post.PublishDate.Format(time.RFC3339)
	dto := &PostDTO{
		Id: post.Id,
		Title: post.Title,
		Content: post.Content,
		PublishDate: day,
	}

	return dto
}

type UpdatePostRequest struct {
	ID      string  `uri:"id" binding:"uuid"`
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

func (input *UpdatePostRequest) Validate() error {
	// Validate ID
	if strings.TrimSpace(input.ID) == "" {
		return errors.New("id not empty")
	}
	if _, err := uuid.Parse(input.ID); err != nil {
		return errors.New("id must be true format")
	}

	// Ít nhất phải có một trường để cập nhật
	if input.Title == nil && input.Content == nil {
		return errors.New("title or content required")
	}

	// Validate Title nếu được gửi lên
	if input.Title != nil {
		if strings.TrimSpace(*input.Title) == "" {
			return errors.New("title not empty")
		}
	}

	// Validate Content nếu được gửi lên
	if input.Content != nil {
		if len(strings.TrimSpace(*input.Content)) < 10 {
			return errors.New("content at least 10 characters")
		}
	}

	return nil
}

func (input UpdatePostRequest) ToUpdateMap() map[string]interface{} {
	updateMap := make(map[string]interface{})

	if input.Title != nil {
		updateMap["title"] = *input.Title
	}
	if input.Content != nil {
		updateMap["content"] = *input.Content
	}

	return updateMap
}

type PostRespone struct {
	Id string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	PublishDate time.Time `json:"publish_date"`
}

type GetPostQuery struct {
	Search string `form:"search"`
	Sort string `form:"sort"`
	Order string `form:"order"`
	Page int `form:"page"`
	Limit int `form:"limit"`
	Title string `form:"title"`
	PublishDate string `form:"publish_date"`
	From string `form:"from"`
	To string `form:"to"`
}

var allowedOrder = map[string]bool{
	"ASC": true,
	"DESC": true,
}

func (rq *GetPostQuery) Validate() error {
	if rq.Page < 1 {
		rq.Page = 1
	}
	if rq.Limit < 1 || rq.Limit > 100 {
		rq.Limit = 10
	}
	/*
	if strings.ToLower(rq.Sort) != "publish_date" {
		return  errors.New("invalid sort field")
	} 
	*/
	if rq.Order != "" {
		if !allowedOrder[rq.Order] {
			return errors.New("invalid order value")
		}
	} else if rq.Sort != "" {
		rq.Order = "ASC"
	}

	if rq.From != "" {
		if _,err := time.Parse("2006-01-02", rq.From); err != nil {
			return errors.New("invalid from date format, expected YYYY-MM-DD")
		}
	}

	if rq.To	!= "" {
		if _,err := time.Parse("2006-01-02", rq.To); err != nil {
			return errors.New("invalid to date format, expected YYYY-MM-DD")
		}
	}

	return  nil
}

type GetPostByIdParams struct {
	ID string `uri:"id" binding:"required,uuid"`
}

func (param *GetPostByIdParams) Validate() error {
	if param.ID == "" {
		return errors.New("id not empty")
	}

	if _, err := uuid.Parse(param.ID); err != nil {
		return errors.New("id must be true format")
	}

	return nil
}

type CreatePostInput struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	UserID string `json:"user_id" binding:"required"`
}

func (input *CreatePostInput) Validate() error {
	if strings.TrimSpace(input.Title) == ""	{
		return errors.New("title not empty")
	}
	if len(strings.TrimSpace(input.Content)) < 10 {
		return errors.New("content at least 10 characters")
	}
	if _, err := uuid.Parse(input.UserID); err != nil {
		return errors.New("user id must be true format")
	}

	return nil
}

func (input *CreatePostInput) MapCreateInputToEntity() entity.Post {
	return entity.Post{
		Title: input.Title,
		Content: input.Content,
		UserId: input.UserID,
	}
}


type PostWithUserDTO struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	PublishDate time.Time `json:"publish_date"`
	UserID      string    `json:"user_id"`
	UserName    string    `json:"user_name"`
	UserEmail   string    `json:"user_email"`
}







/*
func (input UpdatePostInput) MapUpdateInputToEntity() map[string]interface{} {
	var updateMap = make(map[string]interface{})

	if input.Title != nil {
		updateMap["title"] = *input.Title
	}
	if input.Content != nil {
		updateMap["content"] = *input.Content
	}

	return updateMap
}*/