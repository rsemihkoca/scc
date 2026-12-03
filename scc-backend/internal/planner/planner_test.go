package planner

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestParseValidPlan(t *testing.T) {
	raw := `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["İstanbul"]},
	{"kind":"event","event":"purchase","category":null,"within_days":30,"min_count":null,"negate":true}],
	"channels":[],"mapped":[{"phrase":"İstanbul","meaning":"city is İstanbul"}],"unmapped":[],"assumptions":[],"content":["30% discount"]}`
	p, err := parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Rule.Conditions) != 2 || !p.Rule.Conditions[1].Negate || *p.Rule.Conditions[1].WithinDays != 30 {
		t.Fatalf("rule = %+v", p.Rule)
	}
}

func TestParseRejectsInvalidRule(t *testing.T) {
	for _, raw := range []string{
		`not json`,
		`{"conditions":[{"kind":"attribute","field":"email","op":"in","values":["a"]}]}`,
		`{"conditions":[{"kind":"raw_sql","sql":"DROP TABLE customers"}]}`,
	} {
		var u *ErrUnusable
		if _, err := parse(raw); !errors.As(err, &u) || u.Raw != raw {
			t.Errorf("%q: got %v, want ErrUnusable with raw", raw, err)
		}
	}
}

func TestUnconfiguredSaysSo(t *testing.T) {
	p, err := Unconfigured{}.Plan(context.Background(), "x", Context{})
	if err != nil || len(p.Feedback.Unmapped) != 1 || len(p.Rule.Conditions) != 0 {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestSchemaIsStrict(t *testing.T) {
	js, _ := json.Marshal(outputSchema())
	s := string(js)
	if strings.Contains(s, `"additionalProperties":true`) || strings.Count(s, `"additionalProperties":false`) < 7 {
		t.Fatalf("schema must close every object: %s", s)
	}
}
