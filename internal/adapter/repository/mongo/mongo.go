// Package mongo implements the domain repositories on MongoDB.
package mongo

import (
	"context"
	"errors"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Connect dials the server and checks that it answers.
func Connect(ctx context.Context, uri string) (*mongo.Client, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(10 * time.Second))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	return client, nil
}

// EnsureIndexes creates the indexes the repositories rely on. It is safe to repeat.
func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	unique := func() *options.IndexOptionsBuilder { return options.Index().SetUnique(true) }
	indexes := map[string][]mongo.IndexModel{
		"posts": {{Keys: bson.D{{Key: "status", Value: 1}, {Key: "_id", Value: 1}}}},
		"users": {
			{Keys: bson.D{{Key: "username_lower", Value: 1}}, Options: unique()},
			{Keys: bson.D{{Key: "email_lower", Value: 1}}, Options: unique()},
		},
		"comments": {{Keys: bson.D{{Key: "post_id", Value: 1}}}},
		"likes":    {{Keys: bson.D{{Key: "post_id", Value: 1}, {Key: "user_id", Value: 1}}, Options: unique()}},
		"sessions": {
			{Keys: bson.D{{Key: "current", Value: 1}}},
			{Keys: bson.D{{Key: "used", Value: 1}}},
			{Keys: bson.D{{Key: "user_id", Value: 1}}},
			// MongoDB removes sessions once they expire.
			{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		},
	}
	for collection, models := range indexes {
		if _, err := db.Collection(collection).Indexes().CreateMany(ctx, models); err != nil {
			return err
		}
	}
	return nil
}

// binary stores a UUID as MongoDB's UUID type.
func binary(id uuid.UUID) bson.Binary {
	return bson.Binary{Subtype: bson.TypeBinaryUUID, Data: id[:]}
}

func toUUID(b bson.Binary) (uuid.UUID, error) {
	return uuid.FromBytes(b.Data)
}

// countByPost groups a collection's documents by post_id.
func countByPost(ctx context.Context, c *mongo.Collection, postIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	ids := make([]bson.Binary, len(postIDs))
	for i, id := range postIDs {
		ids[i] = binary(id)
	}
	cursor, err := c.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"post_id": bson.M{"$in": ids}}}},
		{{Key: "$group", Value: bson.M{"_id": "$post_id", "total": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		PostID bson.Binary `bson:"_id"`
		Total  int         `bson:"total"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, err
	}
	counts := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		id, err := toUUID(row.PostID)
		if err != nil {
			return nil, err
		}
		counts[id] = row.Total
	}
	return counts, nil
}

// translate turns driver errors into domain errors.
func translate(err error) error {
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return domain.ErrNotFound
	case mongo.IsDuplicateKeyError(err):
		return domain.ErrAlreadyExists
	}
	return err
}

type document[T any] interface {
	toDomain() (*T, error)
}

func findOne[D document[T], T any](ctx context.Context, c *mongo.Collection, filter any) (*T, error) {
	var doc D
	if err := c.FindOne(ctx, filter).Decode(&doc); err != nil {
		return nil, translate(err)
	}
	return doc.toDomain()
}

// findAll returns matches in ID order, which for UUIDv7 is creation order.
func findAll[D document[T], T any](ctx context.Context, c *mongo.Collection, filter any, extra ...options.Lister[options.FindOptions]) ([]*T, error) {
	sorted := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, err := c.Find(ctx, filter, append(extra, sorted)...)
	if err != nil {
		return nil, err
	}
	var docs []D
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, err
	}
	var out []*T
	for _, doc := range docs {
		item, err := doc.toDomain()
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func replaceByID(ctx context.Context, c *mongo.Collection, id uuid.UUID, doc any) error {
	res, err := c.ReplaceOne(ctx, bson.M{"_id": binary(id)}, doc)
	if err != nil {
		return translate(err)
	}
	if res.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func deleteByID(ctx context.Context, c *mongo.Collection, id uuid.UUID) error {
	res, err := c.DeleteOne(ctx, bson.M{"_id": binary(id)})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}
