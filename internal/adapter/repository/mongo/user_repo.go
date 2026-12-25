package mongo

import (
	"context"
	"strings"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type userDoc struct {
	ID       bson.Binary `bson:"_id"`
	Username string      `bson:"username"`
	Email    string      `bson:"email"`
	// Lower-case copies back the case-insensitive unique indexes.
	UsernameLower string    `bson:"username_lower"`
	EmailLower    string    `bson:"email_lower"`
	PasswordHash  string    `bson:"password_hash"`
	CreatedAt     time.Time `bson:"created_at"`
	UpdatedAt     time.Time `bson:"updated_at"`
}

func newUserDoc(u *domain.User) userDoc {
	return userDoc{
		ID: binary(u.ID), Username: u.Username, Email: u.Email,
		UsernameLower: strings.ToLower(u.Username), EmailLower: strings.ToLower(u.Email),
		PasswordHash: u.Password, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
	}
}

func (d userDoc) toDomain() (*domain.User, error) {
	id, err := toUUID(d.ID)
	if err != nil {
		return nil, err
	}
	return &domain.User{ID: id, Username: d.Username, Email: d.Email, Password: d.PasswordHash, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}, nil
}

type MongoUserRepository struct {
	collection *mongo.Collection
}

func NewMongoUserRepository(db *mongo.Database) *MongoUserRepository {
	return &MongoUserRepository{collection: db.Collection("users")}
}

func (r *MongoUserRepository) CreateUser(ctx context.Context, user *domain.User) error {
	_, err := r.collection.InsertOne(ctx, newUserDoc(user))
	return translate(err)
}

func (r *MongoUserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return findOne[userDoc](ctx, r.collection, bson.M{"_id": binary(id)})
}

func (r *MongoUserRepository) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {
	return findOne[userDoc](ctx, r.collection, bson.M{"username_lower": strings.ToLower(username)})
}

func (r *MongoUserRepository) UpdateUser(ctx context.Context, user *domain.User) error {
	return replaceByID(ctx, r.collection, user.ID, newUserDoc(user))
}

func (r *MongoUserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return deleteByID(ctx, r.collection, id)
}
