package middleware

import (
	"golearning/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(ctx *gin.Context) {
	token := ctx.GetHeader("x-api-key")

	if token == "" {
		ctx.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "API KEY not found",
		})
		ctx.Abort()
		return
	}

	ctx.Next()
}
