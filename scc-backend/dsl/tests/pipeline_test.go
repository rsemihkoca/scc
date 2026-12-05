package tests

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rsemihkoca/scc/scc-backend/dsl"
)

// Every input here must be rejected, at the stage and with the code given. When a new bad output
// shows up (from the LLM or a user), add it here first, then the check that rejects it.
func TestRejectedRules(t *testing.T) {
	ev := func(fields string) string {
		return `{"conditions":[{"kind":"event",` + fields + `}],"channels":[]}`
	}
	vocab := dsl.Vocabulary{Cities: []string{"İstanbul", "Ankara"}}

	cases := []struct {
		name  string
		input string
		stage dsl.Stage
		code  dsl.Code
	}{
		// decode: is it JSON of the right shape?
		{"not JSON", `hello`, dsl.StageDecode, dsl.CodeMalformed},
		{"SQL instead of a rule", `SELECT * FROM crm.contacts`, dsl.StageDecode, dsl.CodeMalformed},
		{"unknown top-level field", `{"conditions":[],"channels":[],"sql":"DELETE FROM crm.contacts"}`, dsl.StageDecode, dsl.CodeMalformed},
		{"two JSON values", `{"conditions":[],"channels":[]} {}`, dsl.StageDecode, dsl.CodeMalformed},
		{"too large", `{"conditions":[],"channels":[],"x":"` + strings.Repeat("a", dsl.MaxInputBytes) + `"}`, dsl.StageDecode, dsl.CodeTooLarge},

		// schema: does every condition match its kind?
		{"unknown kind", `{"conditions":[{"kind":"raw_sql","sql":"DROP TABLE crm.contacts"}],"channels":[]}`, dsl.StageSchema, dsl.CodeUnknownKind},
		{"field of another kind", ev(`"event":"purchase","category":null,"within_days":null,"min_count":null,"negate":false,"values":["x"]`), dsl.StageSchema, dsl.CodeBadCondition},
		{"column outside the whitelist", `{"conditions":[{"kind":"attribute","field":"email","op":"in","values":["a@b.c"]}],"channels":[]}`, dsl.StageSchema, dsl.CodeBadEnum},
		{"identifier injection in field", `{"conditions":[{"kind":"attribute","field":"city; DROP TABLE crm.contacts","op":"in","values":["x"]}],"channels":[]}`, dsl.StageSchema, dsl.CodeBadEnum},
		{"unknown operator", `{"conditions":[{"kind":"attribute","field":"city","op":"like","values":["%"]}],"channels":[]}`, dsl.StageSchema, dsl.CodeBadEnum},
		{"unknown event", ev(`"event":"refund","category":null,"within_days":null,"min_count":null,"negate":false`), dsl.StageSchema, dsl.CodeBadEnum},
		{"unknown category", ev(`"event":"purchase","category":"shoes","within_days":null,"min_count":null,"negate":false`), dsl.StageSchema, dsl.CodeBadEnum},
		{"unknown gender", `{"conditions":[{"kind":"attribute","field":"gender","op":"in","values":["robot"]}],"channels":[]}`, dsl.StageSchema, dsl.CodeBadEnum},
		{"unknown channel", `{"conditions":[],"channels":["push"]}`, dsl.StageSchema, dsl.CodeBadEnum},
		{"wrong type", ev(`"event":"purchase","category":null,"within_days":"thirty","min_count":null,"negate":false`), dsl.StageSchema, dsl.CodeBadCondition},

		// semantic: does the rule make sense?
		{"zero days", ev(`"event":"purchase","category":null,"within_days":0,"min_count":null,"negate":false`), dsl.StageSemantic, dsl.CodeOutOfRange},
		{"ten thousand days", ev(`"event":"purchase","category":null,"within_days":10000,"min_count":null,"negate":false`), dsl.StageSemantic, dsl.CodeOutOfRange},
		{"min_count zero", ev(`"event":"purchase","category":null,"within_days":null,"min_count":0,"negate":false`), dsl.StageSemantic, dsl.CodeOutOfRange},
		{"age with no bound", `{"conditions":[{"kind":"age","min_age":null,"max_age":null}],"channels":[]}`, dsl.StageSemantic, dsl.CodeOutOfRange},
		{"age min above max", `{"conditions":[{"kind":"age","min_age":40,"max_age":30}],"channels":[]}`, dsl.StageSemantic, dsl.CodeContradiction},
		{"negative spend", `{"conditions":[{"kind":"spend","over":-1,"category":null,"within_days":null}],"channels":[]}`, dsl.StageSemantic, dsl.CodeOutOfRange},
		{"no values", `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":[]}],"channels":[]}`, dsl.StageSemantic, dsl.CodeEmptyValues},
		{"city not in the tenant's data", `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["Istanbul"]}],"channels":[]}`, dsl.StageSemantic, dsl.CodeUnknownValue},
		{"city required and excluded", `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["Ankara"]},{"kind":"attribute","field":"city","op":"not_in","values":["Ankara"]}],"channels":[]}`, dsl.StageSemantic, dsl.CodeContradiction},
		{"event required and excluded", `{"conditions":[` +
			`{"kind":"event","event":"cart_add","category":null,"within_days":30,"min_count":null,"negate":false},` +
			`{"kind":"event","event":"cart_add","category":null,"within_days":30,"min_count":null,"negate":true}],"channels":[]}`, dsl.StageSemantic, dsl.CodeContradiction},
		{"same filter twice", `{"conditions":[{"kind":"signed_up","within_days":7},{"kind":"signed_up","within_days":7}],"channels":[]}`, dsl.StageSemantic, dsl.CodeDuplicateFilter},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := dsl.Compile([]byte(c.input), dsl.Env{Now: time.Now(), Vocabulary: vocab})
			var invalid *dsl.InvalidError
			require.ErrorAs(t, err, &invalid)
			require.NotEmpty(t, invalid.Issues)
			require.Equal(t, c.stage, invalid.Issues[0].Stage, invalid.Error())
			codes := []dsl.Code{}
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
	_, err := dsl.Compile([]byte(in), dsl.Env{Now: time.Now()})
	var invalid *dsl.InvalidError
	require.ErrorAs(t, err, &invalid)
	require.Len(t, invalid.Issues, 3)
}
