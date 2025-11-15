package dto

import (
	"blog-api/internal/core/entity"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type CreateUserInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Bio      string `json:"bio"`
}

func (input *CreateUserInput) Validate() error {
	if !strings.Contains(input.Email, "@") {
		return errors.New("email must be valid")
	}

	if (len(input.Password) < 6) {
		return errors.New("password at least 6 characters")
	}

	if (strings.TrimSpace(input.Name) == "") {
		return errors.New("name not empty")
	}

	return nil
}

func	(input *CreateUserInput) MapCreateInputToEntity() entity.User {
	return entity.User{
		Email: input.Email,
		Password: input.Password,
		Name: input.Name,
		Bio: input.Bio,	
	}
}

type GetUserPostsRequest struct {
	UserId string `json:"user_id" binding:"required"`
}

func(r *GetUserPostsRequest) Validate() error {
	if r.UserId == "" {
		return errors.New("invalid user")
	}

	if _, err := uuid.Parse(r.UserId); err != nil {
		return errors.New("id must be true format")
	}

	return nil
}

type UserDTO struct {
	Id    string `json:"user_id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func MapUserToDTO(user entity.User) *UserDTO {
	 dto := &UserDTO{
		Id: user.Id,
		Email: user.Email,
		Name: user.Name,
	}

	return dto
}


func MapPostsToDTO(posts []entity.Post) []PostDTO {
	result := make([]PostDTO, len(posts))
	for i, p := range posts {
		result[i] = PostDTO{
			Id:          p.Id,
			Title:       p.Title,
			Content:     p.Content,
			PublishDate: p.PublishDate.Format(time.RFC3339),
		}
	}
	return result
}