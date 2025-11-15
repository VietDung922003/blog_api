package user

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"

	"github.com/gin-gonic/gin"
)

type UserService interface {
	GetAllUser()
	GetUserById()
	GetUserPosts(ctx *gin.Context, userId string) ([]dto.PostWithUserDTO, error)
	CreateUser(ctx *gin.Context, user entity.User) (entity.User, error)
	UpdateUser()
	DeleteUser()
}