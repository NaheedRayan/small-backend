package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)




type User struct {
	ID        uuid.UUID
	Username  string
	Email     string
	Password  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// interface for user repository
type UserRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
}	


// ErrAlreadyExists is returned when a unique value is already taken.
var ErrAlreadyExists = errors.New("already exists")
