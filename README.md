<div align="center">

# small-backend

**A clean, tested starting point for Go backends.**

Layered architecture, JWT login, PostgreSQL or MongoDB, and rules your AI agent can follow.

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](#contributing)

[Why this template](#why-this-template) ·
[Quick start](#quick-start) ·
[Structure](#project-structure) ·
[Architecture](#architecture) ·
[API](#api) ·
[Use as a template](#use-it-as-a-template) ·
[AI agents](#working-with-ai-agents)

</div>

---

Every new backend needs the same groundwork: a sensible structure, login, a
database, migrations and tests. This repo has that groundwork in place, shown
through a small blog API with users, posts, comments and likes. Keep the
foundation and replace the blog with your own idea.

## Features

- **Layered design.** Business rules know nothing about HTTP or the database.
- **Login built in.** Short-lived JWT access tokens, with refresh tokens that work
  once and end the session if reused.
- **Swappable storage.** PostgreSQL, MongoDB or in-memory, chosen by one setting.
- **Plain SQL.** `pgx` with hand-written queries and [goose](https://github.com/pressly/goose) migrations. No ORM.
- **Safe updates.** Versioned posts, so a stale write gets a 409 instead of
  overwriting newer changes.
- **Sensible server defaults.** Timeouts, graceful shutdown, body size limits and a
  login rate limit.
- **Tested.** Unit, API and real-database tests, plus requests you can click through.
- **Ready for AI agents.** [`AGENTS.md`](AGENTS.md) spells out the conventions.

## Why this template?

Getting CRUD to work is the easy part. The hard part is what shows up later: rules
tangled into handlers, stolen tokens, lost updates, lists that slow down. Those
are solved here, in code small enough to read in one sitting.

Here, a "quick CRUD app" means handlers that query the database directly, with a
basic JWT login.

| | Quick CRUD app | small-backend |
|---|:---:|:---:|
| **Clean architecture** | | |
| Dependencies point inward: `domain` knows nothing about HTTP, SQL or JSON | ❌ | ✅ |
| Change the database without touching a business rule | ❌ | ✅ |
| Test business rules in memory, with no server, Docker or mocking library | ❌ | ✅ |
| Plain constructors in one `main.go`; no DI framework, no ORM | ✅ | ✅ |
| **Security** | | |
| Refresh tokens work once; replaying a used one ends that login | ❌ | ✅ |
| Refresh tokens are stored only as hashes, so a leaked database exposes no usable ones | ❌ | ✅ |
| Login gives the same error, in similar time, for an unknown user or wrong password | ❌ | ✅ |
| Access tokens stop working as soon as the account is deleted | ❌ | ✅ |
| Unknown errors are logged, never shown to the client | ❌ | ✅ |
| **Correct under load** | | |
| Two people edit the same post: the stale write gets a 409, not a silent overwrite | ❌ | ✅ |
| Double-clicking "like" can't count twice: the database enforces it | ❌ | ✅ |
| Page 1,000 costs about the same as page 1: cursors, not `OFFSET` | ❌ | ✅ |
| Like and comment counts take one query each per page, not one per post | ❌ | ✅ |
| Timeouts, body size limits and graceful shutdown | ❌ | ✅ |
| **Working on it** | | |
| `git clone`, `go run`, done: no database needed to try it | ❌ | ✅ |
| The same rules guide people and AI agents ([`AGENTS.md`](AGENTS.md)) | ❌ | ✅ |

**Not included:** roles, metrics, CI and an app Dockerfile. Add what your project
needs. For a throwaway script or a single endpoint, this is more structure than
you need.

## Quick start

You only need [Go](https://go.dev/dl/) (version in [`go.mod`](go.mod)). With no
configuration, data is kept in memory.

```sh
git clone https://github.com/NaheedRayan/small-backend.git
cd small-backend
go run cmd/main.go
```

In another terminal, create a user and log in:

```sh
curl -X POST localhost:3000/users \
  -d '{"username":"amy","email":"amy@example.com","password":"password123"}'

curl -X POST localhost:3000/auth/login \
  -d '{"username":"amy","password":"password123"}'
```

Then use the `access_token` from the response:

```sh
curl -X POST localhost:3000/posts \
  -H "Authorization: Bearer <access_token>" \
  -d '{"title":"Hello","content":"My first post"}'
```

### With a database

This needs Docker. `.env.example` is set up for the local MongoDB; see
[Configuration](#configuration) for PostgreSQL.

```sh
cp .env.example .env          # then set JWT_SECRET
docker compose up -d mongo
go run cmd/main.go
```

Run commands from the project root so that `.env` is found.

## Project structure

```
small-backend/
├── cmd/
│   ├── main.go               # starts here: picks storage, sets up routes, runs the server
│   └── main_test.go          # tests the API through the real router
│
├── internal/
│   ├── domain/               # what the app is about: User, Post, Comment, Like
│   ├── usecase/              # what the app does: the business rules
│   ├── adapter/
│   │   ├── http/             # talks to clients: handlers, middleware, errors
│   │   └── repository/       # talks to storage, one folder each
│   │       ├── in_memory/    #   no setup, used by the quick start and tests
│   │       ├── mongo/        #   MongoDB
│   │       └── postgres/     #   PostgreSQL, with SQL files in migrations/
│   └── config/               # reads settings from .env and the environment
│
├── api.http                  # ready-made requests to click through
├── docker-compose.yml        # local MongoDB and PostgreSQL
├── .env.example              # settings to copy into .env
├── AGENTS.md                 # rules for AI agents and contributors
└── CLAUDE.md                 # points Claude Code to AGENTS.md
```

**Where does my code go?**

| I want to... | Look in |
|---|---|
| Add a new kind of data | `internal/domain` |
| Add or change a rule, such as "only the author can edit" | `internal/usecase` |
| Change what a request or response looks like | `internal/adapter/http` |
| Change a query | `internal/adapter/repository` |
| Change a PostgreSQL table | `internal/adapter/repository/postgres/migrations` |
| Add a URL | `cmd/main.go` |
| Add a setting | `internal/config` |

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

<details>
<summary><b>Follow a request step by step</b></summary>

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

</details>

<details>
<summary><b>Adding another database</b></summary>

1. Implement the five repository interfaces from `internal/domain`.
2. Return `domain.ErrNotFound`, `domain.ErrAlreadyExists` and `domain.ErrConflict` where they apply.
3. Select it in `newStorage` in `cmd/main.go`, and add its setting to `internal/config`.

</details>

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

## IDs and ordering

Every ID is a UUIDv7 created in the use case, so IDs work the same in every
storage. MongoDB stores it in `_id` as a native UUID (BSON Binary, subtype 4)
instead of the default `ObjectId`; PostgreSQL uses its `uuid` type.

A UUIDv7 starts with a timestamp, so sorting by ID sorts by creation time:

| Order | MongoDB sort | PostgreSQL | Next page |
|---|---|---|---|
| Oldest first (used here) | `{_id: 1}` | `ORDER BY id` | IDs greater than `after` |
| Newest first | `{_id: -1}` | `ORDER BY id DESC` | IDs less than `after` |

To switch, change the sort and the page filter together, in every storage package.
In `mongosh`, look up a document with `UUID("...")`; a plain string won't match.

## Database migrations

PostgreSQL tables are managed with [goose](https://github.com/pressly/goose).
Files are in `internal/adapter/repository/postgres/migrations/`, and the server
applies pending ones at startup.

```sh
DIR=internal/adapter/repository/postgres/migrations
DB='postgres://app:app@localhost:5432/small_backend?sslmode=disable'
GOOSE='go run github.com/pressly/goose/v3/cmd/goose@v3.30.2'

$GOOSE -dir $DIR -s create add_something sql   # new numbered file
$GOOSE -dir $DIR postgres "$DB" status
$GOOSE -dir $DIR postgres "$DB" down           # undo the latest one
```

These commands are for `sh`, `bash` or `zsh`. In `zsh`, write `${=GOOSE}` in
place of `$GOOSE`. Never edit a migration that has run somewhere; add a new one.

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

## Use it as a template

| Foundation: keep | Example: replace |
|---|---|
| Layered layout and dependency rules | Posts, comments, likes |
| Login, refresh tokens, middleware | Their tables and routes |
| Config, migrations, server setup | `api.http` |
| Error handling and testing style | |

1. Copy the repo without its history:
   ```sh
   git clone --depth 1 https://github.com/NaheedRayan/small-backend.git your-project
   cd your-project && rm -rf .git && git init
   ```
2. Change the module path (run from the project root, with your own path):
   ```sh
   NEW=github.com/you/your-project
   OLD=$(go list -m)
   go mod edit -module "$NEW"
   grep -rl "$OLD" --include='*.go' . | xargs perl -pi -e "s#\Q$OLD\E#$NEW#g"
   ```
3. Delete the storage you won't use, then run `go mod tidy`.
4. Replace the blog features and write your own first migration.
5. Update this README.

## Working with AI agents

[`AGENTS.md`](AGENTS.md) tells coding agents how this codebase works: the layer
rules, naming and error conventions, the steps for adding a feature, and the checks
to run before finishing. Claude Code picks it up through `CLAUDE.md`. With other
tools, ask the agent to follow `AGENTS.md`.

It is just as useful for people.

## Before deploying

This is a starting point, not a finished product.

- Set a fixed `JWT_SECRET` and serve over HTTPS.
- The login rate limit is per process and uses the connection IP, so it needs
  changes behind a proxy or with several servers.
- Use database credentials other than the local ones in `docker-compose.yml`.
- Back up the database before applying migrations to real data.
- Deleting a user keeps their posts, comments and likes.

## Contributing

Issues and pull requests are welcome. For a larger change, please open an issue
first. Follow [`AGENTS.md`](AGENTS.md), add tests, and make sure these pass:

```sh
gofmt -l cmd internal    # should print nothing
go vet ./...
go test -race ./...
```

## License

[MIT](LICENSE)
