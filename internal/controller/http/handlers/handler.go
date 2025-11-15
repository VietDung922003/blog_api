package handlers

import (
	"blog-api/internal/controller/http/handlers/auth"
	"blog-api/internal/controller/http/handlers/post"
	"blog-api/internal/controller/http/handlers/user"
	services "blog-api/internal/core/service"
)

type Handler struct {
	PostHandler *post.PostHandler
	UserHandler *user.UserHandler
	AuthHandler *auth.AuthHandler
}

func NewHandler(service services.Services) Handler{
	return Handler{
		PostHandler: post.NewPostHandler(service.PostService),
		UserHandler: user.NewUserHandler(service.UserService),
		AuthHandler: auth.NewAuthHandler(service.AuthService),
	}
} 