package utils

import "github.com/gin-gonic/gin"

func ResponseSuccess(ctx *gin.Context, status int, message string ,data any) {
	ctx.JSON(status, gin.H{
		"message": message,
		"data": data,
	})
}