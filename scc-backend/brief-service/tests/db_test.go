package tests

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/tests/testdb"
)

// freshDB: a new database from the given init files (scc-db/<db>/init/...), dropped at the end.
func freshDB(t *testing.T, initFiles ...string) *pgxpool.Pool { return testdb.Fresh(t, initFiles...) }
