package handlers

import (
	"golearning/internal/models"
	usermodels "golearning/internal/models"
	"golearning/internal/services"

	"github.com/gin-gonic/gin"
)

func CreateUser(ctx *gin.Context) {
	var req usermodels.CreateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		HandleError(ctx, models.ErrInvalidRequest)
		return
	}

	user, err := services.CreateUser(req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(201, models.APIResponse{
		Success: true,
		Data:    user,
	})
}
