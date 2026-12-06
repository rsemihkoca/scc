// Package briefdb runs go-jet statements on the brief database through pgx (D34: no SQL is written
// by hand). The table types in briefdb/table are generated from the database (`make brief-gen`).
package briefdb

import (
	"context"

	pg "github.com/go-jet/jet/v2/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Querier is a pool or a transaction.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Statement is any jet statement.
type Statement interface{ Sql() (string, []any) }

// Named selects columns under their own names ("id", not "briefs.id"), so rows map onto structs by
// their `db` tags.
func Named(cols ...pg.Column) []pg.Projection {
	out := make([]pg.Projection, len(cols))
	for i, c := range cols {
		out[i] = c.AS(c.Name())
	}
	return out
}

// Select is SELECT of a column list (Jet's SELECT takes the first projection apart).
func Select(cols []pg.Projection) pg.SelectStatement { return pg.SELECT(cols[0], cols[1:]...) }

// One reads exactly one row into T (pgx.ErrNoRows if there is none).
func One[T any](ctx context.Context, q Querier, s Statement) (T, error) {
	sql, args := s.Sql()
	rows, _ := q.Query(ctx, sql, args...)
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
}

// All reads every row into T; an empty result is an empty slice, never nil.
func All[T any](ctx context.Context, q Querier, s Statement) ([]T, error) {
	sql, args := s.Sql()
	rows, _ := q.Query(ctx, sql, args...)
	out, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if out == nil {
		out = []T{}
	}
	return out, err
}

// Scan reads one row into dest (pgx.ErrNoRows if there is none).
func Scan(ctx context.Context, q Querier, s Statement, dest ...any) error {
	sql, args := s.Sql()
	return q.QueryRow(ctx, sql, args...).Scan(dest...)
}

// Exec runs a statement and returns how many rows it changed.
func Exec(ctx context.Context, q Querier, s Statement) (int64, error) {
	sql, args := s.Sql()
	tag, err := q.Exec(ctx, sql, args...)
	return tag.RowsAffected(), err
}
