package services

import (
	"blog-api/internal/core/port"
	authservice "blog-api/internal/core/service/auth"
	"blog-api/internal/core/service/post"
	"blog-api/internal/core/service/user"
	"blog-api/internal/pkg/auth"
)

type Services struct {
	PostService post.PostService
	UserService user.UserService
	AuthService	authservice.AuthService
	TokenService auth.TokenService
}

func NewServices(repos port.Repository, token auth.TokenService ) Services {
	return Services{
		PostService: post.NewPostService(repos.PostRepository),
		UserService: user.NewUserService(repos.UserRepository),
		AuthService: authservice.NewAuthService(repos.UserRepository, token),
	}
}