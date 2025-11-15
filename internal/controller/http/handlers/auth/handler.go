package auth

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/service/auth"
	"blog-api/internal/core/utils"
	jwt "blog-api/internal/pkg/auth"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service auth.AuthService
}

func NewAuthHandler(service auth.AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

func (ah *AuthHandler) Login(ctx *gin.Context) {
	var input dto.LoginInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := input.Validate(); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user ,accessToken, refreshToken ,expireIn ,err := ah.service.Login(ctx, input.Email, input.Password)

	if err	!= nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	

	respone := dto.LoginResponse{
		AccesToken: accessToken,
		RefreshToken: refreshToken,
		ExpireIn:   expireIn,
		UserId: user.Id,
		UserName: user.Name,
	}

	
	ctx.SetCookie("access_token", accessToken, int(jwt.AccessTokenTTL), "/", "", true, true)
	ctx.SetCookie("refresh_token", refreshToken, int(jwt.RefreshTokenTTL), "/", "", true, true)

	utils.ResponseSuccess(ctx, http.StatusOK, "login successful", respone)
}


func (ah *AuthHandler) RefreshToken(ctx *gin.Context) {
	 // Lấy refresh token từ cookie
    refresh, err := ctx.Cookie("refresh_token")
    if err != nil {
        ctx.JSON(401, gin.H{"error": "refresh token not found"})
        return
    }

	input := dto.RefreshTokenInput{RefreshToken: refresh}

	if err := input.Validate(); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

    // Gọi service để tạo access token mới
    accessToken, expireIn, err := ah.service.RefreshToken(input.RefreshToken)
    if err != nil {
        ctx.JSON(401, gin.H{"error": err.Error()})
        return
    }

	ctx.SetCookie("access_token", accessToken, int(jwt.AccessTokenTTL), "/", "", true, true)

	respone := dto.RefreshTokenRespone{
		AccesToken: accessToken,
		ExpireIn:   expireIn,
	}


	utils.ResponseSuccess(ctx, http.StatusOK, "success", respone)
}

