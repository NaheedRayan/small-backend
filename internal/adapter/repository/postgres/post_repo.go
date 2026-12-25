package postgres

import (
	"context"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const selectPosts = `SELECT id, title, content, author_id, status, published_at, created_at, updated_at FROM posts`

func scanPost(row pgx.Row) (*domain.Post, error) {
	var p domain.Post
	err := row.Scan(&p.ID, &p.Title, &p.Content, &p.AuthorId, &p.Status, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt)
	return &p, err
}

type PostRepository struct{ pool *pgxpool.Pool }

func NewPostRepository(pool *pgxpool.Pool) *PostRepository { return &PostRepository{pool} }

func (r *PostRepository) CreatePost(ctx context.Context, p *domain.Post) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO posts (id, title, content, author_id, status, published_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		p.ID, p.Title, p.Content, p.AuthorId, p.Status, p.PublishedAt, p.CreatedAt, p.UpdatedAt)
	return translate(err)
}

func (r *PostRepository) GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error) {
	return queryOne(ctx, r.pool, scanPost, selectPosts+` WHERE id = $1`, id)
}

// GetAllPosts returns posts in ID order, which for UUIDv7 is creation order.
func (r *PostRepository) GetAllPosts(ctx context.Context) ([]*domain.Post, error) {
	return queryAll(ctx, r.pool, scanPost, selectPosts+` ORDER BY id`)
}

func (r *PostRepository) UpdatePost(ctx context.Context, p *domain.Post) error {
	p.UpdatedAt = time.Now()
	return execOne(ctx, r.pool, `UPDATE posts SET title = $2, content = $3, status = $4, published_at = $5, updated_at = $6
		WHERE id = $1`, p.ID, p.Title, p.Content, p.Status, p.PublishedAt, p.UpdatedAt)
}

func (r *PostRepository) DeletePost(ctx context.Context, id uuid.UUID) error {
	return execOne(ctx, r.pool, `DELETE FROM posts WHERE id = $1`, id)
}

func (r *PostRepository) PublishPost(ctx context.Context, id uuid.UUID) error {
	return execOne(ctx, r.pool, `UPDATE posts SET status = $2, published_at = now(), updated_at = now() WHERE id = $1`,
		id, domain.PostStatusPublished)
}
