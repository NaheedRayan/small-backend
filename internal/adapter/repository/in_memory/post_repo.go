package inmemory

import (
	"context"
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
	now := time.Now()
	post.CreatedAt = now
	post.UpdatedAt = now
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

func (r *InMemoryPostRepository) GetAllPosts(ctx context.Context) ([]*domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var posts []*domain.Post
	for _, post := range r.posts {
		posts = append(posts, clonePost(post))
	}
	return posts, nil
}

func (r *InMemoryPostRepository) UpdatePost(ctx context.Context, post *domain.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, exists := r.posts[post.ID]
	if !exists {
		return domain.ErrNotFound
	}
	post.UpdatedAt = time.Now()
	r.posts[post.ID] = clonePost(post)
	return nil
}

func (r *InMemoryPostRepository) DeletePost(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, exists := r.posts[id]
	if !exists {
		return domain.ErrNotFound
	}
	delete(r.posts, id)
	return nil
}

func (r *InMemoryPostRepository) PublishPost(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	post, exists := r.posts[id]
	if !exists {
		return domain.ErrNotFound
	}
	post.Status = domain.PostStatusPublished
	now := time.Now()
	post.PublishedAt = &now
	post.UpdatedAt = now
	r.posts[id] = post
	return nil
}
