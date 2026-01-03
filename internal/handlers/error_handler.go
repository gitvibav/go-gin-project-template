package handlers

import (
	"golearning/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch err {
	case models.ErrUserNotFound:
		ctx.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error: err.Error(),
		})
	case models.ErrEmailExists:
		ctx.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error: err.Error(),
		})
	default:
		ctx.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error: "Internal server error",
		})
	}
}
