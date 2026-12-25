package inmemory

import (
	"bytes"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
)

// InMemory implementation of the post repository
type InMemoryPostRepository struct {
	posts map[uuid.UUID]*domain.Post
	mu    sync.RWMutex
}

func NewInMemoryPostRepository() *InMemoryPostRepository {
	return &InMemoryPostRepository{
		posts: make(map[uuid.UUID]*domain.Post),
	}
}

// clonePost copies a post so callers never share memory with the stored one.
func clonePost(p *domain.Post) *domain.Post {
	c := *p
	if p.PublishedAt != nil {
		publishedAt := *p.PublishedAt
		c.PublishedAt = &publishedAt
	}
	return &c
}

func (r *InMemoryPostRepository) CreatePost(ctx context.Context, post *domain.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.posts[post.ID] = clonePost(post)
	return nil
}

func (r *InMemoryPostRepository) GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	post, exists := r.posts[id]
	if !exists {
		return nil, domain.ErrNotFound
	}
	return clonePost(post), nil
}

func (r *InMemoryPostRepository) ListPublished(ctx context.Context, after uuid.UUID, limit int) ([]*domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var posts []*domain.Post
	for id, post := range r.posts {
		if post.Status == domain.PostStatusPublished && bytes.Compare(id[:], after[:]) > 0 {
			posts = append(posts, clonePost(post))
		}
	}
	slices.SortFunc(posts, func(a, b *domain.Post) int { return bytes.Compare(a.ID[:], b.ID[:]) })
	return posts[:min(limit, len(posts))], nil
}

func (r *InMemoryPostRepository) UpdatePost(ctx context.Context, post *domain.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, exists := r.posts[post.ID]
	if !exists {
		return domain.ErrNotFound
	}
	if stored.Version != post.Version {
		return domain.ErrConflict
	}
	post.Version++
	post.UpdatedAt = time.Now()
	r.posts[post.ID] = clonePost(post)
	return nil
}

func (r *InMemoryPostRepository) DeletePost(ctx context.Context, id uuid.UUID, version int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, exists := r.posts[id]
	if !exists {
		return domain.ErrNotFound
	}
	if stored.Version != version {
		return domain.ErrConflict
	}
	delete(r.posts, id)
	return nil
}
