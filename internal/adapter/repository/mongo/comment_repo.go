package mongo

import (
	"context"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type commentDoc struct {
	ID        bson.Binary `bson:"_id"`
	PostID    bson.Binary `bson:"post_id"`
	UserID    bson.Binary `bson:"user_id"`
	Content   string      `bson:"content"`
	CreatedAt time.Time   `bson:"created_at"`
	UpdatedAt time.Time   `bson:"updated_at"`
}

func (d commentDoc) toDomain() (*domain.Comment, error) {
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
	return &domain.Comment{ID: id, PostID: postID, UserID: userID, Content: d.Content, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}, nil
}

type MongoCommentRepository struct {
	collection *mongo.Collection
}

func NewMongoCommentRepository(db *mongo.Database) *MongoCommentRepository {
	return &MongoCommentRepository{collection: db.Collection("comments")}
}

func (r *MongoCommentRepository) CreateComment(ctx context.Context, c *domain.Comment) error {
	_, err := r.collection.InsertOne(ctx, commentDoc{
		ID: binary(c.ID), PostID: binary(c.PostID), UserID: binary(c.UserID),
		Content: c.Content, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	})
	return translate(err)
}

func (r *MongoCommentRepository) GetCommentByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
	return findOne[commentDoc](ctx, r.collection, bson.M{"_id": binary(id)})
}

func (r *MongoCommentRepository) GetCommentsByPostID(ctx context.Context, postID uuid.UUID) ([]*domain.Comment, error) {
	return findAll[commentDoc](ctx, r.collection, bson.M{"post_id": binary(postID)})
}

func (r *MongoCommentRepository) DeleteComment(ctx context.Context, id uuid.UUID) error {
	return deleteByID(ctx, r.collection, id)
}

func (r *MongoCommentRepository) CountByPostIDs(ctx context.Context, postIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	return countByPost(ctx, r.collection, postIDs)
}
