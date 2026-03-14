package stores

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/premveer/tic-tac-toe/backend/internal/models"
)

type GamesStore struct {
	db *pgxpool.Pool
}

func NewGamesStore(db *pgxpool.Pool) *GamesStore {
	return &GamesStore{
		db: db,
	}
}

func (gameStore *GamesStore) List(ctx context.Context, userID string) ([]*models.Games, error) {
	query := `
		SELECT id, player_x, player_y, status, winner, current_player, board, created_at, created_by 
		FROM games WHERE created_by = $1
	`
	rows, err := gameStore.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var games []*models.Games
	for rows.Next() {
		game := &models.Games{}
		var createdAt int64
		err := rows.Scan(
			&game.ID,
			&game.PlayerX,
			&game.PlayerY,
			&game.Status,
			&game.Winner,
			&game.CurrentPlayer,
			&game.Board,
			&createdAt,
			&game.CreatedBy,
		)
		if err != nil {
			return nil, err
		}
		game.CreatedAt = time.Unix(createdAt, 0)
		games = append(games, game)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return games, nil
}


func (gameStore *GamesStore) GetByID(ctx context.Context, ID string) (*models.Games, error) {
	query := `
		SELECT id, player_x, player_y, status, winner, current_player, board, created_at, created_by 
		FROM games WHERE id = $1
	`
	var game models.Games
	row := gameStore.db.QueryRow(ctx, query,ID)
	var createdAt int64
	err := row.Scan(
			&game.ID,
			&game.PlayerX,
			&game.PlayerY,
			&game.Status,
			&game.Winner,
			&game.CurrentPlayer,
			&game.Board,
			&createdAt,
			&game.CreatedBy,
		)
		if err != nil {
			return nil, err
		}
		game.CreatedAt = time.Unix(createdAt, 0)
	return &game, nil
}

func (gameStore *GamesStore) Create(ctx context.Context, game *models.Games) error {
	query := `
		INSERT INTO games (id, player_x, player_y, winner, status, current_player, board, created_at, created_by) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := gameStore.db.Exec(ctx, query,
		game.ID,
		game.PlayerX,
		game.PlayerY,
		game.Winner,
		int(game.Status),
		game.CurrentPlayer,
		game.Board,
		game.CreatedAt.Unix(),
		game.CreatedBy,
	)

	if err != nil {
		return err
	}

	return nil
}
