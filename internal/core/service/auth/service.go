package auth

import (
	"blog-api/internal/core/entity"
	userrepo "blog-api/internal/core/repository/user"
	"blog-api/internal/core/utils"
	"blog-api/internal/pkg/auth"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	userRepo userrepo.UserRepository
	tokenService auth.TokenService
}

func NewAuthService(repo userrepo.UserRepository, tokenService auth.TokenService) *authService {
	return &authService{
		userRepo: repo,
		tokenService: tokenService,
	}
}

func (as *authService) Login(ctx *gin.Context, email, password string) ( entity.User,string, string ,int ,error)  {
	context := ctx.Request.Context()

	user, err := as.userRepo.FindByEmail(context, email)
	if err != nil {
		ctx.Error(err)
		return entity.User{},"", "",0 ,err
	}



	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return entity.User{},"", "",0 ,err
	}

	accessToken, err := as.tokenService.GenerateAccessToken(user)

	if err != nil {
	 return entity.User{},"", "", 0,	utils.WrapError(err, "Unable to create access token")
	}

	refreshToken, err := as.tokenService.GenerateRefreshToken(user)

	if err != nil {
		return entity.User{},"", "", 0, utils.WrapError(err, "Unable to create access token")
	}



	return user,accessToken, refreshToken, int(auth.AccessTokenTTL.Seconds()) ,nil
}


func (as *authService) Logout(ctx *gin.Context, refreshToken string) error {

	authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" || strings.HasPrefix(authHeader, "Bearer ") {
			return errors.New("Mising Authorezation header")
		}

		accessToken := strings.TrimPrefix(authHeader, "Bearer ")
		
		_, claims, err := as.tokenService.ParseToken(accessToken)
		if err != nil {
			return errors.New("Invalid Access Token")
		}
	
		if _, ok := claims["UserID"].(string); ok {
			//key := "blacklist" + jti
		}
	return nil
}



func (as *authService) RefreshToken(token string) (string ,int ,error) {
  // 1. Validate refresh token
    claims, err := as.tokenService.ValidateRefreshToken(token)
    if err != nil {
        return "", 0, err
    }

    // 2. Lấy thông tin user
    user := entity.User{Id: claims.UserID} // nếu cần thêm info, query DB

    // 3. Tạo access token mới
    accessToken, err := as.tokenService.GenerateAccessToken(user)
    if err != nil {
        return "", 0, err
    }

    return accessToken, int(auth.AccessTokenTTL), nil
}
