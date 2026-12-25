package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	inmemory "github.com/NaheedRayan/small-backend/internal/adapter/repository/in_memory"
	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/NaheedRayan/small-backend/internal/usecase"
	"github.com/google/uuid"
)

var ctx = context.Background()

type fixture struct {
	posts    *usecase.PostUseCase
	users    *usecase.UserUseCase
	comments *usecase.CommentUseCase
	likes    *usecase.LikeUseCase
	auth     *usecase.AuthUseCase
}

func newFixture() fixture {
	p := inmemory.NewInMemoryPostRepository()
	u := inmemory.NewInMemoryUserRepository()
	c := inmemory.NewInMemoryCommentRepository()
	l := inmemory.NewInMemoryLikeRepository()
	return fixture{
		posts:    usecase.NewPostUseCase(p, c, l),
		users:    usecase.NewUserUseCase(u),
		comments: usecase.NewCommentUseCase(c, p, u),
		likes:    usecase.NewLikeUseCase(l, p, u),
		auth:     usecase.NewAuthUseCase(u, inmemory.NewInMemoryRefreshTokenRepository(), []byte("test-secret-that-is-32-bytes-long")),
	}
}

func (f fixture) user(t *testing.T, name string) *domain.User {
	t.Helper()
	u, err := f.users.Register(ctx, name, name+"@example.com", "password123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return u
}

func (f fixture) draft(t *testing.T, author uuid.UUID) *domain.Post {
	t.Helper()
	p := &domain.Post{Title: "title", Content: "content", AuthorId: author}
	if err := f.posts.CreatePost(ctx, p); err != nil {
		t.Fatalf("create post: %v", err)
	}
	return p
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("error = %v, want %v", got, want)
	}
}

func TestCreatePost(t *testing.T) {
	f := newFixture()
	tests := []struct {
		name, title, content string
		want                 error
	}{
		{"valid", "t", "c", nil},
		{"blank title", "  ", "c", usecase.ErrTitleRequired},
		{"blank content", "t", "  ", usecase.ErrContentRequired},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := &domain.Post{Title: tc.title, Content: tc.content}
			wantErr(t, f.posts.CreatePost(ctx, p), tc.want)
			if tc.want == nil && (p.ID.Version() != 7 || p.Status != domain.PostStatusDraft) {
				t.Errorf("id version %d, status %q; want v7 draft", p.ID.Version(), p.Status)
			}
		})
	}
}

func TestPostOwnershipAndPublishing(t *testing.T) {
	f := newFixture()
	owner, stranger := uuid.New(), uuid.New()
	p := f.draft(t, owner)

	_, err := f.posts.UpdatePost(ctx, stranger, p.ID, "changed", "content", nil)
	wantErr(t, err, usecase.ErrNotPostOwner)
	wantErr(t, f.posts.PublishPost(ctx, stranger, p.ID), usecase.ErrNotPostOwner)
	wantErr(t, f.posts.DeletePost(ctx, stranger, p.ID), usecase.ErrNotPostOwner)
	_, err = f.posts.GetPostByID(ctx, stranger, p.ID)
	wantErr(t, err, domain.ErrNotFound)

	read := p.Version
	got, err := f.posts.UpdatePost(ctx, owner, p.ID, "changed", "content", &read)
	if err != nil || got.Title != "changed" || got.Version != read+1 {
		t.Fatalf("post = %+v, err = %v", got, err)
	}
	_, err = f.posts.UpdatePost(ctx, owner, p.ID, "stale", "content", &read)
	wantErr(t, err, domain.ErrConflict)

	if list, _ := f.posts.ListPublished(ctx, uuid.Nil, 0); len(list) != 0 {
		t.Errorf("drafts listed: %d", len(list))
	}
	wantErr(t, f.posts.PublishPost(ctx, owner, p.ID), nil)
	wantErr(t, f.posts.PublishPost(ctx, owner, p.ID), usecase.ErrPostAlreadyPublished)
	wantErr(t, f.posts.DeletePost(ctx, owner, p.ID), usecase.ErrCannotDeletePublished)
	if list, _ := f.posts.ListPublished(ctx, uuid.Nil, 0); len(list) != 1 {
		t.Errorf("published listed: %d, want 1", len(list))
	}
}

func TestRegisterValidation(t *testing.T) {
	f := newFixture()
	amy := f.user(t, "amy")
	if amy.Password == "password123" {
		t.Error("password stored in plain text")
	}
	tests := []struct {
		name, username, email, password string
		want                            error
	}{
		{"no username", " ", "a@example.com", "password123", usecase.ErrUsernameRequired},
		{"bad email", "bo", "nope", "password123", usecase.ErrInvalidEmail},
		{"short password", "bo", "bo@example.com", "short", usecase.ErrPasswordLength},
		{"long password", "bo", "bo@example.com", strings.Repeat("a", 73), usecase.ErrPasswordLength},
		{"taken username", "AMY", "other@example.com", "password123", domain.ErrAlreadyExists},
		{"taken email", "bo", "Amy@example.com", "password123", domain.ErrAlreadyExists},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := f.users.Register(ctx, tc.username, tc.email, tc.password)
			wantErr(t, err, tc.want)
		})
	}
}

func TestCommentsAndLikes(t *testing.T) {
	f := newFixture()
	amy, bo := f.user(t, "amy"), f.user(t, "bob")
	p := f.draft(t, amy.ID)

	_, err := f.comments.Add(ctx, p.ID, bo.ID, "hi")
	wantErr(t, err, usecase.ErrPostNotPublished)
	wantErr(t, f.likes.Like(ctx, p.ID, bo.ID), usecase.ErrPostNotPublished)
	wantErr(t, f.posts.PublishPost(ctx, amy.ID, p.ID), nil)

	_, err = f.comments.Add(ctx, p.ID, bo.ID, "   ")
	wantErr(t, err, usecase.ErrContentRequired)
	_, err = f.comments.Add(ctx, p.ID, uuid.New(), "hi")
	wantErr(t, err, domain.ErrNotFound)

	c, err := f.comments.Add(ctx, p.ID, bo.ID, "hi")
	if err != nil {
		t.Fatalf("add comment: %v", err)
	}
	wantErr(t, f.comments.Delete(ctx, c.ID, amy.ID), usecase.ErrNotCommentOwner)

	wantErr(t, f.likes.Like(ctx, p.ID, bo.ID), nil)
	wantErr(t, f.likes.Like(ctx, p.ID, bo.ID), domain.ErrAlreadyExists)
	got, err := f.posts.GetPostByID(ctx, uuid.Nil, p.ID)
	if err != nil || got.Likes != 1 || got.Comments != 1 {
		t.Fatalf("post = %+v, err = %v", got, err)
	}

	wantErr(t, f.comments.Delete(ctx, c.ID, bo.ID), nil)
	wantErr(t, f.likes.Unlike(ctx, p.ID, bo.ID), nil)
	wantErr(t, f.likes.Unlike(ctx, p.ID, bo.ID), domain.ErrNotFound)
}

func TestAuth(t *testing.T) {
	f := newFixture()
	amy := f.user(t, "amy")

	_, err := f.auth.Login(ctx, "amy", "wrong-password")
	wantErr(t, err, usecase.ErrInvalidCredentials)
	_, err = f.auth.Login(ctx, "nobody", "password123")
	wantErr(t, err, usecase.ErrInvalidCredentials)

	first, err := f.auth.Login(ctx, "amy", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if id, err := f.auth.Authenticate(ctx, first.AccessToken); err != nil || id != amy.ID {
		t.Fatalf("authenticate = %v, %v", id, err)
	}
	_, err = f.auth.Authenticate(ctx, first.RefreshToken)
	wantErr(t, err, domain.ErrInvalidToken)

	second, err := f.auth.Refresh(ctx, first.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	_, err = f.auth.Refresh(ctx, first.RefreshToken)
	wantErr(t, err, domain.ErrInvalidToken)
	_, err = f.auth.Refresh(ctx, second.RefreshToken)
	wantErr(t, err, domain.ErrInvalidToken)
}

func TestExpiredRefreshToken(t *testing.T) {
	repo := inmemory.NewInMemoryRefreshTokenRepository()
	old := &domain.RefreshToken{Hash: "old", ExpiresAt: time.Now().Add(-time.Minute)}
	wantErr(t, repo.Save(ctx, old), nil)
	wantErr(t, repo.Rotate(ctx, "old", &domain.RefreshToken{Hash: "new"}), domain.ErrInvalidToken)
}
