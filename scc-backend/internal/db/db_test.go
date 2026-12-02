package db

import (
	"context"
	"path/filepath"
	"testing"
	"testing/fstest"
)

var testMigrations = fstest.MapFS{
	"0001_a.sql": {Data: []byte(`CREATE TABLE a (id INTEGER PRIMARY KEY);`)},
	"0002_b.sql": {Data: []byte(`CREATE TABLE b (id INTEGER PRIMARY KEY);`)},
}

func TestMigrateIsIdempotent(t *testing.T) {
	d, err := Open(":memory:", false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for i := 0; i < 2; i++ {
		if err := Migrate(context.Background(), d, testMigrations); err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("applied = %d, err %v; want 2", n, err)
	}
}

func TestReadOnlyRejectsWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.db")
	rw, err := Open(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(context.Background(), rw, testMigrations); err != nil {
		t.Fatal(err)
	}
	rw.Close()

	ro, err := Open(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if _, err := ro.Exec(`INSERT INTO a(id) VALUES (1)`); err == nil {
		t.Fatal("write on read-only handle succeeded")
	}
	var n int
	if err := ro.QueryRow(`SELECT COUNT(*) FROM a`).Scan(&n); err != nil {
		t.Fatalf("read failed: %v", err)
	}
}
