package http

import (
	"blog-api/internal/controller/http/handlers/auth"
	"blog-api/internal/core/middleware"
	token "blog-api/internal/pkg/auth"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Route interface {
	Register(r *gin.RouterGroup)
}

func RegisterRoutes(r *gin.Engine, authService token.TokenService ,routes ...Route) {
	r.Use(
		cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	api := r.Group("api/v1")

	middleware.InitAuthMiddleWare(authService)

	protected := api.Group("")
	protected.Use(
		middleware.AuthMiddleware(),
	)

	for _, route := range routes {
		switch route.(type) {
		case *auth.AuthRoutes: 
			route.Register(api)
		default:
			route.Register(protected)
		}
	}
} 