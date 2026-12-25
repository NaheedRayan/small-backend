package mongo

import (
	"context"
	"errors"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// sessionDoc is one login: its live token hash and the spent ones. Keeping them
// in one document makes rotation atomic without transactions.
type sessionDoc struct {
	ID        bson.Binary `bson:"_id"` // the family ID
	UserID    bson.Binary `bson:"user_id"`
	Current   string      `bson:"current"`
	Used      []string    `bson:"used"`
	ExpiresAt time.Time   `bson:"expires_at"`
}

type MongoRefreshTokenRepository struct {
	collection *mongo.Collection
}

func NewMongoRefreshTokenRepository(db *mongo.Database) *MongoRefreshTokenRepository {
	return &MongoRefreshTokenRepository{collection: db.Collection("sessions")}
}

// Save starts a new login.
func (r *MongoRefreshTokenRepository) Save(ctx context.Context, t *domain.RefreshToken) error {
	_, err := r.collection.InsertOne(ctx, sessionDoc{
		ID: binary(t.FamilyID), UserID: binary(t.UserID), Current: t.Hash, Used: []string{}, ExpiresAt: t.ExpiresAt,
	})
	return translate(err)
}

func (r *MongoRefreshTokenRepository) Rotate(ctx context.Context, oldHash string, next *domain.RefreshToken) error {
	var session sessionDoc
	err := r.collection.FindOneAndUpdate(ctx,
		bson.M{"current": oldHash, "expires_at": bson.M{"$gt": time.Now()}},
		bson.M{
			"$set":  bson.M{"current": next.Hash, "expires_at": next.ExpiresAt},
			"$push": bson.M{"used": oldHash},
		}).Decode(&session)
	if errors.Is(err, mongo.ErrNoDocuments) {
		// A spent token being replayed ends that login.
		if _, err := r.collection.DeleteOne(ctx, bson.M{"used": oldHash}); err != nil {
			return err
		}
		return domain.ErrInvalidToken
	}
	if err != nil {
		return err
	}
	if next.UserID, err = toUUID(session.UserID); err != nil {
		return err
	}
	next.FamilyID, err = toUUID(session.ID)
	return err
}

func (r *MongoRefreshTokenRepository) RevokeFamily(ctx context.Context, hash string) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"$or": bson.A{bson.M{"current": hash}, bson.M{"used": hash}}})
	return err
}

func (r *MongoRefreshTokenRepository) RevokeUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.collection.DeleteMany(ctx, bson.M{"user_id": binary(userID)})
	return err
}
