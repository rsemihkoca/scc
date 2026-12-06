package tests

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rsemihkoca/scc/scc-backend/dsl/pipeline"
)

// A rule can only ever read. Three independent layers make sure of it; each is tested.

// 1. The compiler only builds SELECT statements, and values never enter the SQL text.
func TestCompiledQueryIsASelectWithBoundValues(t *testing.T) {
	db := crmDB(t)
	env := pipeline.Env{Now: time.Now(), Catalog: tenantCatalog(t, db)}
	for _, g := range goldens(t) {
		q, err := pipeline.Run(g.Rule, env)
		require.NoError(t, err)
		sql, args := q.SQL()
		require.True(t, strings.HasPrefix(strings.TrimSpace(sql), "SELECT"), sql)
		for _, word := range []string{"INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "CREATE", "TRUNCATE", "GRANT"} {
			require.NotRegexp(t, `\b`+word+`\b`, sql)
		}
		require.NotContains(t, sql, "İstanbul", "values must be parameters, not SQL text")
		if len(q.Rule.Conditions) > 0 {
			require.NotEmpty(t, args)
		}
	}
}

// 2. The dsl package has no way to write raw SQL: jet's Raw escape hatches are banned in its source.
func TestNoRawSQLInTheDSL(t *testing.T) {
	var files []string
	for _, dir := range []string{"rule", "catalog", "issue", "validate", "compile", "pipeline", "llmschema"} {
		fs, err := filepath.Glob(filepath.Join("..", dir, "*.go"))
		require.NoError(t, err)
		files = append(files, fs...)
	}
	require.NotEmpty(t, files)
	raw := regexp.MustCompile(`\bRaw[A-Za-z]*\(`)
	for _, f := range files {
		src, err := os.ReadFile(f)
		require.NoError(t, err)
		require.False(t, raw.Match(src), "%s uses jet's Raw: the DSL must not write SQL text", f)
	}
}

// 3. The database role the rules run as cannot write, even if a statement tried.
func TestRuleRoleCannotWrite(t *testing.T) {
	db := crmDB(t)
	_, err := db.Exec(context.Background(), `DELETE FROM crm.contacts WHERE id = -1`)
	require.Error(t, err)
	require.Regexp(t, `read-only transaction|permission denied`, err.Error()) // the role is read-only by default and has SELECT only
	_, err = db.Exec(context.Background(), `BEGIN READ WRITE; DELETE FROM crm.contacts WHERE id = -1; COMMIT`)
	require.ErrorContains(t, err, "permission denied", "even a read-write transaction cannot write: SELECT is the only grant")
}

// The audience role counts; it never sees who: names, emails, phones and addresses are not
// granted (a leaked or injected query cannot read personal data).
func TestRuleRoleCannotReadPersonalData(t *testing.T) {
	db := crmDB(t)
	for _, col := range []string{"first_name", "last_name", "email", "phone", "address"} {
		_, err := db.Exec(context.Background(), `SELECT `+col+` FROM crm.contacts LIMIT 1`)
		require.ErrorContains(t, err, "permission denied", col)
	}
	_, err := db.Exec(context.Background(), `SELECT city, birth_date FROM crm.contacts LIMIT 1`)
	require.NoError(t, err)
}
