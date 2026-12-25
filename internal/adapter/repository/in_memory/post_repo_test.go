package inmemory

import (
	"context"
	"testing"

	"github.com/NaheedRayan/small-backend/internal/domain"
)

func TestPostsAreCopied(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryPostRepository()
	post := &domain.Post{Title: "original"}
	if err := repo.CreatePost(ctx, post); err != nil {
		t.Fatal(err)
	}

	post.Title = "changed by creator"
	first, err := repo.GetPostByID(ctx, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	first.Title = "changed by reader"

	got, err := repo.GetPostByID(ctx, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "original" {
		t.Errorf("stored title = %q, want %q", got.Title, "original")
	}
}
