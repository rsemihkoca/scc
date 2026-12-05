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
	ev := func(fields string) string {
		return `{"conditions":[{"kind":"event",` + fields + `}],"channels":[]}`
	}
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
		{"too large", `{"conditions":[],"channels":[],"x":"` + strings.Repeat("a", pipeline.MaxInputBytes) + `"}`, issue.StageDecode, issue.TooLarge},

		// schema: does every condition match its kind?
		{"unknown kind", `{"conditions":[{"kind":"raw_sql","sql":"DROP TABLE crm.contacts"}],"channels":[]}`, issue.StageSchema, issue.UnknownKind},
		{"field of another kind", ev(`"event":"purchase","category":null,"within_days":null,"min_count":null,"negate":false,"values":["x"]`), issue.StageSchema, issue.BadCondition},
		{"column outside the whitelist", `{"conditions":[{"kind":"attribute","field":"email","op":"in","values":["a@b.c"]}],"channels":[]}`, issue.StageSchema, issue.BadEnum},
		{"identifier injection in field", `{"conditions":[{"kind":"attribute","field":"city; DROP TABLE crm.contacts","op":"in","values":["x"]}],"channels":[]}`, issue.StageSchema, issue.BadEnum},
		{"unknown operator", `{"conditions":[{"kind":"attribute","field":"city","op":"like","values":["%"]}],"channels":[]}`, issue.StageSchema, issue.BadEnum},
		{"unknown event", ev(`"event":"refund","category":null,"within_days":null,"min_count":null,"negate":false`), issue.StageSchema, issue.BadEnum},
		{"unknown category", ev(`"event":"purchase","category":"shoes","within_days":null,"min_count":null,"negate":false`), issue.StageSchema, issue.BadEnum},
		{"unknown gender", `{"conditions":[{"kind":"attribute","field":"gender","op":"in","values":["robot"]}],"channels":[]}`, issue.StageSchema, issue.BadEnum},
		{"unknown channel", `{"conditions":[],"channels":["push"]}`, issue.StageSchema, issue.BadEnum},
		{"wrong type", ev(`"event":"purchase","category":null,"within_days":"thirty","min_count":null,"negate":false`), issue.StageSchema, issue.BadCondition},

		// semantic: does the rule make sense?
		{"zero days", ev(`"event":"purchase","category":null,"within_days":0,"min_count":null,"negate":false`), issue.StageSemantic, issue.OutOfRange},
		{"ten thousand days", ev(`"event":"purchase","category":null,"within_days":10000,"min_count":null,"negate":false`), issue.StageSemantic, issue.OutOfRange},
		{"min_count zero", ev(`"event":"purchase","category":null,"within_days":null,"min_count":0,"negate":false`), issue.StageSemantic, issue.OutOfRange},
		{"age with no bound", `{"conditions":[{"kind":"age","min_age":null,"max_age":null}],"channels":[]}`, issue.StageSemantic, issue.OutOfRange},
		{"age min above max", `{"conditions":[{"kind":"age","min_age":40,"max_age":30}],"channels":[]}`, issue.StageSemantic, issue.Contradiction},
		{"negative spend", `{"conditions":[{"kind":"spend","over":-1,"category":null,"within_days":null}],"channels":[]}`, issue.StageSemantic, issue.OutOfRange},
		{"no values", `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":[]}],"channels":[]}`, issue.StageSemantic, issue.EmptyValues},
		{"city not in the tenant's data", `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["Istanbul"]}],"channels":[]}`, issue.StageSemantic, issue.UnknownValue},
		{"city required and excluded", `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["Ankara"]},{"kind":"attribute","field":"city","op":"not_in","values":["Ankara"]}],"channels":[]}`, issue.StageSemantic, issue.Contradiction},
		{"event required and excluded", `{"conditions":[` +
			`{"kind":"event","event":"cart_add","category":null,"within_days":30,"min_count":null,"negate":false},` +
			`{"kind":"event","event":"cart_add","category":null,"within_days":30,"min_count":null,"negate":true}],"channels":[]}`, issue.StageSemantic, issue.Contradiction},
		{"same filter twice", `{"conditions":[{"kind":"signed_up","within_days":7},{"kind":"signed_up","within_days":7}],"channels":[]}`, issue.StageSemantic, issue.DuplicateFilter},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := pipeline.Run([]byte(c.input), pipeline.Env{Now: time.Now(), Catalog: vocab})
			var invalid *issue.InvalidError
			require.ErrorAs(t, err, &invalid)
			require.NotEmpty(t, invalid.Issues)
			require.Equal(t, c.stage, invalid.Issues[0].Stage, invalid.Error())
			codes := []issue.Code{}
			for _, is := range invalid.Issues {
				codes = append(codes, is.Code)
			}
			require.Contains(t, codes, c.code, invalid.Error())
		})
	}
}

// All of a stage's problems come back together, so one retry can fix them all.
func TestAllIssuesOfAStageAreReported(t *testing.T) {
	in := `{"conditions":[{"kind":"age","min_age":-1,"max_age":500},{"kind":"signed_up","within_days":0}],"channels":[]}`
	_, err := pipeline.Run([]byte(in), pipeline.Env{Now: time.Now(), Catalog: catalog.CRM(catalog.Values{})})
	var invalid *issue.InvalidError
	require.ErrorAs(t, err, &invalid)
	require.Len(t, invalid.Issues, 3)
}

// The registry is the answer to "what do we check?": every validator has a name and a stage.
func TestEveryValidatorIsNamedAndStaged(t *testing.T) {
	for _, v := range validate.All() {
		require.NotEmpty(t, v.Name())
		require.Contains(t, []issue.Stage{issue.StageSchema, issue.StageSemantic}, v.Stage(), v.Name())
	}
}
