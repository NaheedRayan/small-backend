package mongo

import (
	"context"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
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
	Version     int         `bson:"version"`
}

// Like and comment totals are not stored; the use case counts them.
func newPostDoc(p *domain.Post) postDoc {
	return postDoc{
		ID: binary(p.ID), Title: p.Title, Content: p.Content, AuthorID: binary(p.AuthorId),
		Status: string(p.Status), PublishedAt: p.PublishedAt, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, Version: p.Version,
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
		Status: domain.PostStatus(d.Status), PublishedAt: d.PublishedAt, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt, Version: d.Version,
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

func (r *MongoPostRepository) ListPublished(ctx context.Context, after uuid.UUID, limit int) ([]*domain.Post, error) {
	filter := bson.M{"status": string(domain.PostStatusPublished)}
	if after != uuid.Nil {
		filter["_id"] = bson.M{"$gt": binary(after)}
	}
	return findAll[postDoc](ctx, r.collection, filter, options.Find().SetLimit(int64(limit)))
}

func (r *MongoPostRepository) UpdatePost(ctx context.Context, post *domain.Post) error {
	next := *post
	next.Version++
	next.UpdatedAt = time.Now()
	res, err := r.collection.ReplaceOne(ctx, versionFilter(post.ID, post.Version), newPostDoc(&next))
	if err != nil {
		return translate(err)
	}
	if res.MatchedCount == 0 {
		return r.missReason(ctx, post.ID)
	}
	*post = next
	return nil
}

func (r *MongoPostRepository) DeletePost(ctx context.Context, id uuid.UUID, version int) error {
	res, err := r.collection.DeleteOne(ctx, versionFilter(id, version))
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return r.missReason(ctx, id)
	}
	return nil
}

// versionFilter matches a post at a version. Posts saved before versions
// existed have no field and count as version 0.
func versionFilter(id uuid.UUID, version int) bson.M {
	filter := bson.M{"_id": binary(id), "version": version}
	if version == 0 {
		filter["version"] = bson.M{"$in": bson.A{0, nil}}
	}
	return filter
}

// missReason explains why a versioned write matched nothing.
func (r *MongoPostRepository) missReason(ctx context.Context, id uuid.UUID) error {
	if _, err := r.GetPostByID(ctx, id); err != nil {
		return err
	}
	return domain.ErrConflict
}
