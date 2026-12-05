package tests

import (
	"encoding/json"
	"fmt"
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
			got := count(t, db, q)
			require.Equal(t, g.Want, compile.Counts{Total: got.Total, SMS: got.SMS, Email: got.Email}, g.Brief)
			require.LessOrEqual(t, got.Both, min(got.SMS, got.Email))
			require.GreaterOrEqual(t, got.Both, got.SMS+got.Email-got.Total)
		})
	}
}

func TestSameMeaningSameHash(t *testing.T) {
	env := pipeline.Env{Now: time.Now(), Catalog: catalog.CRM(catalog.Values{})}
	a := `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["İzmir","Ankara"]},{"kind":"signed_up","window":{"kind":"last_days","days":7}}],"channels":["sms","email"]}`
	b := `{"conditions":[{"kind":"signed_up","window":{"days":7,"kind":"last_days"}},{"kind":"attribute","field":"city","op":"in","values":["Ankara"," İzmir","Ankara"]}],"channels":[]}`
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

// Semantics that must hold on any data: "at least" includes the boundary, "fewer than 1" is
// "never", "less than" includes people who spent nothing.
func TestOperatorSemantics(t *testing.T) {
	db := crmDB(t)
	env := pipeline.Env{Now: loadedAt(t, db), Location: time.UTC, Catalog: tenantCatalog(t, db)}
	total := func(c string) int64 {
		q, err := pipeline.Run([]byte(`{"conditions":[`+c+`],"channels":[]}`), env)
		require.NoError(t, err, c)
		return count(t, db, q).Total
	}
	spend := func(op string, v int) string {
		return fmt.Sprintf(`{"kind":"spend","category":"any","window":{"kind":"last_days","days":365},"amount":{"kind":"%s","value":%d}}`, op, v)
	}
	purchase := func(times string) string {
		return `{"kind":"event","event":"purchase","category":"any","window":{"kind":"last_days","days":30},"times":` + times + `}`
	}
	all := total(`{"kind":"attribute","field":"gender","op":"in","values":["female","male","unspecified"]}`)

	require.Equal(t, total(purchase(`{"kind":"never"}`)), total(purchase(`{"kind":"fewer_than","count":1}`)))
	require.Equal(t, all, total(purchase(`{"kind":"never"}`))+total(purchase(`{"kind":"at_least","count":1}`)))
	require.Equal(t, all, total(spend("more_than", 5000))+total(spend("at_most", 5000)))
	require.Equal(t, all, total(spend("at_least", 5000))+total(spend("less_than", 5000)))
	require.GreaterOrEqual(t, total(spend("at_least", 5000)), total(spend("more_than", 5000)))
}
