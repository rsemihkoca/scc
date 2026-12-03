package customers

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/rsemihkoca/scc/services/campaign/sqlite"
)

//go:embed schema.sql
var schema string

// OpenForSeed opens the store writable and creates its schema. Only the seed writes here.
func OpenForSeed(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sqlite.Open(path, sqlite.ReadWrite)
	if err != nil {
		return nil, err
	}
	if err := sqlite.CreateSchema(ctx, db, schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Store reads customer data. It is opened read-only.
type Store struct {
	db *sql.DB
}

// Open opens the store read-only.
func Open(path string) (*Store, error) {
	db, err := sqlite.Open(path, sqlite.ReadOnly)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Brand returns the brand this store belongs to.
func (s *Store) Brand(ctx context.Context) (Brand, error) {
	var b Brand
	err := s.db.QueryRowContext(ctx, `SELECT id, name, sector, currency FROM brand`).
		Scan(&b.ID, &b.Name, &b.Sector, &b.Currency)
	return b, err
}

// CountCustomers returns how many customers the brand has.
func (s *Store) CountCustomers(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM customers`).Scan(&n)
	return n, err
}

// CountEvents returns how many events of the given type exist.
func (s *Store) CountEvents(ctx context.Context, t EventType) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE type = ?`, string(t)).Scan(&n)
	return n, err
}
