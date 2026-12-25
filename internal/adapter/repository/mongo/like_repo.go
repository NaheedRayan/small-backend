package mongo

import (
	"context"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type likeDoc struct {
	ID        bson.Binary `bson:"_id"`
	PostID    bson.Binary `bson:"post_id"`
	UserID    bson.Binary `bson:"user_id"`
	CreatedAt time.Time   `bson:"created_at"`
	UpdatedAt time.Time   `bson:"updated_at"`
}

func (d likeDoc) toDomain() (*domain.Like, error) {
	id, err := toUUID(d.ID)
	if err != nil {
		return nil, err
	}
	postID, err := toUUID(d.PostID)
	if err != nil {
		return nil, err
	}
	userID, err := toUUID(d.UserID)
	if err != nil {
		return nil, err
	}
	return &domain.Like{ID: id, PostID: postID, UserID: userID, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}, nil
}

type MongoLikeRepository struct {
	collection *mongo.Collection
}

func NewMongoLikeRepository(db *mongo.Database) *MongoLikeRepository {
	return &MongoLikeRepository{collection: db.Collection("likes")}
}

// CreateLike relies on the unique (post_id, user_id) index.
func (r *MongoLikeRepository) CreateLike(ctx context.Context, l *domain.Like) error {
	_, err := r.collection.InsertOne(ctx, likeDoc{
		ID: binary(l.ID), PostID: binary(l.PostID), UserID: binary(l.UserID),
		CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt,
	})
	return translate(err)
}

func (r *MongoLikeRepository) GetLikeByID(ctx context.Context, id uuid.UUID) (*domain.Like, error) {
	return findOne[likeDoc](ctx, r.collection, bson.M{"_id": binary(id)})
}

func (r *MongoLikeRepository) GetLikesByPostID(ctx context.Context, postID uuid.UUID) ([]*domain.Like, error) {
	return findAll[likeDoc](ctx, r.collection, bson.M{"post_id": binary(postID)})
}

func (r *MongoLikeRepository) DeleteLike(ctx context.Context, id uuid.UUID) error {
	return deleteByID(ctx, r.collection, id)
}

func (r *MongoLikeRepository) CountByPostIDs(ctx context.Context, postIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	return countByPost(ctx, r.collection, postIDs)
}
