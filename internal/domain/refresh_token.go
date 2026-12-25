package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrInvalidToken is returned for unknown, expired, used or revoked tokens.
var ErrInvalidToken = errors.New("invalid or expired token")

// RefreshToken stores only the hash of the token given to the client.
// Tokens rotated from the same login share a FamilyID.
type RefreshToken struct {
	Hash      string
	UserID    uuid.UUID
	FamilyID  uuid.UUID
	ExpiresAt time.Time
	Used      bool
}

type RefreshTokenRepository interface {
	Save(ctx context.Context, token *RefreshToken) error
	// Rotate atomically uses up oldHash and saves next in the same family,
	// filling in next.UserID and next.FamilyID. Reusing a token revokes the family.
	Rotate(ctx context.Context, oldHash string, next *RefreshToken) error
	// RevokeFamily removes the login that hash belongs to.
	RevokeFamily(ctx context.Context, hash string) error
	RevokeUser(ctx context.Context, userID uuid.UUID) error
}
