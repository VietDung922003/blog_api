package auth

import (
	"blog-api/internal/core/entity"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService interface {
	GenerateAccessToken(user entity.User) (string, error)
	GenerateRefreshToken(user entity.User) (string, error)
	ParseToken(tokenstring string) (*jwt.Token,jwt.MapClaims,error)
	ValidateRefreshToken(tokenStr string) (*RefreshToken, error)
}