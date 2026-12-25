package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
)

var (
	ErrPostNotPublished = errors.New("post is not published")
	ErrNotCommentOwner  = errors.New("only the author can delete this comment")
)

// CommentUseCase defines the use case for managing comments.
type CommentUseCase struct {
	comments domain.CommentRepository
	posts    domain.PostRepository
	users    domain.UserRepository
}

func NewCommentUseCase(comments domain.CommentRepository, posts domain.PostRepository, users domain.UserRepository) *CommentUseCase {
	return &CommentUseCase{comments: comments, posts: posts, users: users}
}

// requirePublished fails unless the post exists and is published.
func requirePublished(ctx context.Context, posts domain.PostRepository, postID uuid.UUID) error {
	post, err := posts.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}
	if post.Status != domain.PostStatusPublished {
		return ErrPostNotPublished
	}
	return nil
}

func (uc *CommentUseCase) Add(ctx context.Context, postID, userID uuid.UUID, content string) (*domain.Comment, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, ErrContentRequired
	}
	if err := requirePublished(ctx, uc.posts, postID); err != nil {
		return nil, err
	}
	if _, err := uc.users.GetUserByID(ctx, userID); err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	comment := &domain.Comment{ID: id, PostID: postID, UserID: userID, Content: content, CreatedAt: now, UpdatedAt: now}
	if err := uc.comments.CreateComment(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

func (uc *CommentUseCase) List(ctx context.Context, postID uuid.UUID) ([]*domain.Comment, error) {
	if err := requirePublished(ctx, uc.posts, postID); err != nil {
		return nil, err
	}
	return uc.comments.GetCommentsByPostID(ctx, postID)
}

// Delete removes a comment if userID wrote it.
func (uc *CommentUseCase) Delete(ctx context.Context, commentID, userID uuid.UUID) error {
	comment, err := uc.comments.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	if comment.UserID != userID {
		return ErrNotCommentOwner
	}
	return uc.comments.DeleteComment(ctx, commentID)
}
