package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	httpadapter "github.com/NaheedRayan/small-backend/internal/adapter/http"
	inmemory "github.com/NaheedRayan/small-backend/internal/adapter/repository/in_memory"
	mongorepo "github.com/NaheedRayan/small-backend/internal/adapter/repository/mongo"
	"github.com/NaheedRayan/small-backend/internal/config"
	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/NaheedRayan/small-backend/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	store, err := newStorage(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}

	r := routes(deps{
		Posts:    usecase.NewPostUseCase(store.posts, store.comments, store.likes),
		Users:    usecase.NewUserUseCase(store.users),
		Comments: usecase.NewCommentUseCase(store.comments, store.posts, store.users),
		Likes:    usecase.NewLikeUseCase(store.likes, store.posts, store.users),
		Auth:     usecase.NewAuthUseCase(store.users, store.tokens, cfg.JWTSecret),
	})

	log.Printf("listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}

// storage is one set of repositories.
type storage struct {
	posts    domain.PostRepository
	users    domain.UserRepository
	comments domain.CommentRepository
	likes    domain.LikeRepository
	tokens   domain.RefreshTokenRepository
}

// newStorage uses MongoDB when MONGO_URI is set, and memory otherwise.
func newStorage(ctx context.Context, cfg config.Config) (storage, error) {
	if cfg.MongoURI == "" {
		log.Print("MONGO_URI not set: data is kept in memory and lost on restart")
		return storage{
			posts:    inmemory.NewInMemoryPostRepository(),
			users:    inmemory.NewInMemoryUserRepository(),
			comments: inmemory.NewInMemoryCommentRepository(),
			likes:    inmemory.NewInMemoryLikeRepository(),
			tokens:   inmemory.NewInMemoryRefreshTokenRepository(),
		}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, err := mongorepo.Connect(ctx, cfg.MongoURI)
	if err != nil {
		return storage{}, fmt.Errorf("connect to MongoDB: %w", err)
	}
	db := client.Database(cfg.MongoDB)
	if err := mongorepo.EnsureIndexes(ctx, db); err != nil {
		return storage{}, fmt.Errorf("create indexes: %w", err)
	}
	return storage{
		posts:    mongorepo.NewMongoPostRepository(db),
		users:    mongorepo.NewMongoUserRepository(db),
		comments: mongorepo.NewMongoCommentRepository(db),
		likes:    mongorepo.NewMongoLikeRepository(db),
		tokens:   mongorepo.NewMongoRefreshTokenRepository(db),
	}, nil
}

// deps are the use cases the routes need.
type deps struct {
	Posts    *usecase.PostUseCase
	Users    *usecase.UserUseCase
	Comments *usecase.CommentUseCase
	Likes    *usecase.LikeUseCase
	Auth     *usecase.AuthUseCase
}

func routes(d deps) *chi.Mux {
	auth := httpadapter.NewAuthHandler(d.Auth)
	users := httpadapter.NewUserHandler(d.Users, d.Auth)
	posts := httpadapter.NewPostHandler(d.Posts)
	comments := httpadapter.NewCommentHandler(d.Comments)
	likes := httpadapter.NewLikeHandler(d.Likes)

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	login := r.With(httpadapter.Authenticate(d.Auth, true))     // token required
	optional := r.With(httpadapter.Authenticate(d.Auth, false)) // token optional

	// Auth
	r.Post("/auth/login", auth.Login)
	r.Post("/auth/refresh", auth.Refresh)
	r.Post("/auth/logout", auth.Logout)

	// Users
	r.Post("/users", users.Register)
	r.Get("/users/{id}", users.Get)
	login.Put("/users/{id}", users.Update)
	login.Delete("/users/{id}", users.Delete)

	// Posts
	r.Get("/posts", posts.GetAllPosts)
	optional.Get("/posts/{id}", posts.GetPostByID) // drafts: author only
	login.Post("/posts", posts.CreatePost)
	login.Put("/posts/{id}", posts.UpdatePost)
	login.Delete("/posts/{id}", posts.DeletePost)
	login.Post("/posts/{id}/publish", posts.PublishPost)

	// Comments
	r.Get("/posts/{id}/comments", comments.List)
	login.Post("/posts/{id}/comments", comments.Add)
	login.Delete("/comments/{id}", comments.Delete)

	// Likes
	login.Post("/posts/{id}/likes", likes.Like)
	login.Delete("/posts/{id}/likes", likes.Unlike)

	return r
}
