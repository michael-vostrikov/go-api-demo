package postgres

import (
	"context"

	"go-demo/internal/domain"
)

type UserRepository struct {
	db *DB
}

func NewUserRepository(db *DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (domain.User, error) {
	var user domain.User

	err := r.db.conn(ctx).
		QueryRow(ctx, `select id, username, password from app_user where username = $1`, username).
		Scan(&user.ID, &user.Username, &user.PasswordHash)
	if err != nil {
		return domain.User{}, wrapErr("get user", err)
	}

	return user, nil
}
