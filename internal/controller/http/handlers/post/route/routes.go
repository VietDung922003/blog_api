package route

import (
	"blog-api/internal/controller/http/handlers/post"

	"github.com/gin-gonic/gin"
)
type PostRoutes struct {
	handler *post.PostHandler
}

func NewPostRoutes(handler *post.PostHandler) *PostRoutes {
	return &PostRoutes{
		handler: handler,
	}
}


func (pr *PostRoutes) Register(r *gin.RouterGroup) {
	posts := r.Group("/posts")
	{
		posts.GET("/:id", pr.handler.GetPostById)
		posts.POST("", pr.handler.CreatePost)
		posts.PATCH("/:id", pr.handler.UpdatePost)
	}
}