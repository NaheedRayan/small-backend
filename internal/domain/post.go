package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// PostStatus represents the publication status of a post.
type PostStatus string

const (
	PostStatusDraft    PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
)

// ErrNotFound is returned when a requested entity does not exist.
var ErrNotFound = errors.New("not found")

type Post struct {
	ID          uuid.UUID
	Title       string
	Content     string
	AuthorId    uuid.UUID
	Status      PostStatus
	PublishedAt *time.Time
	Likes       int
	Comments    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// interface for post repo
type PostRepository interface {
	CreatePost(ctx context.Context, post *Post) error
	GetPostByID(ctx context.Context, id uuid.UUID) (*Post, error)
	GetAllPosts(ctx context.Context) ([]*Post, error)
	UpdatePost(ctx context.Context, post *Post) error
	DeletePost(ctx context.Context, id uuid.UUID) error
	PublishPost(ctx context.Context, id uuid.UUID) error
}
