package post

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"

	"github.com/gin-gonic/gin"
)

type PostService interface {
	GetAllPosts(search, sort, order string, limit, page int, fromStr, toStr, publishDateStr string) ([]dto.PostWithUserDTO, int64, int, error)
	GetPostsById(ctx *gin.Context, id string) (dto.PostWithUserDTO, error)
	CreatePost(ctx *gin.Context, post entity.Post) (entity.Post, error)
	UpdatePost(ctx *gin.Context, input dto.UpdatePostRequest) (entity.Post, error)
	DeletePost(ctx * gin.Context, id string) (error)
}