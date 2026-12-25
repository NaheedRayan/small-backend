# small-backend

A small blog API in Go: users, posts, comments and likes, with JWT login.
Data can be kept in memory, MongoDB or PostgreSQL.

## Quick start

Needs Go (see the version in `go.mod`) and, for a database, Docker.

```sh
cp .env.example .env          # then set JWT_SECRET
docker compose up -d mongo    # skip if MONGO_URI is empty
go run cmd/main.go
```

Run commands from the project root so that `.env` is found. The server listens on
port 3000 by default.

## Configuration

Set these in `.env` or the environment. Environment variables win.

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `3000` | HTTP port |
| `JWT_SECRET` | random at each start | Signs access tokens. At least 32 bytes |
| `MONGO_URI` | empty | Use MongoDB |
| `MONGO_DB` | `small_backend` | MongoDB database name |
| `POSTGRES_URI` | empty | Use PostgreSQL |

Set only one of `MONGO_URI` and `POSTGRES_URI`. With both empty, data is kept in
memory and lost on restart. `.env.example` points to the local MongoDB.

For PostgreSQL:

```sh
# in .env
MONGO_URI=
POSTGRES_URI=postgres://app:app@localhost:5432/small_backend?sslmode=disable
```

```sh
docker compose up -d postgres
go run cmd/main.go
```

## Architecture

The code is layered so that business rules don't depend on HTTP or a database.
Arrows show which package uses which.

```mermaid
flowchart TD
    client([Client]) --> http

    main["cmd/main.go<br/>wiring and routes"]
    config["internal/config<br/>settings"]

    http["adapter/http<br/>handlers, middleware"]
    usecase["usecase<br/>business rules"]
    domain["domain<br/>entities, repository interfaces"]
    repo["adapter/repository<br/>in_memory, mongo, postgres"]

    main --> config
    main --> http
    main --> usecase
    main --> repo

    http --> usecase
    http --> domain
    usecase --> domain
    repo -- implements --> domain

    repo --> db[(MongoDB or PostgreSQL)]
```

`domain` imports no other package in this project. The use cases see only its
interfaces, and `main.go` picks which implementation to pass in.

### A request, step by step

Publishing a post:

```mermaid
sequenceDiagram
    participant C as Client
    participant M as Middleware
    participant H as PostHandler
    participant U as PostUseCase
    participant R as PostRepository

    C->>M: POST /posts/{id}/publish
    M->>M: check access token
    M->>H: request with user ID
    H->>U: PublishPost(userID, id)
    U->>R: GetPostByID(id)
    R-->>U: post
    U->>U: is the user the author? still a draft?
    U->>R: UpdatePost(post)
    R-->>U: ok
    U-->>H: ok
    H-->>C: 204 No Content
```

### Adding a database

1. Implement the five repository interfaces from `internal/domain`.
2. Return `domain.ErrNotFound` and `domain.ErrAlreadyExists` where they apply.
3. Select it in `newStorage` in `cmd/main.go`, and add its setting to `internal/config`.

## Project layout

```
.
├── cmd/
│   ├── main.go                  # entry point: storage setup and routes
│   └── main_test.go             # API tests through the router
├── internal/
│   ├── config/
│   │   └── config.go            # settings from .env and the environment
│   ├── domain/                  # entities and repository interfaces
│   │   ├── user.go
│   │   ├── post.go
│   │   ├── comment.go
│   │   ├── like.go
│   │   └── refresh_token.go
│   ├── usecase/                 # business rules
│   │   ├── auth_usecase.go
│   │   ├── user_usecase.go
│   │   ├── post_usecase.go
│   │   ├── comment_usecase.go
│   │   ├── like_usecase.go
│   │   └── usecase_test.go
│   └── adapter/
│       ├── http/                # requests and responses
│       │   ├── auth.go
│       │   ├── user_handler.go
│       │   ├── post_handler.go
│       │   ├── comment_handler.go
│       │   ├── like_handler.go
│       │   ├── middleware.go    # login check
│       │   └── common.go        # JSON and error helpers
│       └── repository/          # one folder per storage
│           ├── in_memory/
│           ├── mongo/
│           └── postgres/        # includes schema.sql
├── api.http                     # end-to-end requests
├── docker-compose.yml           # local MongoDB and PostgreSQL
├── .env.example
└── go.mod
```

## API

Protected requests need `Authorization: Bearer <access_token>`.

| Method | Path | Access |
|---|---|---|
| POST | `/users` | Public (register) |
| GET | `/users/{id}` | Public |
| PUT, DELETE | `/users/{id}` | Own account |
| POST | `/auth/login` | Public |
| POST | `/auth/refresh`, `/auth/logout` | Refresh token in body |
| GET | `/posts?limit=20&after=<post ID>` | Public (published only) |
| GET | `/posts/{id}` | Public; drafts for the author only |
| POST | `/posts` | Logged in |
| PUT, DELETE | `/posts/{id}` | Author |
| POST | `/posts/{id}/publish` | Author |
| GET | `/posts/{id}/comments` | Public |
| POST | `/posts/{id}/comments` | Logged in |
| DELETE | `/comments/{id}` | Comment author |
| POST, DELETE | `/posts/{id}/likes` | Logged in |

Request bodies:

| Request | JSON fields |
|---|---|
| Register | `username`, `email`, `password` (8 to 72 bytes) |
| Update user | `username`, `email` |
| Login | `username`, `password` |
| Refresh, logout | `refresh_token` |
| Create post | `title`, `content` |
| Update post | `title`, `content`, optional `version` |
| Add comment | `content` |

Access tokens last 15 minutes. Refresh tokens last 7 days and work once; reusing
one ends that login. Published posts cannot be deleted, and only published posts
can be commented on or liked.

`GET /posts` returns 20 posts by default and at most 100, oldest first. For the
next page, pass the last post's ID as `after`.

Each post has a `version`. Send it with an update to get 409 instead of
overwriting a newer change. Login allows 10 attempts per minute per IP.

## Tests

```sh
go test ./...
```

Database tests are skipped unless you point them at a server:

```sh
docker compose up -d
MONGO_TEST_URI=mongodb://localhost:27017 \
POSTGRES_TEST_URI='postgres://app:app@localhost:5432/small_backend?sslmode=disable' \
go test ./...
```

For an end-to-end walkthrough, start the server and send the requests in
`api.http` from top to bottom with the VS Code REST Client extension.

## Before deploying

- Set a fixed `JWT_SECRET` and serve over HTTPS.
- The login rate limit is per process and uses the connection IP, so it needs
  changes behind a proxy or with several servers.
- Use database credentials other than the local ones in `docker-compose.yml`.
- Schema changes to existing PostgreSQL tables need a migration tool.
- Deleting a user keeps their posts, comments and likes.
