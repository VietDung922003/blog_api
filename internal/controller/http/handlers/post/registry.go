package post

import (
	"github.com/gin-gonic/gin"
)
type PostRoutes struct {
	handler *PostHandler
}

func NewPostRoutes(handler *PostHandler) *PostRoutes {
	return &PostRoutes{
		handler: handler,
	}
}


func (pr *PostRoutes) Register(r *gin.RouterGroup) {
	posts := r.Group("/posts")
	{
		posts.GET("", pr.handler.GetAllPost)
		posts.GET("/:id", pr.handler.GetPostById)
		posts.POST("", pr.handler.CreatePost)
		posts.PATCH("/:id", pr.handler.UpdatePost)
		posts.DELETE("/:id", pr.handler.DeletePost)
	}
}