package postgres

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testPool gives each test a throwaway schema. Set POSTGRES_TEST_URI to run.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	uri := os.Getenv("POSTGRES_TEST_URI")
	if uri == "" {
		t.Skip("POSTGRES_TEST_URI not set")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(uri)
	if err != nil {
		t.Fatalf("parse URI: %v", err)
	}
	name := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cfg.ConnConfig.RuntimeParams["search_path"] = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+name); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DROP SCHEMA "+name+" CASCADE")
		pool.Close()
	})
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

func check(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}
}

func newID(t *testing.T) uuid.UUID {
	t.Helper()
	id, err := uuid.NewV7()
	check(t, err, nil)
	return id
}

func TestPostRepository(t *testing.T) {
	ctx, repo := context.Background(), NewPostRepository(testPool(t))
	post := &domain.Post{ID: newID(t), Title: "t", Content: "c", AuthorId: newID(t), Status: domain.PostStatusDraft, Version: 1}

	_, err := repo.GetPostByID(ctx, post.ID)
	check(t, err, domain.ErrNotFound)
	check(t, repo.UpdatePost(ctx, post), domain.ErrNotFound)
	check(t, repo.CreatePost(ctx, post), nil)

	stale := *post
	now := time.Now()
	post.Status, post.PublishedAt = domain.PostStatusPublished, &now
	check(t, repo.UpdatePost(ctx, post), nil)
	check(t, repo.UpdatePost(ctx, &stale), domain.ErrConflict)
	check(t, repo.DeletePost(ctx, post.ID, stale.Version), domain.ErrConflict)

	got, err := repo.GetPostByID(ctx, post.ID)
	check(t, err, nil)
	if got.ID != post.ID || got.AuthorId != post.AuthorId || got.Status != domain.PostStatusPublished || got.PublishedAt == nil || got.Version != 2 {
		t.Fatalf("got %+v", got)
	}

	second := &domain.Post{ID: newID(t), Status: domain.PostStatusPublished}
	check(t, repo.CreatePost(ctx, second), nil)
	check(t, repo.CreatePost(ctx, &domain.Post{ID: newID(t), Status: domain.PostStatusDraft}), nil)
	for after, want := range map[uuid.UUID]uuid.UUID{uuid.Nil: post.ID, post.ID: second.ID} {
		page, err := repo.ListPublished(ctx, after, 1)
		check(t, err, nil)
		if len(page) != 1 || page[0].ID != want {
			t.Fatalf("page after %v = %v", after, page)
		}
	}
	check(t, repo.DeletePost(ctx, post.ID, post.Version), nil)
	check(t, repo.DeletePost(ctx, post.ID, post.Version), domain.ErrNotFound)
}

func TestUniqueUsersAndLikes(t *testing.T) {
	ctx, db := context.Background(), testPool(t)
	users, likes := NewUserRepository(db), NewLikeRepository(db)

	amy := &domain.User{ID: newID(t), Username: "Amy", Email: "amy@example.com", Password: "hash"}
	check(t, users.CreateUser(ctx, amy), nil)
	check(t, users.CreateUser(ctx, &domain.User{ID: newID(t), Username: "AMY", Email: "x@example.com"}), domain.ErrAlreadyExists)
	got, err := users.GetUserByUsername(ctx, "amy")
	check(t, err, nil)
	if got.ID != amy.ID || got.Password != "hash" {
		t.Fatalf("got %+v", got)
	}

	postID := newID(t)
	check(t, likes.CreateLike(ctx, &domain.Like{ID: newID(t), PostID: postID, UserID: amy.ID}), nil)
	check(t, likes.CreateLike(ctx, &domain.Like{ID: newID(t), PostID: postID, UserID: amy.ID}), domain.ErrAlreadyExists)

	counts, err := likes.CountByPostIDs(ctx, []uuid.UUID{postID, newID(t)})
	check(t, err, nil)
	if len(counts) != 1 || counts[postID] != 1 {
		t.Fatalf("counts = %v", counts)
	}
}

func TestSessions(t *testing.T) {
	ctx, repo := context.Background(), NewRefreshTokenRepository(testPool(t))
	user, family := newID(t), newID(t)
	later := time.Now().Add(time.Hour)
	token := func(hash string) *domain.RefreshToken { return &domain.RefreshToken{Hash: hash, ExpiresAt: later} }

	check(t, repo.Save(ctx, &domain.RefreshToken{Hash: "a", UserID: user, FamilyID: family, ExpiresAt: later}), nil)
	next := token("b")
	check(t, repo.Rotate(ctx, "a", next), nil)
	if next.UserID != user || next.FamilyID != family {
		t.Fatalf("next = %+v", next)
	}
	check(t, repo.Rotate(ctx, "a", token("c")), domain.ErrInvalidToken) // replay
	check(t, repo.Rotate(ctx, "b", token("d")), domain.ErrInvalidToken) // login revoked

	expired := &domain.RefreshToken{Hash: "e", UserID: user, FamilyID: newID(t), ExpiresAt: time.Now().Add(-time.Minute)}
	check(t, repo.Save(ctx, expired), nil)
	check(t, repo.Rotate(ctx, "e", token("f")), domain.ErrInvalidToken)
}
