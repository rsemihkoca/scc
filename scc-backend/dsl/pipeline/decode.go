package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// MaxInputBytes bounds what the decoder reads. A real rule is a few hundred bytes.
const MaxInputBytes = 16 << 10

// wireRule is the rule as it arrives; conditions stay raw until their kind is known.
type wireRule struct {
	Conditions []json.RawMessage `json:"conditions"`
	Channels   []rule.Channel    `json:"channels"`
}

// conditionFactory builds a typed condition from its raw JSON (Factory pattern): one entry per kind.
var conditionFactory = map[rule.Kind]func(json.RawMessage) (rule.Condition, error){
	rule.KindAttribute: build[rule.Attribute],
	rule.KindAge:       build[rule.Age],
	rule.KindSignedUp:  build[rule.SignedUp],
	rule.KindEvent:     build[rule.Event],
	rule.KindSpend:     build[rule.Spend],
}

// build decodes raw strictly into T: any field that does not belong to the kind is an error.
func build[T rule.Condition](raw json.RawMessage) (rule.Condition, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	delete(fields, "kind") // already read; the rest must match T exactly
	rest, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	var c T
	if err := strictUnmarshal(rest, &c); err != nil {
		return nil, err
	}
	return c, nil
}

func strictUnmarshal(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return fmt.Errorf("trailing data after the JSON value")
	}
	return nil
}

// toRule turns the wire form into the typed rule, reporting every condition that does not fit.
func toRule(w wireRule) (rule.Rule, []issue.Issue) {
	r := rule.Rule{Channels: w.Channels, Conditions: make([]rule.Condition, 0, len(w.Conditions))}
	var issues []issue.Issue
	for i, raw := range w.Conditions {
		var head struct {
			Kind rule.Kind `json:"kind"`
		}
		if err := json.Unmarshal(raw, &head); err != nil {
			issues = append(issues, issue.New(issue.StageSchema, issue.BadCondition, issue.At(i, ""), "%v", err))
			continue
		}
		make, ok := conditionFactory[head.Kind]
		if !ok {
			issues = append(issues, issue.New(issue.StageSchema, issue.UnknownKind, issue.At(i, "kind"),
				"unknown kind %q, want one of %v", head.Kind, rule.Kinds))
			continue
		}
		c, err := make(raw)
		if err != nil {
			issues = append(issues, issue.New(issue.StageSchema, issue.BadCondition, issue.At(i, ""), "%s: %v", head.Kind, err))
			continue
		}
		r.Conditions = append(r.Conditions, c)
	}
	return r, issues
}
