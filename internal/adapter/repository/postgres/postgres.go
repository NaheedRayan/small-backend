// Package postgres implements the domain repositories on PostgreSQL.
package postgres

import (
	"context"
	_ "embed"
	"errors"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

// Connect opens a pool and checks that the server answers.
func Connect(ctx context.Context, uri string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, uri)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Migrate creates missing tables. It does not alter existing ones.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, schema)
	return err
}

// translate turns driver errors into domain errors.
func translate(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "23505": // unique_violation
		return domain.ErrAlreadyExists
	}
	return err
}

// execOne runs a statement that must affect a row.
func execOne(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) error {
	tag, err := pool.Exec(ctx, sql, args...)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func countByPost(ctx context.Context, pool *pgxpool.Pool, sql string, postIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	rows, err := pool.Query(ctx, sql, postIDs)
	if err != nil {
		return nil, err
	}
	counts := make(map[uuid.UUID]int, len(postIDs))
	var id uuid.UUID
	var total int
	_, err = pgx.ForEachRow(rows, []any{&id, &total}, func() error {
		counts[id] = total
		return nil
	})
	return counts, err
}

func queryOne[T any](ctx context.Context, pool *pgxpool.Pool, scan func(pgx.Row) (*T, error), sql string, args ...any) (*T, error) {
	item, err := scan(pool.QueryRow(ctx, sql, args...))
	if err != nil {
		return nil, translate(err)
	}
	return item, nil
}

func queryAll[T any](ctx context.Context, pool *pgxpool.Pool, scan func(pgx.Row) (*T, error), sql string, args ...any) ([]*T, error) {
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*T, error) { return scan(row) })
}
