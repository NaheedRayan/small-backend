package inmemory

import (
	"context"
	"maps"
	"sync"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
)

// InMemoryRefreshTokenRepository keys tokens by their hash.
type InMemoryRefreshTokenRepository struct {
	tokens map[string]domain.RefreshToken
	mu     sync.Mutex
}

func NewInMemoryRefreshTokenRepository() *InMemoryRefreshTokenRepository {
	return &InMemoryRefreshTokenRepository{tokens: make(map[string]domain.RefreshToken)}
}

func (r *InMemoryRefreshTokenRepository) Save(ctx context.Context, token *domain.RefreshToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tokens[token.Hash] = *token
	return nil
}

func (r *InMemoryRefreshTokenRepository) Rotate(ctx context.Context, oldHash string, next *domain.RefreshToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, ok := r.tokens[oldHash]
	if !ok || time.Now().After(old.ExpiresAt) {
		return domain.ErrInvalidToken
	}
	if old.Used {
		r.revokeFamily(old.FamilyID)
		return domain.ErrInvalidToken
	}
	old.Used = true
	r.tokens[oldHash] = old
	next.UserID, next.FamilyID = old.UserID, old.FamilyID
	r.tokens[next.Hash] = *next
	return nil
}

// revokeFamily expects mu to be held.
func (r *InMemoryRefreshTokenRepository) revokeFamily(familyID uuid.UUID) {
	maps.DeleteFunc(r.tokens, func(_ string, t domain.RefreshToken) bool { return t.FamilyID == familyID })
}

func (r *InMemoryRefreshTokenRepository) RevokeFamily(ctx context.Context, hash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if token, ok := r.tokens[hash]; ok {
		r.revokeFamily(token.FamilyID)
	}
	return nil
}

func (r *InMemoryRefreshTokenRepository) RevokeUser(ctx context.Context, userID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	maps.DeleteFunc(r.tokens, func(_ string, t domain.RefreshToken) bool { return t.UserID == userID })
	return nil
}
