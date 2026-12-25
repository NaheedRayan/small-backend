package inmemory

import (
	"context"
	"strings"
	"sync"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
)

// InMemoryUserRepository stores users by value, so callers only ever get copies.
type InMemoryUserRepository struct {
	users map[uuid.UUID]domain.User
	mu    sync.RWMutex
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{users: make(map[uuid.UUID]domain.User)}
}

// taken reports whether another user has this username or email. Hold mu first.
func (r *InMemoryUserRepository) taken(user *domain.User) bool {
	for id, u := range r.users {
		if id != user.ID && (strings.EqualFold(u.Username, user.Username) || strings.EqualFold(u.Email, user.Email)) {
			return true
		}
	}
	return false
}

func (r *InMemoryUserRepository) CreateUser(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.taken(user) {
		return domain.ErrAlreadyExists
	}
	r.users[user.ID] = *user
	return nil
}

func (r *InMemoryUserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &user, nil
}

func (r *InMemoryUserRepository) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if strings.EqualFold(user.Username, username) {
			return &user, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *InMemoryUserRepository) UpdateUser(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[user.ID]; !ok {
		return domain.ErrNotFound
	}
	if r.taken(user) {
		return domain.ErrAlreadyExists
	}
	r.users[user.ID] = *user
	return nil
}

func (r *InMemoryUserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.users, id)
	return nil
}
