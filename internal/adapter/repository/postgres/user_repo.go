package postgres

import (
	"context"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const selectUsers = `SELECT id, username, email, password_hash, created_at, updated_at FROM users`

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.CreatedAt, &u.UpdatedAt)
	return &u, err
}

type UserRepository struct{ pool *pgxpool.Pool }

func NewUserRepository(pool *pgxpool.Pool) *UserRepository { return &UserRepository{pool} }

func (r *UserRepository) CreateUser(ctx context.Context, u *domain.User) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO users (id, username, email, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, u.ID, u.Username, u.Email, u.Password, u.CreatedAt, u.UpdatedAt)
	return translate(err)
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return queryOne(ctx, r.pool, scanUser, selectUsers+` WHERE id = $1`, id)
}

func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {
	return queryOne(ctx, r.pool, scanUser, selectUsers+` WHERE lower(username) = lower($1)`, username)
}

func (r *UserRepository) UpdateUser(ctx context.Context, u *domain.User) error {
	return execOne(ctx, r.pool, `UPDATE users SET username = $2, email = $3, password_hash = $4, updated_at = $5
		WHERE id = $1`, u.ID, u.Username, u.Email, u.Password, u.UpdatedAt)
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return execOne(ctx, r.pool, `DELETE FROM users WHERE id = $1`, id)
}
