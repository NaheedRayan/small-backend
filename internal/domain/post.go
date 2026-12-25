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
	PostStatusDraft     PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
)

// ErrNotFound is returned when a requested entity does not exist.
var ErrNotFound = errors.New("not found")

// ErrConflict is returned when an entity changed since it was read.
var ErrConflict = errors.New("post was changed by another request, reload and retry")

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
	// Version goes up on every save and guards against stale writes.
	Version int
}

// PostRepository stores posts.
type PostRepository interface {
	CreatePost(ctx context.Context, post *Post) error
	GetPostByID(ctx context.Context, id uuid.UUID) (*Post, error)
	// ListPublished returns up to limit published posts with an ID after the
	// given one, oldest first. Pass uuid.Nil to start from the beginning.
	ListPublished(ctx context.Context, after uuid.UUID, limit int) ([]*Post, error)
	// UpdatePost saves only if the stored version still equals post.Version,
	// and then increments post.Version. Otherwise it returns ErrConflict.
	UpdatePost(ctx context.Context, post *Post) error
	// DeletePost deletes only if the stored version still equals version.
	DeletePost(ctx context.Context, id uuid.UUID, version int) error
}
