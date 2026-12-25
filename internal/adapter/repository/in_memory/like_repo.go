package inmemory

import (
	"context"
	"slices"
	"sync"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
)

// InMemoryLikeRepository stores likes by value.
type InMemoryLikeRepository struct {
	likes map[uuid.UUID]domain.Like
	mu    sync.RWMutex
}

func NewInMemoryLikeRepository() *InMemoryLikeRepository {
	return &InMemoryLikeRepository{likes: make(map[uuid.UUID]domain.Like)}
}

func (r *InMemoryLikeRepository) CreateLike(ctx context.Context, like *domain.Like) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, l := range r.likes {
		if l.PostID == like.PostID && l.UserID == like.UserID {
			return domain.ErrAlreadyExists
		}
	}
	r.likes[like.ID] = *like
	return nil
}

func (r *InMemoryLikeRepository) GetLikeByID(ctx context.Context, id uuid.UUID) (*domain.Like, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	like, ok := r.likes[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &like, nil
}

func (r *InMemoryLikeRepository) GetLikesByPostID(ctx context.Context, postID uuid.UUID) ([]*domain.Like, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []*domain.Like
	for _, l := range r.likes {
		if l.PostID == postID {
			out = append(out, &l)
		}
	}
	return out, nil
}

func (r *InMemoryLikeRepository) DeleteLike(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.likes[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.likes, id)
	return nil
}

func (r *InMemoryLikeRepository) CountByPostIDs(ctx context.Context, postIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	counts := make(map[uuid.UUID]int, len(postIDs))
	for _, item := range r.likes {
		if slices.Contains(postIDs, item.PostID) {
			counts[item.PostID]++
		}
	}
	return counts, nil
}
