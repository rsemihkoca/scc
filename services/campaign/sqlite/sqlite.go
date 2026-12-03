// Package sqlite opens SQLite files. Every store of the service owns one file.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // pure Go driver, registers "sqlite"
)

// Mode says whether a store may be written.
type Mode int

const (
	ReadWrite Mode = iota
	// ReadOnly makes every write fail inside SQLite, not only by convention.
	ReadOnly
)

// Open opens the file at path. Use ":memory:" only in tests.
func Open(path string, mode Mode) (*sql.DB, error) {
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	switch mode {
	case ReadOnly:
		dsn += "&mode=ro&_pragma=query_only(1)"
	case ReadWrite:
		if path != ":memory:" {
			dsn += "&_pragma=journal_mode(WAL)"
		}
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// One connection: SQLite serialises writes anyway, and ":memory:" must stay one database.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return db, nil
}

// CreateSchema runs a store's schema. Schemas use CREATE ... IF NOT EXISTS, so this is safe on every start.
func CreateSchema(ctx context.Context, db *sql.DB, schema string) error {
	_, err := db.ExecContext(ctx, schema)
	return err
}
