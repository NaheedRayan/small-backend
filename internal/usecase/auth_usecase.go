package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 7 * 24 * time.Hour
)

var ErrInvalidCredentials = errors.New("invalid username or password")

// dummyHash is compared for unknown users so both failures take similar time.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// AuthUseCase handles login, token refresh and logout.
type AuthUseCase struct {
	users  domain.UserRepository
	tokens domain.RefreshTokenRepository
	secret []byte
}

func NewAuthUseCase(users domain.UserRepository, tokens domain.RefreshTokenRepository, secret []byte) *AuthUseCase {
	return &AuthUseCase{users: users, tokens: tokens, secret: secret}
}

func (uc *AuthUseCase) Login(ctx context.Context, username, password string) (*TokenPair, error) {
	user, err := uc.users.GetUserByUsername(ctx, username)
	if errors.Is(err, domain.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}
	refresh, record := newRefreshToken()
	record.UserID = user.ID
	if record.FamilyID, err = uuid.NewV7(); err != nil {
		return nil, err
	}
	if err := uc.tokens.Save(ctx, record); err != nil {
		return nil, err
	}
	return uc.pair(user.ID, refresh)
}

// Refresh exchanges a refresh token for a new pair. Each token works once.
func (uc *AuthUseCase) Refresh(ctx context.Context, refresh string) (*TokenPair, error) {
	next, record := newRefreshToken()
	if err := uc.tokens.Rotate(ctx, hashToken(refresh), record); err != nil {
		return nil, err
	}
	return uc.pair(record.UserID, next)
}

func (uc *AuthUseCase) Logout(ctx context.Context, refresh string) error {
	return uc.tokens.RevokeFamily(ctx, hashToken(refresh))
}

// RevokeUser ends every login a user has.
func (uc *AuthUseCase) RevokeUser(ctx context.Context, userID uuid.UUID) error {
	return uc.tokens.RevokeUser(ctx, userID)
}

// Authenticate returns the user an access token belongs to.
func (uc *AuthUseCase) Authenticate(ctx context.Context, access string) (uuid.UUID, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(access, &claims,
		func(*jwt.Token) (any, error) { return uc.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired())
	if err != nil {
		return uuid.Nil, domain.ErrInvalidToken
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, domain.ErrInvalidToken
	}
	if _, err := uc.users.GetUserByID(ctx, id); err != nil {
		return uuid.Nil, domain.ErrInvalidToken
	}
	return id, nil
}

func (uc *AuthUseCase) pair(userID uuid.UUID, refresh string) (*TokenPair, error) {
	now := time.Now()
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
	}).SignedString(uc.secret)
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func newRefreshToken() (string, *domain.RefreshToken) {
	b := make([]byte, 32)
	rand.Read(b) // never returns an error
	token := base64.RawURLEncoding.EncodeToString(b)
	return token, &domain.RefreshToken{Hash: hashToken(token), ExpiresAt: time.Now().Add(RefreshTokenTTL)}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
