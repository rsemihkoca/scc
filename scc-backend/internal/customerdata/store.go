// Package customerdata is the brand's customer data (profiles + events), owned by the data platform.
package customerdata

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"

	"github.com/rsemihkoca/scc/scc-backend/internal/db"
)

//go:embed migrations/*.sql
var migrations embed.FS

// FileName is the SQLite file of this store inside a cell's data directory.
const FileName = "customers.db"

// Migrations returns the schema migrations of this store.
func Migrations() fs.FS { sub, _ := fs.Sub(migrations, "migrations"); return sub }

// OpenRW opens the store for writing and applies migrations. Only the seed (standing in for the data platform) uses it.
func OpenRW(ctx context.Context, path string) (*sql.DB, error) {
	d, err := db.Open(path, false)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, d, Migrations()); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

// OpenRO opens the store read-only: the campaign code can never write customer data.
func OpenRO(path string) (*sql.DB, error) { return db.Open(path, true) }
