package dto

import "blog-api/internal/core/entity"

type PostDTO struct {
	Id string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
}

type CreatePostInput struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type UpdatePostInput struct {
	Title *string `json:"title,omitempty"`
	Content *string `json:"content,omitempty"`
}

type PostRespone struct {
	Id string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
}

func (input *CreatePostInput) MapCreateInputToEntity() entity.Post {
	return entity.Post{
		Title: input.Title,
		Content: input.Content,
	}
}



func MapPostToDTO(post entity.Post) *PostDTO {
	dto := &PostDTO{
		Id: post.Id,
		Title: post.Title,
		Content: post.Content,
	}

	return dto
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