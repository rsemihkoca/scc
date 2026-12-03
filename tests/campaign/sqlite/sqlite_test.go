package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rsemihkoca/scc/services/campaign/sqlite"
)

func TestReadOnlyRejectsWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.db")
	rw, err := sqlite.Open(path, sqlite.ReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlite.CreateSchema(context.Background(), rw, `CREATE TABLE IF NOT EXISTS t (v INTEGER)`); err != nil {
		t.Fatal(err)
	}
	rw.Close()

	ro, err := sqlite.Open(path, sqlite.ReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if _, err := ro.Exec(`INSERT INTO t VALUES (1)`); err == nil {
		t.Fatal("write on a read-only store succeeded")
	}
}

func TestCreateSchemaIsRepeatable(t *testing.T) {
	db, err := sqlite.Open(":memory:", sqlite.ReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	schema := `CREATE TABLE IF NOT EXISTS t (v INTEGER)`
	for range 2 {
		if err := sqlite.CreateSchema(context.Background(), db, schema); err != nil {
			t.Fatal(err)
		}
	}
}
