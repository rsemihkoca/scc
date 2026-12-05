package tests

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rsemihkoca/scc/scc-backend/dsl"
)

// Golden briefs: a marketer's brief, the rule it should become, and the audience that rule must
// give on the seeded CRM. The rule half is the target for the LLM's prompt tests (brief -> rule);
// here we test the other half (rule -> SQL -> counts). Add a case for every new kind of brief.
type golden struct {
	ID    string             `json:"id"`
	Brief string             `json:"brief"`
	Rule  json.RawMessage    `json:"rule"`
	Want  dsl.AudienceCounts `json:"want"`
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
	env := dsl.Env{Now: loadedAt(t, db), Location: time.UTC, Vocabulary: vocabulary(t, db)}

	for _, g := range goldens(t) {
		t.Run(g.ID, func(t *testing.T) {
			q, err := dsl.Compile(g.Rule, env)
			require.NoError(t, err)
			require.Equal(t, g.Want, count(t, db, q), g.Brief)
		})
	}
}

func TestSameMeaningSameHash(t *testing.T) {
	env := dsl.Env{Now: time.Now()}
	a := `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["İzmir","Ankara"]},{"kind":"signed_up","within_days":7}],"channels":["sms","email"]}`
	b := `{"conditions":[{"kind":"signed_up","within_days":7},{"kind":"attribute","field":"city","op":"in","values":["Ankara"," İzmir","Ankara"]}],"channels":[]}`
	qa, err := dsl.Compile([]byte(a), env)
	require.NoError(t, err)
	qb, err := dsl.Compile([]byte(b), env)
	require.NoError(t, err)
	require.Equal(t, qa.Hash, qb.Hash)
}

func TestEmptyRuleIsEveryoneWithAWarning(t *testing.T) {
	q, err := dsl.Compile([]byte(`{"conditions":[],"channels":[]}`), dsl.Env{Now: time.Now()})
	require.NoError(t, err)
	require.Len(t, q.Warnings, 1)
}
