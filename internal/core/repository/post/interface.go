package postrepo

import (
	"blog-api/internal/core/entity"
	"context"
)

type PostRepository interface {

	FindAll() ([]entity.Post, error)
	FindById(ctx context.Context, id string) (entity.Post, error) 
	Create(ctx context.Context ,post entity.Post) (entity.Post, error)
	Update(ctx context.Context, id string, updateMap map[string]interface{}) (entity.Post, error)
	Delete(ctx context.Context,id string) error
}

