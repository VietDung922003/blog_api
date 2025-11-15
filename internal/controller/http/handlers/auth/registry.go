package auth

import (
	"github.com/gin-gonic/gin"
)
type AuthRoutes struct {
	handler *AuthHandler
}

func NewAuthRoutes(handler *AuthHandler) *AuthRoutes {
	return &AuthRoutes{
		handler: handler,
	}
}


func (ar *AuthRoutes) Register(r *gin.RouterGroup) {
	auth := r.Group("/auth")
	{
		auth.POST("/login", ar.handler.Login)
		//auth.GET("/logout", ar.handler.Logout)
		auth.POST("/refresh", ar.handler.RefreshToken)
	}
}