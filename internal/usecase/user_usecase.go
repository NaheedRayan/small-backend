package usecase

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUsernameRequired = errors.New("username is required")
	ErrInvalidEmail     = errors.New("invalid email")
	ErrPasswordLength   = errors.New("password must be 8 to 72 bytes")
)

// UserUseCase defines the use case for managing users.
type UserUseCase struct {
	users domain.UserRepository
}

func NewUserUseCase(users domain.UserRepository) *UserUseCase {
	return &UserUseCase{users: users}
}

func validateProfile(username, email string) (string, string, error) {
	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))
	if username == "" {
		return "", "", ErrUsernameRequired
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return "", "", ErrInvalidEmail
	}
	return username, email, nil
}

// Register creates a user. Only the password hash is stored.
func (uc *UserUseCase) Register(ctx context.Context, username, email, password string) (*domain.User, error) {
	username, email, err := validateProfile(username, email)
	if err != nil {
		return nil, err
	}
	if len(password) < 8 || len(password) > 72 {
		return nil, ErrPasswordLength
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user := &domain.User{ID: id, Username: username, Email: email, Password: string(hash), CreatedAt: now, UpdatedAt: now}
	if err := uc.users.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *UserUseCase) Get(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return uc.users.GetUserByID(ctx, id)
}

// Update changes a user's username and email.
func (uc *UserUseCase) Update(ctx context.Context, id uuid.UUID, username, email string) (*domain.User, error) {
	username, email, err := validateProfile(username, email)
	if err != nil {
		return nil, err
	}
	user, err := uc.users.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	user.Username, user.Email, user.UpdatedAt = username, email, time.Now()
	if err := uc.users.UpdateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *UserUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.users.DeleteUser(ctx, id)
}
