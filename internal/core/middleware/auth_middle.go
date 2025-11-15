package middleware

import (
	"blog-api/internal/pkg/auth"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var (
	jwtService auth.TokenService
)

func InitAuthMiddleWare(jwtservice auth.TokenService) {
	jwtService = jwtservice
}

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Ưu tiên cookie
		tokenString, err := ctx.Cookie("access_token")
		if err != nil || tokenString == "" {
			// Fallback sang Authorization header
			authHeader := ctx.GetHeader("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": "Authorization header or cookie missing",
				})
				return
			}
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}

		// ✅ Kiểm tra token hợp lệ
		_, _, err = jwtService.ParseToken(tokenString)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			return
		}

		// Không cần lưu gì vào context
		ctx.Next()
	}
}
