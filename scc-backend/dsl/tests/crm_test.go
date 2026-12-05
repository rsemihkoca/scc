package tests

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
	"github.com/rsemihkoca/scc/scc-backend/dsl/pipeline"
)

// The DSL is tested against the real CRM database (scc-db/crm, loaded by docker compose) through
// the read-only role the brief service uses. `make test` sets TEST_CRM_URL.

func crmDB(t *testing.T) *pgxpool.Pool {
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
	return db
}

// loadedAt is when the CRM data set was loaded. Its times were shifted to that moment, so rules
// evaluated "as of" it give exactly the counts the data was generated for.
func loadedAt(t *testing.T, db *pgxpool.Pool) time.Time {
	t.Helper()
	var at time.Time
	if err := db.QueryRow(context.Background(), `SELECT loaded_at FROM crm.snapshot`).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

// count runs a compiled query the way the service will: in a read-only transaction.
func count(t *testing.T, db *pgxpool.Pool, q pipeline.Result) compile.Counts {
	t.Helper()
	ctx := context.Background()
	sql, args := q.SQL()
	tx, err := db.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	var c compile.Counts
	if err := tx.QueryRow(ctx, sql, args...).Scan(&c.Total, &c.SMS, &c.Email, &c.Both); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	return c
}

// tenantCatalog is the tenant's real values, as the service will load them.
func tenantCatalog(t *testing.T, db *pgxpool.Pool) catalog.Catalog {
	t.Helper()
	read := func(col string) []string {
		rows, _ := db.Query(context.Background(), `SELECT DISTINCT `+col+` FROM crm.contacts`)
		vals, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return vals
	}
	return catalog.CRM(catalog.Values{Cities: read("city"), Countries: read("country"), Languages: read("language")})
}
