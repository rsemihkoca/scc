// Package testdb gives tests real PostgreSQL databases: a fresh one built from the init SQL, or the
// CRM docker compose loaded. One place for both (the eval uses it too).
package testdb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Tests run against a real PostgreSQL (`make test` starts it). Each test gets its own new
// database, dropped at the end, built from the same init SQL the real databases use
// (scc-db/<db>/init/01-schema.sql), so the schema has one source.

var dbCounter atomic.Int64

// schemaDir is scc-db; `make test` mounts it at /scc-db.
func schemaDir() string {
	if d := os.Getenv("SCC_DB_DIR"); d != "" {
		return d
	}
	return "../../../scc-db"
}

// Fresh creates an empty database and applies the given init files, e.g. "brief/init/01-schema.sql".
func Fresh(t testing.TB, initFiles ...string) *pgxpool.Pool {
	t.Helper()
	admin := os.Getenv("TEST_DATABASE_URL")
	if admin == "" {
		t.Fatal("TEST_DATABASE_URL is not set: run the tests with `make test`")
	}
	ctx := context.Background()
	name := fmt.Sprintf("test_%d_%d", time.Now().UnixNano(), dbCounter.Add(1))

	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}

	cfg, err := pgxpool.ParseConfig(admin)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		if c, err := pgx.Connect(ctx, admin); err == nil {
			c.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
			c.Close(ctx)
		}
	})

	for _, f := range initFiles {
		sql, err := os.ReadFile(filepath.Join(schemaDir(), f))
		if err != nil {
			t.Fatal(err)
		}
		Exec(t, pool, string(sql))
	}
	return pool
}

func Exec(t testing.TB, db *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := db.Exec(context.Background(), sql); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

// CRM is the CRM database docker compose loaded, through the read-only role (TEST_CRM_URL), and
// the moment its data was loaded: the data's times are shifted to it, so rules evaluated as of
// that moment give exactly the counts the data was generated for.
func CRM(t testing.TB) (*pgxpool.Pool, time.Time) {
	t.Helper()
	url := os.Getenv("TEST_CRM_URL")
	if url == "" {
		t.Fatal("TEST_CRM_URL is not set: run the tests with `make test`")
	}
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	var loaded time.Time
	if err := db.QueryRow(context.Background(), `SELECT loaded_at FROM crm.snapshot`).Scan(&loaded); err != nil {
		t.Fatal(err)
	}
	return db, loaded
}

// CRMSender is the CRM through the sender role (TEST_CRM_SENDER_URL): the one that may read names.
func CRMSender(t testing.TB) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_CRM_SENDER_URL")
	if url == "" {
		t.Fatal("TEST_CRM_SENDER_URL is not set: run the tests with `make test`")
	}
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}
