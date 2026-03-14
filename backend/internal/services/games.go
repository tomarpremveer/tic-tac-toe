package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/premveer/tic-tac-toe/backend/internal/models"
	"github.com/premveer/tic-tac-toe/backend/internal/stores"
)

type GamesService struct {
	gameStore *stores.GamesStore
}

func NewGameService(store *stores.GamesStore) *GamesService {
	return &GamesService{
		gameStore: store,
	}
}

func (gs *GamesService) List(ctx context.Context, userID string) ([]*models.Games, error) {
	return gs.gameStore.List(ctx, userID)
}

func (gs *GamesService) GetGameByID(ctx context.Context, ID string) (*models.Games, error) {
	game, err := gs.gameStore.GetByID(ctx, ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("game with ID %s not found", ID)
		}
		return nil, err
	}
	return game, nil
}

func (gs *GamesService) Create(ctx context.Context, ID string) (*models.Games, error) {
	gameID := uuid.New().String()

	initialBoard := make([]string, 9)

	game := models.Games{
		ID:            gameID,
		PlayerX:       ID,
		PlayerY:       "",
		Status:        models.WAITING,
		Winner:        "",
		CurrentPlayer: ID,
		Board:         initialBoard,
		CreatedAt:     time.Now(),
		CreatedBy:     ID,
	}

	err := gs.gameStore.Create(ctx, &game)
	if err != nil {
		return nil, err
	}
	return &game, nil
}
