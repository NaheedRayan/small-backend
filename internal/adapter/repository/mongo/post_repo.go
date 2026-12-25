package mongo

import (
	"context"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type postDoc struct {
	ID          bson.Binary `bson:"_id"`
	Title       string      `bson:"title"`
	Content     string      `bson:"content"`
	AuthorID    bson.Binary `bson:"author_id"`
	Status      string      `bson:"status"`
	PublishedAt *time.Time  `bson:"published_at"`
	CreatedAt   time.Time   `bson:"created_at"`
	UpdatedAt   time.Time   `bson:"updated_at"`
}

// Like and comment totals are not stored; the use case counts them.
func newPostDoc(p *domain.Post) postDoc {
	return postDoc{
		ID: binary(p.ID), Title: p.Title, Content: p.Content, AuthorID: binary(p.AuthorId),
		Status: string(p.Status), PublishedAt: p.PublishedAt, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func (d postDoc) toDomain() (*domain.Post, error) {
	id, err := toUUID(d.ID)
	if err != nil {
		return nil, err
	}
	author, err := toUUID(d.AuthorID)
	if err != nil {
		return nil, err
	}
	return &domain.Post{
		ID: id, Title: d.Title, Content: d.Content, AuthorId: author,
		Status: domain.PostStatus(d.Status), PublishedAt: d.PublishedAt, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}, nil
}

type MongoPostRepository struct {
	collection *mongo.Collection
}

func NewMongoPostRepository(db *mongo.Database) *MongoPostRepository {
	return &MongoPostRepository{collection: db.Collection("posts")}
}

func (r *MongoPostRepository) CreatePost(ctx context.Context, post *domain.Post) error {
	_, err := r.collection.InsertOne(ctx, newPostDoc(post))
	return translate(err)
}

func (r *MongoPostRepository) GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error) {
	return findOne[postDoc](ctx, r.collection, bson.M{"_id": binary(id)})
}

func (r *MongoPostRepository) GetAllPosts(ctx context.Context) ([]*domain.Post, error) {
	return findAll[postDoc](ctx, r.collection, bson.M{})
}

func (r *MongoPostRepository) UpdatePost(ctx context.Context, post *domain.Post) error {
	post.UpdatedAt = time.Now()
	return replaceByID(ctx, r.collection, post.ID, newPostDoc(post))
}

func (r *MongoPostRepository) DeletePost(ctx context.Context, id uuid.UUID) error {
	return deleteByID(ctx, r.collection, id)
}

func (r *MongoPostRepository) PublishPost(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	res, err := r.collection.UpdateOne(ctx, bson.M{"_id": binary(id)}, bson.M{
		"$set": bson.M{"status": string(domain.PostStatusPublished), "published_at": now, "updated_at": now},
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}
