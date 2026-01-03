package handlers

import (
	"golearning/internal/models"
	"golearning/internal/services"

	"github.com/gin-gonic/gin"
)

func GetUser(ctx *gin.Context) {
	id := ctx.Param("id")

	user := services.GetUserByID(id)

	ctx.JSON(200, models.APIResponse{
		Success: true,
		Data:    user,
	})
}
