package stores

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/premveer/tic-tac-toe/backend/internal/models"
)

type UserStore struct {
	db *pgxpool.Pool
}

func NewUserStore(db *pgxpool.Pool) *UserStore {
	return &UserStore{
		db:db,
	}
}

func (store *UserStore) Create(ctx context.Context,user models.Users) error{
	query := `INSERT INTO users (id, email, password) VALUES ($1, $2, $3)`;

	_,err := store.db.Exec(ctx, query, user.ID,user.Email, user.Password )

	if err != nil {
		return err
	}

	return nil
}

func (store *UserStore) FindByEmail(ctx context.Context, email string) (*models.Users, error){
	query := `Select id, email, password from users where email = $1`;

	row := store.db.QueryRow(ctx, query, email);
	var user models.Users
	err := row.Scan(&user.ID,&user.Email, &user.Password)
	
	if err != nil {
		return nil, err
	}
	return &user, nil
}
