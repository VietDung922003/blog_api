package userrepo

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"
	"context"
)

type UserRepository interface {
	FindAll()
	FindById()
	FindPostsOfUser(ctx context.Context, id string) ([]dto.PostWithUserDTO, error)
	Create(ctx context.Context, post entity.User) (entity.User, error)
	Update()
	Delete()
	FindByEmail(ctx context.Context, email string) (entity.User, error)
}
