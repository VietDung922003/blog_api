package postrepo

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"
	"context"
	"time"
)

type PostRepository interface {

	FindAll(search string, sort string, order string, limit int, offset int, from *time.Time, to *time.Time, publishDate *time.Time) ([]dto.PostWithUserDTO,int64 ,error)
	FindById(ctx context.Context, id string) (dto.PostWithUserDTO, error) 
	Create(ctx context.Context ,post entity.Post) (entity.Post, error)
	Update(ctx context.Context, id string, updateMap map[string]interface{}) (entity.Post, error)
	Delete(ctx context.Context,id string) error
}

