package app

import (
	"blog-api/internal/controller/http"
	"blog-api/internal/controller/http/handlers"
	"blog-api/internal/controller/http/handlers/post/route"
	"blog-api/internal/core/port"
	services "blog-api/internal/core/service"
	"blog-api/internal/infra/db"

	"github.com/gin-gonic/gin"
)

type Application struct {
	router *gin.Engine
}

func NewApplication() *Application {

	r := gin.Default()

	repos := port.NewRepository(db.DB)
	servicess := services.NewServices(repos)
	handlerss := handlers.NewHandler(servicess)
	postRouters := route.NewPostRoutes(handlerss.PostHandler)

	http.RegisterRoutes(r, postRouters)


	return &Application{
		router: r,
	}
}


func (a *Application) Run(addr string) error {
	return a.router.Run(addr)
}