package app

import (
	"blog-api/internal/controller/http"
	"blog-api/internal/controller/http/handlers"
	routeauth "blog-api/internal/controller/http/handlers/auth"
	routepost "blog-api/internal/controller/http/handlers/post"
	routeuser "blog-api/internal/controller/http/handlers/user"
	"blog-api/internal/core/port"
	services "blog-api/internal/core/service"
	"blog-api/internal/infra/db"
	"blog-api/internal/pkg/auth"

	"github.com/gin-gonic/gin"
)

type Application struct {
	router *gin.Engine
}

func NewApplication() *Application {

	r := gin.Default()

	repos := port.NewRepository(db.DB)
	token := auth.NewJWTService()
	servicess := services.NewServices(repos, token)
	handlerss := handlers.NewHandler(servicess)
	postRouters := routepost.NewPostRoutes(handlerss.PostHandler)
	userRouters := routeuser.NewUserRoutes(handlerss.UserHandler)
	authRouters := routeauth.NewAuthRoutes(handlerss.AuthHandler)


	http.RegisterRoutes(r,token ,postRouters, userRouters, authRouters)


	return &Application{
		router: r,
	}
}


func (a *Application) Run(addr string) error {
	return a.router.Run(addr)
}