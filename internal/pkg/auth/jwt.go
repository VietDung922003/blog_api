package auth

import (
	"blog-api/internal/core/entity"
	"blog-api/internal/core/utils"
	"errors"

	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
}

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

var jwtSecret = []byte(utils.GetEnv("JWT_SECRET", "JWT-Secret-Key-Cho-BLog-App-1234567890"))

const (
	AccessTokenTTL = time.Minute * 15
	RefreshTokenTTL = time.Hour * 7 * 24

)

func NewJWTService() TokenService {
	return &JWTService{}
}

func (js *JWTService) GenerateAccessToken(user entity.User) (string, error) {
	claims := &Claims{
		UserID: user.Id,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ID: uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenTTL)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

type RefreshToken struct {
	UserID string `json:"user_id"`
    jwt.RegisteredClaims
}

func (js *JWTService) GenerateRefreshToken(user entity.User) (string, error) {
	claims := &RefreshToken{
        UserID: user.Id,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(RefreshTokenTTL)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            ID:        uuid.NewString(),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}

func (js *JWTService) ParseToken(tokenstring string) (*jwt.Token,jwt.MapClaims,error) {
	token, err := jwt.Parse(tokenstring, func(t *jwt.Token) (any, error) {
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, nil, errors.New("Invalid toke")
	}

	return token, claims, nil
}


func (js *JWTService) ValidateRefreshToken(tokenStr string) (*RefreshToken, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &RefreshToken{}, func(t *jwt.Token) (any, error) {
        return jwtSecret, nil
    })
    if err != nil || !token.Valid {
        return nil, errors.New("invalid refresh token")
    }

    claims, ok := token.Claims.(*RefreshToken)
    if !ok {
        return nil, errors.New("invalid claims")
    }

    if claims.ExpiresAt.Time.Before(time.Now()) {
        return nil, errors.New("refresh token expired")
    }

    return claims, nil
}