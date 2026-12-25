package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Like struct {
	ID        uuid.UUID
	PostID    uuid.UUID
	UserID    uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}

// interface for like repository
type LikeRepository interface {
	CreateLike(ctx context.Context, like *Like) error
	GetLikeByID(ctx context.Context, id uuid.UUID) (*Like, error)
	GetLikesByPostID(ctx context.Context, postID uuid.UUID) ([]*Like, error)
	DeleteLike(ctx context.Context, id uuid.UUID) error
	// CountByPostIDs returns totals for several posts in one query.
	CountByPostIDs(ctx context.Context, postIDs []uuid.UUID) (map[uuid.UUID]int, error)
}
