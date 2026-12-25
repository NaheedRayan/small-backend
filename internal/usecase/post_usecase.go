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
	post.Version = 1

	now := time.Now()
	post.CreatedAt = now
	post.UpdatedAt = now

	return uc.postRepo.CreatePost(ctx, post)
}

// GetPostByID returns a post as seen by viewerID, which is uuid.Nil for
// anonymous readers. Drafts exist only for their author.
func (uc *PostUseCase) GetPostByID(ctx context.Context, viewerID, id uuid.UUID) (*domain.Post, error) {
	post, err := uc.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if post.Status != domain.PostStatusPublished && post.AuthorId != viewerID {
		return nil, domain.ErrNotFound
	}
	if err := uc.fillCounts(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

// fillCounts sets like and comment totals using one query for each.
func (uc *PostUseCase) fillCounts(ctx context.Context, posts ...*domain.Post) error {
	if len(posts) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(posts))
	for i, p := range posts {
		ids[i] = p.ID
	}
	comments, err := uc.commentRepo.CountByPostIDs(ctx, ids)
	if err != nil {
		return err
	}
	likes, err := uc.likeRepo.CountByPostIDs(ctx, ids)
	if err != nil {
		return err
	}
	for _, p := range posts {
		p.Comments, p.Likes = comments[p.ID], likes[p.ID]
	}
	return nil
}

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// ListPublished returns one page of published posts.
func (uc *PostUseCase) ListPublished(ctx context.Context, after uuid.UUID, limit int) ([]*domain.Post, error) {
	if limit <= 0 {
		limit = DefaultPageSize
	}
	posts, err := uc.postRepo.ListPublished(ctx, after, min(limit, MaxPageSize))
	if err != nil {
		return nil, err
	}
	if err := uc.fillCounts(ctx, posts...); err != nil {
		return nil, err
	}
	return posts, nil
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

// UpdatePost changes a post's title and content. A non-nil version is the one
// the client last read; the update is refused if the post has moved on.
func (uc *PostUseCase) UpdatePost(ctx context.Context, userID, id uuid.UUID, title, content string, version *int) (*domain.Post, error) {
	if strings.TrimSpace(title) == "" {
		return nil, ErrTitleRequired
	}
	if strings.TrimSpace(content) == "" {
		return nil, ErrContentRequired
	}

	post, err := uc.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if post.AuthorId != userID {
		return nil, ErrNotPostOwner
	}
	if version != nil && *version != post.Version {
		return nil, domain.ErrConflict
	}

	post.Title, post.Content, post.UpdatedAt = title, content, time.Now()
	if err := uc.postRepo.UpdatePost(ctx, post); err != nil {
		return nil, err
	}
	if err := uc.fillCounts(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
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

	return uc.postRepo.DeletePost(ctx, id, post.Version)
}
