package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// MaxInputBytes bounds what the decoder reads. A real rule is a few hundred bytes.
const MaxInputBytes = 16 << 10

// wireRule is the rule as it arrives; conditions stay raw until their kind is known.
type wireRule struct {
	Conditions *[]json.RawMessage `json:"conditions"`
	Channels   *[]rule.Channel    `json:"channels"`
}

// decodeMember reads {"kind": ..., fields...} into the member of u that kind names. Every field of
// the language is required (a missing number is not zero) and no other field is accepted; a field
// whose type is itself a union is decoded the same way. The tables in rule/union.go are the only
// place kinds are spelled.
func decodeMember(raw json.RawMessage, u rule.Union, name string) (reflect.Value, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return reflect.Value{}, fmt.Errorf("%s is required", name)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return reflect.Value{}, fmt.Errorf("%s: %v", name, err)
	}
	var kind string
	if err := json.Unmarshal(fields["kind"], &kind); err != nil || fields["kind"] == nil {
		return reflect.Value{}, fmt.Errorf("%s: kind is required, one of %v", name, u.Kinds())
	}
	m, ok := u.Find(kind)
	if !ok {
		return reflect.Value{}, fmt.Errorf("%s: unknown kind %q, want one of %v", name, kind, u.Kinds())
	}
	delete(fields, "kind")
	v := reflect.New(m.Type).Elem()
	for i := range m.Type.NumField() {
		f := m.Type.Field(i)
		key := rule.JSONName(f)
		raw, ok := fields[key]
		if !ok || string(raw) == "null" {
			return reflect.Value{}, fmt.Errorf("%s: %s is required", name, key)
		}
		delete(fields, key)
		if inner, isUnion := rule.UnionOf(f.Type); isUnion {
			fv, err := decodeMember(raw, inner, key)
			if err != nil {
				return reflect.Value{}, fmt.Errorf("%s: %v", name, err)
			}
			v.Field(i).Set(fv)
			continue
		}
		if err := strictUnmarshal(raw, v.Field(i).Addr().Interface()); err != nil {
			return reflect.Value{}, fmt.Errorf("%s: %s: %v", name, key, err)
		}
	}
	if len(fields) > 0 {
		return reflect.Value{}, fmt.Errorf("%s: unknown field %q", name, slices.Sorted(maps.Keys(fields))[0])
	}
	return v, nil
}

func strictUnmarshal(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF { // anything after the value, even a lone "}"
		return fmt.Errorf("trailing data after the JSON value")
	}
	return nil
}

// toRule turns the wire form into the typed rule, reporting every condition that does not fit.
func toRule(w wireRule) (rule.Rule, []issue.Issue) {
	if w.Conditions == nil || w.Channels == nil { // "{}" is not "everyone"
		return rule.Rule{}, []issue.Issue{issue.New(issue.StageSchema, issue.BadCondition, "", "conditions and channels are required")}
	}
	r := rule.Rule{Channels: *w.Channels, Conditions: make([]rule.Condition, 0, len(*w.Conditions))}
	var issues []issue.Issue
	for i, raw := range *w.Conditions {
		var head struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(raw, &head); err != nil {
			issues = append(issues, issue.New(issue.StageSchema, issue.BadCondition, issue.At(i, ""), "%v", err))
			continue
		}
		if _, ok := rule.Conditions.Find(head.Kind); !ok {
			issues = append(issues, issue.New(issue.StageSchema, issue.UnknownKind, issue.At(i, "kind"),
				"unknown kind %q, want one of %v", head.Kind, rule.Conditions.Kinds()))
			continue
		}
		c, err := decodeMember(raw, rule.Conditions, head.Kind)
		if err != nil {
			issues = append(issues, issue.New(issue.StageSchema, issue.BadCondition, issue.At(i, ""), "%v", err))
			continue
		}
		r.Conditions = append(r.Conditions, c.Interface().(rule.Condition))
	}
	return r, issues
}
