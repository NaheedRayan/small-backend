package postgres

import (
	"context"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const selectLikes = `SELECT id, post_id, user_id, created_at, updated_at FROM likes`

func scanLike(row pgx.Row) (*domain.Like, error) {
	var l domain.Like
	err := row.Scan(&l.ID, &l.PostID, &l.UserID, &l.CreatedAt, &l.UpdatedAt)
	return &l, err
}

type LikeRepository struct{ pool *pgxpool.Pool }

func NewLikeRepository(pool *pgxpool.Pool) *LikeRepository { return &LikeRepository{pool} }

// CreateLike relies on the unique (post_id, user_id) constraint.
func (r *LikeRepository) CreateLike(ctx context.Context, l *domain.Like) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO likes (id, post_id, user_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)`, l.ID, l.PostID, l.UserID, l.CreatedAt, l.UpdatedAt)
	return translate(err)
}

func (r *LikeRepository) GetLikeByID(ctx context.Context, id uuid.UUID) (*domain.Like, error) {
	return queryOne(ctx, r.pool, scanLike, selectLikes+` WHERE id = $1`, id)
}

func (r *LikeRepository) GetLikesByPostID(ctx context.Context, postID uuid.UUID) ([]*domain.Like, error) {
	return queryAll(ctx, r.pool, scanLike, selectLikes+` WHERE post_id = $1 ORDER BY id`, postID)
}

func (r *LikeRepository) DeleteLike(ctx context.Context, id uuid.UUID) error {
	return execOne(ctx, r.pool, `DELETE FROM likes WHERE id = $1`, id)
}

func (r *LikeRepository) CountByPostIDs(ctx context.Context, postIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	return countByPost(ctx, r.pool, `SELECT post_id, count(*) FROM likes WHERE post_id = ANY($1) GROUP BY post_id`, postIDs)
}
