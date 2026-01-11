package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/razedwell/go-base/internal/domain/user"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	u := &user.User{}
	err := r.db.QueryRowContext(ctx,
		"SELECT id, email, password, role FROM users WHERE email=$1",
		email,
	).Scan(&u.ID, &u.Email, &u.HashedPassword, &u.Role)

	if err == sql.ErrNoRows {
		return nil, errors.New("not found")
	}
	return u, err
}
