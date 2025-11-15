package user

import (
	"github.com/gin-gonic/gin"
)
type UserRoutes struct {
	handler *UserHandler
}

func NewUserRoutes(handler *UserHandler) *UserRoutes {
	return &UserRoutes{
		handler: handler,
	}
}

func (ur *UserRoutes) Register(r *gin.RouterGroup) {
	users := r.Group("/users")
	{
		users.GET("", ur.handler.GetAllUser)
		users.GET("/:id", ur.handler.GetUserById)
		users.POST("", ur.handler.CreateUser)
		users.PATCH("/:id", ur.handler.UpdateUser)
		users.DELETE("/:id", ur.handler.DeleteUser)
	}
}