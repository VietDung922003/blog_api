package services

import (
	"blog-api/internal/core/port"
	"blog-api/internal/core/service/post"
)

type Services struct {
	PostService post.PostService
	
}

func NewServices(repos port.Repository ) Services {
	return Services{
		PostService: post.NewPostService(repos.PostRepository),
	}
}