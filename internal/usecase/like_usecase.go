package usecase

import (
	"context"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
)

// LikeUseCase defines the use case for liking posts.
type LikeUseCase struct {
	likes domain.LikeRepository
	posts domain.PostRepository
	users domain.UserRepository
}

func NewLikeUseCase(likes domain.LikeRepository, posts domain.PostRepository, users domain.UserRepository) *LikeUseCase {
	return &LikeUseCase{likes: likes, posts: posts, users: users}
}

// Like records one like per user per post. The repository enforces uniqueness.
func (uc *LikeUseCase) Like(ctx context.Context, postID, userID uuid.UUID) error {
	if err := requirePublished(ctx, uc.posts, postID); err != nil {
		return err
	}
	if _, err := uc.users.GetUserByID(ctx, userID); err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	now := time.Now()
	return uc.likes.CreateLike(ctx, &domain.Like{ID: id, PostID: postID, UserID: userID, CreatedAt: now, UpdatedAt: now})
}

func (uc *LikeUseCase) Unlike(ctx context.Context, postID, userID uuid.UUID) error {
	likes, err := uc.likes.GetLikesByPostID(ctx, postID)
	if err != nil {
		return err
	}
	for _, l := range likes {
		if l.UserID == userID {
			return uc.likes.DeleteLike(ctx, l.ID)
		}
	}
	return domain.ErrNotFound
}
