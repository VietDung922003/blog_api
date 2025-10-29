package post

import (
	"blog-api/internal/core/entity"

	"github.com/gin-gonic/gin"
)

type PostService interface {
	GetAllPosts()
	GetPostsById(ctx *gin.Context, id string) (entity.Post, error)
	CreatePost(ctx *gin.Context, post entity.Post) (entity.Post, error)
	UpdatePost(ctx *gin.Context, id string, updateMap map[string]interface{}) (entity.Post, error)
	DeletePost(ctx * gin.Context, id string) (error)
}