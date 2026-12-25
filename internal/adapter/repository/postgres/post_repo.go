package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const selectPosts = `SELECT id, title, content, author_id, status, published_at, created_at, updated_at, version FROM posts`

func scanPost(row pgx.Row) (*domain.Post, error) {
	var p domain.Post
	err := row.Scan(&p.ID, &p.Title, &p.Content, &p.AuthorId, &p.Status, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt, &p.Version)
	return &p, err
}

type PostRepository struct{ pool *pgxpool.Pool }

func NewPostRepository(pool *pgxpool.Pool) *PostRepository { return &PostRepository{pool} }

func (r *PostRepository) CreatePost(ctx context.Context, p *domain.Post) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO posts (id, title, content, author_id, status, published_at, created_at, updated_at, version)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		p.ID, p.Title, p.Content, p.AuthorId, p.Status, p.PublishedAt, p.CreatedAt, p.UpdatedAt, p.Version)
	return translate(err)
}

func (r *PostRepository) GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error) {
	return queryOne(ctx, r.pool, scanPost, selectPosts+` WHERE id = $1`, id)
}

// ListPublished pages by ID, which for UUIDv7 is creation order.
func (r *PostRepository) ListPublished(ctx context.Context, after uuid.UUID, limit int) ([]*domain.Post, error) {
	return queryAll(ctx, r.pool, scanPost,
		selectPosts+` WHERE status = 'published' AND id > $1 ORDER BY id LIMIT $2`, after, limit)
}

func (r *PostRepository) UpdatePost(ctx context.Context, p *domain.Post) error {
	now := time.Now()
	err := execOne(ctx, r.pool, `UPDATE posts SET title = $2, content = $3, status = $4, published_at = $5,
		updated_at = $6, version = version + 1 WHERE id = $1 AND version = $7`,
		p.ID, p.Title, p.Content, p.Status, p.PublishedAt, now, p.Version)
	if err != nil {
		return r.missReason(ctx, p.ID, err)
	}
	p.UpdatedAt = now
	p.Version++
	return nil
}

func (r *PostRepository) DeletePost(ctx context.Context, id uuid.UUID, version int) error {
	if err := execOne(ctx, r.pool, `DELETE FROM posts WHERE id = $1 AND version = $2`, id, version); err != nil {
		return r.missReason(ctx, id, err)
	}
	return nil
}

// missReason tells a stale version apart from a missing post.
func (r *PostRepository) missReason(ctx context.Context, id uuid.UUID, err error) error {
	if !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	if _, err := r.GetPostByID(ctx, id); err != nil {
		return err
	}
	return domain.ErrConflict
}
