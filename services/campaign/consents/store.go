package consents

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/rsemihkoca/scc/services/campaign/sqlite"
)

//go:embed schema.sql
var schema string

// Store reads and writes consents.
type Store struct {
	db *sql.DB
}

// Open opens the store and creates its schema.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.Open(path, sqlite.ReadWrite)
	if err != nil {
		return nil, err
	}
	if err := sqlite.CreateSchema(ctx, db, schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// DB is the raw handle, for the seed only (it stands in for the system that collects consents).
func (s *Store) DB() *sql.DB { return s.db }

// CountGranted returns how many customers granted the channel.
func (s *Store) CountGranted(ctx context.Context, ch Channel) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM consents WHERE channel = ? AND status = ?`, string(ch), string(Granted),
	).Scan(&n)
	return n, err
}
