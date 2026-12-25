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
	ErrNotPostOwner          = errors.New("only the author can change this post")
	ErrTitleRequired         = errors.New("title is required")
	ErrContentRequired       = errors.New("content is required")
	ErrPostAlreadyPublished  = errors.New("post is already published")
	ErrCannotDeletePublished = errors.New("cannot delete a published post")
)

// PostUseCase defines the use case for managing posts.
type PostUseCase struct {
	postRepo    domain.PostRepository
	commentRepo domain.CommentRepository
	likeRepo    domain.LikeRepository
}

func NewPostUseCase(postRepo domain.PostRepository, commentRepo domain.CommentRepository, likeRepo domain.LikeRepository) *PostUseCase {
	return &PostUseCase{
		postRepo:    postRepo,
		commentRepo: commentRepo,
		likeRepo:    likeRepo,
	}
}

// CreatePost creates a new post with validation and default status.
func (uc *PostUseCase) CreatePost(ctx context.Context, post *domain.Post) error {
	if strings.TrimSpace(post.Title) == "" {
		return ErrTitleRequired
	}
	if strings.TrimSpace(post.Content) == "" {
		return ErrContentRequired
	}
	if post.Status == "" {
		post.Status = domain.PostStatusDraft
	}

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	post.ID = id

	now := time.Now()
	post.CreatedAt = now
	post.UpdatedAt = now

	return uc.postRepo.CreatePost(ctx, post)
}

// GetPostByID retrieves a post by its ID.
func (uc *PostUseCase) GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error) {
	post, err := uc.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := uc.fillCounts(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

// fillCounts sets the like and comment totals from their repositories.
func (uc *PostUseCase) fillCounts(ctx context.Context, post *domain.Post) error {
	comments, err := uc.commentRepo.GetCommentsByPostID(ctx, post.ID)
	if err != nil {
		return err
	}
	likes, err := uc.likeRepo.GetLikesByPostID(ctx, post.ID)
	if err != nil {
		return err
	}
	post.Comments = len(comments)
	post.Likes = len(likes)
	return nil
}

// GetAllPosts retrieves only published posts (business rule: drafts are hidden).
func (uc *PostUseCase) GetAllPosts(ctx context.Context) ([]*domain.Post, error) {
	allPosts, err := uc.postRepo.GetAllPosts(ctx)
	if err != nil {
		return nil, err
	}

	var published []*domain.Post
	for _, p := range allPosts {
		if p.Status == domain.PostStatusPublished {
			if err := uc.fillCounts(ctx, p); err != nil {
				return nil, err
			}
			published = append(published, p)
		}
	}
	return published, nil
}

// PublishPost transitions a draft post to published.
func (uc *PostUseCase) PublishPost(ctx context.Context, userID, id uuid.UUID) error {
	post, err := uc.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return err
	}

	if post.AuthorId != userID {
		return ErrNotPostOwner
	}

	if post.Status == domain.PostStatusPublished {
		return ErrPostAlreadyPublished
	}

	post.Status = domain.PostStatusPublished
	now := time.Now()
	post.PublishedAt = &now
	post.UpdatedAt = now

	return uc.postRepo.UpdatePost(ctx, post)
}

// UpdatePost updates an existing post with validation.
func (uc *PostUseCase) UpdatePost(ctx context.Context, userID uuid.UUID, post *domain.Post) error {
	if strings.TrimSpace(post.Title) == "" {
		return ErrTitleRequired
	}
	if strings.TrimSpace(post.Content) == "" {
		return ErrContentRequired
	}

	existing, err := uc.postRepo.GetPostByID(ctx, post.ID)
	if err != nil {
		return err
	}

	if existing.AuthorId != userID {
		return ErrNotPostOwner
	}

	// Preserve original creation time and author
	post.AuthorId = existing.AuthorId
	post.CreatedAt = existing.CreatedAt
	post.UpdatedAt = time.Now()

	return uc.postRepo.UpdatePost(ctx, post)
}

// DeletePost deletes a post, but not if it's already published.
func (uc *PostUseCase) DeletePost(ctx context.Context, userID, id uuid.UUID) error {
	post, err := uc.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return err
	}

	if post.AuthorId != userID {
		return ErrNotPostOwner
	}

	if post.Status == domain.PostStatusPublished {
		return ErrCannotDeletePublished
	}

	return uc.postRepo.DeletePost(ctx, id)
}
