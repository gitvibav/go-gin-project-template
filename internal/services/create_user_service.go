package services

import (
	usermodels "golearning/internal/models"

	"github.com/google/uuid"
)

func CreateUser(req usermodels.CreateUserRequest) (*usermodels.User, error) {
	return &usermodels.User{
		ID:    uuid.NewString(),
		Name:  req.Name,
		Email: req.Email,
	}, nil
}
