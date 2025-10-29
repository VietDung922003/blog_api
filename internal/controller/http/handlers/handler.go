package handlers

import (
	"blog-api/internal/controller/http/handlers/post"
	services "blog-api/internal/core/service"
)

type Handler struct {
	PostHandler *post.PostHandler
}

func NewHandler(service services.Services) Handler{
	return Handler{
		PostHandler: post.NewPostHandler(service.PostService),
	}
} 