package dsl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

// MaxInputBytes bounds what the decoder reads. A real rule is a few hundred bytes.
const MaxInputBytes = 16 << 10

// wireRule is the rule as it arrives on the wire; conditions stay raw until their kind is known.
type wireRule struct {
	Conditions []json.RawMessage `json:"conditions"`
	Channels   []Channel         `json:"channels"`
}

// decode is StageDecode: well-formed JSON, within size, only known top-level fields.
func decode(input []byte) (wireRule, []Issue) {
	var w wireRule
	if len(input) > MaxInputBytes {
		return w, []Issue{issue(StageDecode, CodeTooLarge, "", "input is %d bytes, max %d", len(input), MaxInputBytes)}
	}
	if err := strictUnmarshal(input, &w); err != nil {
		return w, []Issue{issue(StageDecode, CodeMalformed, "", "%v", err)}
	}
	return w, nil
}

// parse is StageSchema: every condition is turned into its typed form, or reported.
func parse(w wireRule) (Rule, []Issue) {
	var issues []Issue
	r := Rule{Conditions: make([]Condition, 0, len(w.Conditions))}

	for i, ch := range w.Channels {
		if !slices.Contains(Channels, ch) {
			issues = append(issues, issue(StageSchema, CodeBadEnum, fmt.Sprintf("channels[%d]", i), "unknown channel %q", ch))
		}
	}
	r.Channels = w.Channels

	for i, raw := range w.Conditions {
		c, errs := parseCondition(i, raw)
		issues = append(issues, errs...)
		if c != nil {
			r.Conditions = append(r.Conditions, c)
		}
	}
	return r, issues
}

func parseCondition(i int, raw json.RawMessage) (Condition, []Issue) {
	var head struct {
		Kind Kind `json:"kind"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return nil, []Issue{issue(StageSchema, CodeBadCondition, cond(i, ""), "%v", err)}
	}

	var c Condition
	var err error
	switch head.Kind {
	case KindAttribute:
		c, err = decodeAs[Attribute](raw)
	case KindAge:
		c, err = decodeAs[Age](raw)
	case KindSignedUp:
		c, err = decodeAs[SignedUp](raw)
	case KindEvent:
		c, err = decodeAs[Event](raw)
	case KindSpend:
		c, err = decodeAs[Spend](raw)
	default:
		return nil, []Issue{issue(StageSchema, CodeUnknownKind, cond(i, "kind"), "unknown kind %q, want one of %v", head.Kind, Kinds)}
	}
	if err != nil {
		return nil, []Issue{issue(StageSchema, CodeBadCondition, cond(i, ""), "%s: %v", head.Kind, err)}
	}
	return c, enumIssues(i, c)
}

// decodeAs decodes raw strictly into T: a field that does not belong to the kind is an error.
func decodeAs[T any](raw json.RawMessage) (T, error) {
	var out T
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return out, err
	}
	delete(fields, "kind") // already read; the rest must match T exactly
	rest, err := json.Marshal(fields)
	if err != nil {
		return out, err
	}
	err = strictUnmarshal(rest, &out)
	return out, err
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

// enumIssues checks closed value sets: fields, operators, events, categories, genders.
func enumIssues(i int, c Condition) []Issue {
	var out []Issue
	bad := func(field string, v any, allowed any) {
		out = append(out, issue(StageSchema, CodeBadEnum, cond(i, field), "%q is not one of %v", v, allowed))
	}
	switch c := c.(type) {
	case Attribute:
		if !slices.Contains(Fields, c.Field) {
			bad("field", c.Field, Fields)
		}
		if !slices.Contains(Ops, c.Op) {
			bad("op", c.Op, Ops)
		}
		if c.Field == FieldGender {
			for _, v := range c.Values {
				if !slices.Contains(Genders, v) {
					bad("values", v, Genders)
				}
			}
		}
	case Event:
		if !slices.Contains(EventTypes, c.Event) {
			bad("event", c.Event, EventTypes)
		}
		if c.Category != nil && !slices.Contains(Categories, *c.Category) {
			bad("category", *c.Category, Categories)
		}
	case Spend:
		if c.Category != nil && !slices.Contains(Categories, *c.Category) {
			bad("category", *c.Category, Categories)
		}
	}
	return out
}
