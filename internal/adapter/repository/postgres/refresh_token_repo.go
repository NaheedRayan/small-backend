package postgres

import (
	"context"
	"errors"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepository struct{ pool *pgxpool.Pool }

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool}
}

// Save starts a new login and clears that user's expired ones.
func (r *RefreshTokenRepository) Save(ctx context.Context, t *domain.RefreshToken) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND expires_at < now()`, t.UserID); err != nil {
		return err
	}
	_, err := r.pool.Exec(ctx, `INSERT INTO sessions (family_id, user_id, current, expires_at) VALUES ($1, $2, $3, $4)`,
		t.FamilyID, t.UserID, t.Hash, t.ExpiresAt)
	return translate(err)
}

// Rotate is a single UPDATE, so only one caller can spend a token.
func (r *RefreshTokenRepository) Rotate(ctx context.Context, oldHash string, next *domain.RefreshToken) error {
	err := r.pool.QueryRow(ctx, `UPDATE sessions SET current = $2, expires_at = $3, used = array_append(used, $1)
		WHERE current = $1 AND expires_at > now() RETURNING user_id, family_id`,
		oldHash, next.Hash, next.ExpiresAt).Scan(&next.UserID, &next.FamilyID)
	if errors.Is(err, pgx.ErrNoRows) {
		// A spent token being replayed ends that login.
		if _, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE $1 = ANY(used)`, oldHash); err != nil {
			return err
		}
		return domain.ErrInvalidToken
	}
	return err
}

func (r *RefreshTokenRepository) RevokeFamily(ctx context.Context, hash string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE current = $1 OR $1 = ANY(used)`, hash)
	return err
}

func (r *RefreshTokenRepository) RevokeUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return err
}
