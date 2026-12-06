package tests

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/pipeline"
	"github.com/rsemihkoca/scc/scc-backend/dsl/validate"
)

// Every input here must be rejected, at the stage and with the code given. When a new bad output
// shows up (from the LLM or a user), add it here first, then the check that rejects it.
func TestRejectedRules(t *testing.T) {
	cond := func(c string) string { return `{"conditions":[` + c + `],"channels":[]}` }
	event := func(window, times string) string {
		return cond(`{"kind":"event","event":"purchase","category":"any","window":` + window + `,"times":` + times + `}`)
	}
	last30, once := `{"kind":"last_days","days":30}`, `{"kind":"at_least","count":1}`
	vocab := catalog.CRM(catalog.Values{Cities: []string{"İstanbul", "Ankara"}})

	cases := []struct {
		name  string
		input string
		stage issue.Stage
		code  issue.Code
	}{
		// decode: is it JSON of the right shape?
		{"not JSON", `hello`, issue.StageDecode, issue.Malformed},
		{"SQL instead of a rule", `SELECT * FROM crm.contacts`, issue.StageDecode, issue.Malformed},
		{"unknown top-level field", `{"conditions":[],"channels":[],"sql":"DELETE FROM crm.contacts"}`, issue.StageDecode, issue.Malformed},
		{"two JSON values", `{"conditions":[],"channels":[]} {}`, issue.StageDecode, issue.Malformed},
		{"a stray closing brace", `{"conditions":[],"channels":[]}}`, issue.StageDecode, issue.Malformed},
		{"too large", `{"conditions":[],"channels":[],"x":"` + strings.Repeat("a", pipeline.MaxInputBytes) + `"}`, issue.StageDecode, issue.TooLarge},

		// schema: does every condition match its kind?
		{"unknown kind", cond(`{"kind":"raw_sql","sql":"DROP TABLE crm.contacts"}`), issue.StageSchema, issue.UnknownKind},
		{"field of another kind", cond(`{"kind":"event","event":"purchase","category":"any","window":` + last30 + `,"times":` + once + `,"values":["x"]}`), issue.StageSchema, issue.BadCondition},
		{"null instead of a window", event(`null`, once), issue.StageSchema, issue.BadCondition},
		{"missing window", cond(`{"kind":"event","event":"purchase","category":"any","times":` + once + `}`), issue.StageSchema, issue.BadCondition},
		{"unknown window kind", event(`{"kind":"forever"}`, once), issue.StageSchema, issue.BadCondition},
		{"unknown occurrence kind", event(last30, `{"kind":"sometimes"}`), issue.StageSchema, issue.BadCondition},
		{"column outside the whitelist", cond(`{"kind":"attribute","field":"email","op":"in","values":["a@b.c"]}`), issue.StageSchema, issue.BadEnum},
		{"identifier injection in field", cond(`{"kind":"attribute","field":"city; DROP TABLE crm.contacts","op":"in","values":["x"]}`), issue.StageSchema, issue.BadEnum},
		{"unknown operator", cond(`{"kind":"attribute","field":"city","op":"like","values":["%"]}`), issue.StageSchema, issue.BadEnum},
		{"unknown event", cond(`{"kind":"event","event":"refund","category":"any","window":` + last30 + `,"times":` + once + `}`), issue.StageSchema, issue.BadEnum},
		{"null category", cond(`{"kind":"event","event":"purchase","category":null,"window":` + last30 + `,"times":` + once + `}`), issue.StageSchema, issue.BadCondition},
		{"unknown category", cond(`{"kind":"event","event":"purchase","category":"shoes","window":` + last30 + `,"times":` + once + `}`), issue.StageSchema, issue.BadEnum},
		{"unknown period", event(`{"kind":"calendar","period":"ramadan"}`, once), issue.StageSchema, issue.BadEnum},
		{"unknown gender", cond(`{"kind":"attribute","field":"gender","op":"in","values":["robot"]}`), issue.StageSchema, issue.BadEnum},
		{"unknown channel", `{"conditions":[],"channels":["push"]}`, issue.StageSchema, issue.BadEnum},
		{"wrong type", event(`{"kind":"last_days","days":"thirty"}`, once), issue.StageSchema, issue.BadCondition},

		// semantic: does the rule make sense?
		{"zero days", event(`{"kind":"last_days","days":0}`, once), issue.StageSemantic, issue.OutOfRange},
		{"ten thousand days", event(`{"kind":"last_days","days":10000}`, once), issue.StageSemantic, issue.OutOfRange},
		{"at least zero times", event(last30, `{"kind":"at_least","count":0}`), issue.StageSemantic, issue.OutOfRange},
		{"dates the wrong way round", event(`{"kind":"between","from":"2026-11-30","to":"2026-11-01"}`, once), issue.StageSemantic, issue.Contradiction},
		{"not a date", event(`{"kind":"between","from":"30/11/2026","to":"2026-12-01"}`, once), issue.StageSemantic, issue.OutOfRange},
		{"window in the future", event(`{"kind":"between","from":"2099-01-01","to":"2099-02-01"}`, once), issue.StageSemantic, issue.OutOfRange},
		{"age min above max", cond(`{"kind":"age","range":{"kind":"between","min":40,"max":30}}`), issue.StageSemantic, issue.Contradiction},
		{"age 500", cond(`{"kind":"age","range":{"kind":"at_least","years":500}}`), issue.StageSemantic, issue.OutOfRange},
		{"negative spend", cond(`{"kind":"spend","category":"any","window":{"kind":"ever"},"amount":{"kind":"more_than","value":-1}}`), issue.StageSemantic, issue.OutOfRange},
		{"less than zero TL", cond(`{"kind":"spend","category":"any","window":{"kind":"ever"},"amount":{"kind":"less_than","value":0}}`), issue.StageSemantic, issue.OutOfRange},
		{"no values", cond(`{"kind":"attribute","field":"city","op":"in","values":[]}`), issue.StageSemantic, issue.EmptyValues},
		{"city not in the tenant's data", cond(`{"kind":"attribute","field":"city","op":"in","values":["Istanbul"]}`), issue.StageSemantic, issue.UnknownValue},
		{"city required and excluded", cond(`{"kind":"attribute","field":"city","op":"in","values":["Ankara"]},{"kind":"attribute","field":"city","op":"not_in","values":["Ankara"]}`), issue.StageSemantic, issue.Contradiction},
		{"bought in 7 days, never in 30", cond(`{"kind":"event","event":"purchase","category":"any","window":{"kind":"last_days","days":7},"times":` + once + `},` +
			`{"kind":"event","event":"purchase","category":"any","window":` + last30 + `,"times":{"kind":"never"}}`), issue.StageSemantic, issue.Contradiction},
		{"bought makeup, never bought anything", cond(`{"kind":"event","event":"purchase","category":"makeup","window":` + last30 + `,"times":` + once + `},` +
			`{"kind":"event","event":"purchase","category":"any","window":{"kind":"ever"},"times":{"kind":"never"}}`), issue.StageSemantic, issue.Contradiction},
		{"spent over 500, never bought", cond(`{"kind":"spend","category":"any","window":` + last30 + `,"amount":{"kind":"more_than","value":500}},` +
			`{"kind":"event","event":"purchase","category":"any","window":` + last30 + `,"times":{"kind":"never"}}`), issue.StageSemantic, issue.Contradiction},
		{"aged 0 or older (filters nothing)", cond(`{"kind":"age","range":{"kind":"at_least","years":0}}`), issue.StageSemantic, issue.Tautology},
		{"signed up ever (filters nothing)", cond(`{"kind":"signed_up","window":{"kind":"ever"}}`), issue.StageSemantic, issue.Tautology},
		{"spent at least 0 TL (filters nothing)", cond(`{"kind":"spend","category":"any","window":{"kind":"ever"},"amount":{"kind":"at_least","value":0}}`), issue.StageSemantic, issue.Tautology},
		{"two cities that cannot both hold", cond(`{"kind":"attribute","field":"city","op":"in","values":["İstanbul"]},{"kind":"attribute","field":"city","op":"in","values":["Ankara"]}`), issue.StageSemantic, issue.Contradiction},
		{"3+ purchases, fewer than 2", cond(`{"kind":"event","event":"purchase","category":"any","window":` + last30 + `,"times":{"kind":"at_least","count":3}},` +
			`{"kind":"event","event":"purchase","category":"any","window":` + last30 + `,"times":{"kind":"fewer_than","count":2}}`), issue.StageSemantic, issue.Contradiction},
		{"bought, fewer than 1 time", cond(`{"kind":"event","event":"purchase","category":"any","window":` + last30 + `,"times":` + once + `},` +
			`{"kind":"event","event":"purchase","category":"any","window":{"kind":"ever"},"times":{"kind":"fewer_than","count":1}}`), issue.StageSemantic, issue.Contradiction},
		{"empty object is not everyone", `{}`, issue.StageSchema, issue.BadCondition},
		{"missing amount value", cond(`{"kind":"spend","category":"any","window":{"kind":"ever"},"amount":{"kind":"more_than"}}`), issue.StageSchema, issue.BadCondition},
		{"null amount value", cond(`{"kind":"spend","category":"any","window":{"kind":"ever"},"amount":{"kind":"more_than","value":null}}`), issue.StageSchema, issue.BadCondition},
		{"age without years", cond(`{"kind":"age","range":{"kind":"at_most"}}`), issue.StageSchema, issue.BadCondition},
		{"same filter twice", cond(`{"kind":"signed_up","window":{"kind":"last_days","days":7}},{"kind":"signed_up","window":{"kind":"last_days","days":7}}`), issue.StageSemantic, issue.DuplicateFilter},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := pipeline.Run([]byte(c.input), pipeline.Env{Now: time.Now(), Catalog: vocab})
			var invalid *issue.InvalidError
			require.ErrorAs(t, err, &invalid)
			require.NotEmpty(t, invalid.Issues)
			require.Equal(t, c.stage, invalid.Issues[0].Stage, invalid.Error())
			require.Contains(t, invalid.Codes(), c.code, invalid.Error())
		})
	}
}

// Not contradictions: a person may have bought in the last 30 days but not in the last 7.
func TestDifferentWindowsAreNotAContradiction(t *testing.T) {
	in := `{"conditions":[` +
		`{"kind":"event","event":"purchase","category":"any","window":{"kind":"last_days","days":30},"times":{"kind":"at_least","count":1}},` +
		`{"kind":"event","event":"purchase","category":"any","window":{"kind":"last_days","days":7},"times":{"kind":"never"}}],"channels":[]}`
	_, err := pipeline.Run([]byte(in), pipeline.Env{Now: time.Now(), Catalog: catalog.CRM(catalog.Values{})})
	require.NoError(t, err)
}

// All of a stage's problems come back together, so one retry can fix them all.
func TestAllIssuesOfAStageAreReported(t *testing.T) {
	in := `{"conditions":[{"kind":"age","range":{"kind":"between","min":-1,"max":500}},{"kind":"signed_up","window":{"kind":"last_days","days":0}}],"channels":[]}`
	_, err := pipeline.Run([]byte(in), pipeline.Env{Now: time.Now(), Catalog: catalog.CRM(catalog.Values{})})
	var invalid *issue.InvalidError
	require.ErrorAs(t, err, &invalid)
	require.Len(t, invalid.Issues, 3)
}

// The two lists are the answer to "what do we check?": every check has a name, in one list only.
func TestEveryValidatorIsNamedOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, v := range append(append([]validate.Validator{}, validate.SchemaChecks...), validate.SemanticChecks...) {
		require.NotEmpty(t, v.Name())
		require.False(t, seen[v.Name()], v.Name())
		seen[v.Name()] = true
	}
}
