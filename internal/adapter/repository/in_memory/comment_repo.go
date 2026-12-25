package inmemory

import (
	"context"
	"slices"
	"sync"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
)

// InMemoryCommentRepository keeps comments in creation order.
type InMemoryCommentRepository struct {
	comments []domain.Comment
	mu       sync.RWMutex
}

func NewInMemoryCommentRepository() *InMemoryCommentRepository {
	return &InMemoryCommentRepository{}
}

func (r *InMemoryCommentRepository) CreateComment(ctx context.Context, comment *domain.Comment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.comments = append(r.comments, *comment)
	return nil
}

func (r *InMemoryCommentRepository) GetCommentByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.comments {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *InMemoryCommentRepository) GetCommentsByPostID(ctx context.Context, postID uuid.UUID) ([]*domain.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []*domain.Comment
	for _, c := range r.comments {
		if c.PostID == postID {
			out = append(out, &c)
		}
	}
	return out, nil
}

func (r *InMemoryCommentRepository) DeleteComment(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.comments, func(c domain.Comment) bool { return c.ID == id })
	if i < 0 {
		return domain.ErrNotFound
	}
	r.comments = slices.Delete(r.comments, i, i+1)
	return nil
}

func (r *InMemoryCommentRepository) CountByPostIDs(ctx context.Context, postIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	counts := make(map[uuid.UUID]int, len(postIDs))
	for _, item := range r.comments {
		if slices.Contains(postIDs, item.PostID) {
			counts[item.PostID]++
		}
	}
	return counts, nil
}
