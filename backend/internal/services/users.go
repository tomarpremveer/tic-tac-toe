package services

import (
	"context"
	"errors"

	"github.com/premveer/tic-tac-toe/backend/internal/models"
	"github.com/premveer/tic-tac-toe/backend/internal/stores"
)

type UserService struct {
	userStore *stores.UserStore
}

var ErrInvalidInput = errors.New("Invalid create user input")

func validateUser (user models.Users) error {
	if(user.Email == "" || user.Password == "") { return ErrInvalidInput }
	return nil
}

func (service *UserService) Create(ctx context.Context, user models.Users) error{
	if err := validateUser(user); err != nil {
		return err;
	}

	err := service.userStore.Create(ctx, user);

	if err != nil {
		return err
	}

	return nil
}