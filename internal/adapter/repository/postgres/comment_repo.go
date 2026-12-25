package postgres

import (
	"context"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const selectComments = `SELECT id, post_id, user_id, content, created_at, updated_at FROM comments`

func scanComment(row pgx.Row) (*domain.Comment, error) {
	var c domain.Comment
	err := row.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt, &c.UpdatedAt)
	return &c, err
}

type CommentRepository struct{ pool *pgxpool.Pool }

func NewCommentRepository(pool *pgxpool.Pool) *CommentRepository { return &CommentRepository{pool} }

func (r *CommentRepository) CreateComment(ctx context.Context, c *domain.Comment) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO comments (id, post_id, user_id, content, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, c.ID, c.PostID, c.UserID, c.Content, c.CreatedAt, c.UpdatedAt)
	return translate(err)
}

func (r *CommentRepository) GetCommentByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
	return queryOne(ctx, r.pool, scanComment, selectComments+` WHERE id = $1`, id)
}

func (r *CommentRepository) GetCommentsByPostID(ctx context.Context, postID uuid.UUID) ([]*domain.Comment, error) {
	return queryAll(ctx, r.pool, scanComment, selectComments+` WHERE post_id = $1 ORDER BY id`, postID)
}

func (r *CommentRepository) DeleteComment(ctx context.Context, id uuid.UUID) error {
	return execOne(ctx, r.pool, `DELETE FROM comments WHERE id = $1`, id)
}

func (r *CommentRepository) CountByPostIDs(ctx context.Context, postIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	return countByPost(ctx, r.pool, `SELECT post_id, count(*) FROM comments WHERE post_id = ANY($1) GROUP BY post_id`, postIDs)
}
