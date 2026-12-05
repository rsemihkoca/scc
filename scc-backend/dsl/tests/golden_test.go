package tests

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
	"github.com/rsemihkoca/scc/scc-backend/dsl/pipeline"
)

// Golden briefs: a marketer's brief, the rule it should become, and the audience that rule must
// give on the seeded CRM. The rule half is the target for the LLM's prompt tests (brief -> rule);
// here we test the other half (rule -> SQL -> counts). Add a case for every new kind of brief.
type golden struct {
	ID    string          `json:"id"`
	Brief string          `json:"brief"`
	Rule  json.RawMessage `json:"rule"`
	Want  compile.Counts  `json:"want"`
}

func goldens(t *testing.T) []golden {
	t.Helper()
	raw, err := os.ReadFile("testdata/golden.json")
	require.NoError(t, err)
	var gs []golden
	require.NoError(t, json.Unmarshal(raw, &gs))
	return gs
}

func TestGoldenBriefsGiveTheirAudience(t *testing.T) {
	db := crmDB(t)
	env := pipeline.Env{Now: loadedAt(t, db), Location: time.UTC, Catalog: tenantCatalog(t, db)}

	for _, g := range goldens(t) {
		t.Run(g.ID, func(t *testing.T) {
			q, err := pipeline.Run(g.Rule, env)
			require.NoError(t, err)
			require.Equal(t, g.Want, count(t, db, q), g.Brief)
		})
	}
}

func TestSameMeaningSameHash(t *testing.T) {
	env := pipeline.Env{Now: time.Now(), Catalog: catalog.CRM(catalog.Values{})}
	a := `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["İzmir","Ankara"]},{"kind":"signed_up","within_days":7}],"channels":["sms","email"]}`
	b := `{"conditions":[{"kind":"signed_up","within_days":7},{"kind":"attribute","field":"city","op":"in","values":["Ankara"," İzmir","Ankara"]}],"channels":[]}`
	qa, err := pipeline.Run([]byte(a), env)
	require.NoError(t, err)
	qb, err := pipeline.Run([]byte(b), env)
	require.NoError(t, err)
	require.Equal(t, qa.Hash, qb.Hash)
}

func TestEmptyRuleIsEveryoneWithAWarning(t *testing.T) {
	q, err := pipeline.Run([]byte(`{"conditions":[],"channels":[]}`), pipeline.Env{Now: time.Now(), Catalog: catalog.CRM(catalog.Values{})})
	require.NoError(t, err)
	require.Len(t, q.Warnings, 1)
}
