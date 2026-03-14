package repository

import (
	"context"

	"github.com/premveer/tic-tac-toe/backend/internal/models"
)

type Users interface {
	Create(ctx context.Context, user models.Users)  error
	FindByEmail(ctx context.Context, email string) (*models.Users, error)
}
