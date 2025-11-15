package auth

import (
	"blog-api/internal/core/entity"

	"github.com/gin-gonic/gin"
)

type AuthService interface {
	Login(ctx *gin.Context, email, password string) (entity.User,string, string ,int ,error)
	//Logout(ctx *gin.Context, refreshToken string) error
	RefreshToken(token string) (string ,int ,error)
}