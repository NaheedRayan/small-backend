# Rules for this codebase

This repo is a template for Go backends. Follow these rules when changing it or
building a new project from it. See `README.md` for setup and the API.

## Layers

```
cmd/main.go                   wiring, routes, server
internal/config               all environment access
internal/domain               entities, repository interfaces, shared errors
internal/usecase              business rules
internal/adapter/http         handlers and middleware
internal/adapter/repository   one package per storage
```

- `domain` imports no other package in this project.
- `usecase` imports `domain` only. No HTTP or database code there.
- Handlers parse input, call a use case and write the response. Business and
  permission rules belong in the use case.
- Repositories store and load. They hold no business rules.
- `domain` types carry no JSON or database tags. Use request, response and row
  types in the adapters.

## Conventions

- **IDs:** UUIDv7, generated in the use case, never by the database.
- **Errors:** return named errors and match them with `errors.Is`. Repositories
  return `domain.ErrNotFound`, `domain.ErrAlreadyExists` and `domain.ErrConflict`.
  Map every new error to a status in `writeError` (`adapter/http/common.go`).
  Unknown errors must reach the client only as "internal server error".
- **Input:** use `decodeJSON` and `pathID`. Take the user from `currentUser`,
  never from the request body.
- **Concurrency:** updates to shared records check a version (see `Post`).
- **Lists:** filter and paginate in the database. No query per item.
- **Routes:** add them in `cmd/main.go`, using `login` when a token is required.
- **Config:** read settings in `internal/config` only, and add them to
  `.env.example`. Never commit `.env`.

## Database

- Hand-written SQL with `pgx`. No ORM.
- Pass values as `$1`, `$2`. Never build SQL from input.
- Change the schema with a new goose migration that has `Up` and `Down`
  sections. Never edit a migration that has already run.
- A repository interface change must be made in every storage package.

## Adding a feature

1. Entity and repository interface in `domain`.
2. Use case with its rules, and unit tests.
3. Migration and repositories, with tests against a real database.
4. Handler, routes, and a test in `cmd/main_test.go`.
5. Add the requests to `api.http` and the endpoints to `README.md`.

## Before finishing

```sh
gofmt -l cmd internal
go vet ./...
docker compose up -d
MONGO_TEST_URI=mongodb://localhost:27017 \
POSTGRES_TEST_URI='postgres://app:app@localhost:5432/small_backend?sslmode=disable' \
go test -race ./...
```

Database tests are **skipped** without these variables, so a passing plain
`go test ./...` does not prove the SQL works. Report what was not run.

## Known exceptions (do not copy)

- The "own account only" check for users is in the HTTP handler (`ownID`); it
  belongs in the use case.
- Deleting a user keeps their posts, comments and likes.
