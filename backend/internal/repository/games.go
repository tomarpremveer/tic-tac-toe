package repository

import (
	"context"

	"github.com/premveer/tic-tac-toe/backend/internal/models"
)

type Games interface {
	List(ctx context.Context, userId string) ([]*models.Games, error)
	GetByID(ctx context.Context, id string) (*models.Games, error)
	Create(ctx context.Context, game *models.Games) error
}
