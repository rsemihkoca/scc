// Package consent holds channel permissions. Only the consent service writes them.
package consent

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
const FileName = "consents.db"

// Migrations returns the schema migrations of this store.
func Migrations() fs.FS { sub, _ := fs.Sub(migrations, "migrations"); return sub }

// Open opens the store and applies migrations.
func Open(ctx context.Context, path string) (*sql.DB, error) {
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
