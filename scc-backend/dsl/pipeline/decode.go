package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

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

// Factories (Factory pattern): one entry per kind, for conditions and for every union.

var conditionFactory = map[rule.Kind]func(json.RawMessage) (rule.Condition, error){
	rule.KindAttribute: func(raw json.RawMessage) (rule.Condition, error) { return strict[rule.Attribute](raw) },
	rule.KindAge: func(raw json.RawMessage) (rule.Condition, error) {
		var w struct {
			Range json.RawMessage `json:"range"`
		}
		if err := strictInto(raw, &w); err != nil {
			return nil, err
		}
		r, err := union(w.Range, ageFactory, "range")
		return rule.Age{Range: r}, err
	},
	rule.KindSignedUp: func(raw json.RawMessage) (rule.Condition, error) {
		var w struct {
			Window json.RawMessage `json:"window"`
		}
		if err := strictInto(raw, &w); err != nil {
			return nil, err
		}
		win, err := union(w.Window, windowFactory, "window")
		return rule.SignedUp{Window: win}, err
	},
	rule.KindEvent: func(raw json.RawMessage) (rule.Condition, error) {
		var w struct {
			Event    rule.EventType  `json:"event"`
			Category rule.Category   `json:"category"`
			Window   json.RawMessage `json:"window"`
			Times    json.RawMessage `json:"times"`
		}
		if err := strictInto(raw, &w); err != nil {
			return nil, err
		}
		win, err := union(w.Window, windowFactory, "window")
		if err != nil {
			return nil, err
		}
		times, err := union(w.Times, occurrenceFactory, "times")
		return rule.Event{Event: w.Event, Category: w.Category, Window: win, Times: times}, err
	},
	rule.KindSpend: func(raw json.RawMessage) (rule.Condition, error) {
		var w struct {
			Category rule.Category   `json:"category"`
			Window   json.RawMessage `json:"window"`
			Amount   json.RawMessage `json:"amount"`
		}
		if err := strictInto(raw, &w); err != nil {
			return nil, err
		}
		win, err := union(w.Window, windowFactory, "window")
		if err != nil {
			return nil, err
		}
		amount, err := union(w.Amount, amountFactory, "amount")
		return rule.Spend{Category: w.Category, Window: win, Amount: amount}, err
	},
}

var windowFactory = map[string]func(json.RawMessage) (rule.Window, error){
	"ever":      func(r json.RawMessage) (rule.Window, error) { return strict[rule.Ever](r) },
	"last_days": func(r json.RawMessage) (rule.Window, error) { return strict[rule.LastDays](r) },
	"calendar":  func(r json.RawMessage) (rule.Window, error) { return strict[rule.Calendar](r) },
	"between":   func(r json.RawMessage) (rule.Window, error) { return strict[rule.Between](r) },
}

var occurrenceFactory = map[string]func(json.RawMessage) (rule.Occurrence, error){
	"at_least":   func(r json.RawMessage) (rule.Occurrence, error) { return strict[rule.AtLeast](r) },
	"fewer_than": func(r json.RawMessage) (rule.Occurrence, error) { return strict[rule.FewerThan](r) },
	"never":      func(r json.RawMessage) (rule.Occurrence, error) { return strict[rule.Never](r) },
}

var amountFactory = map[string]func(json.RawMessage) (rule.Amount, error){
	"more_than": func(r json.RawMessage) (rule.Amount, error) { return strict[rule.MoreThan](r) },
	"at_least":  func(r json.RawMessage) (rule.Amount, error) { return strict[rule.NotLess](r) },
	"less_than": func(r json.RawMessage) (rule.Amount, error) { return strict[rule.LessThan](r) },
	"at_most":   func(r json.RawMessage) (rule.Amount, error) { return strict[rule.NotMore](r) },
}

var ageFactory = map[string]func(json.RawMessage) (rule.AgeRange, error){
	"at_least": func(r json.RawMessage) (rule.AgeRange, error) { return strict[rule.AgeAtLeast](r) },
	"at_most":  func(r json.RawMessage) (rule.AgeRange, error) { return strict[rule.AgeAtMost](r) },
	"between":  func(r json.RawMessage) (rule.AgeRange, error) { return strict[rule.AgeBetween](r) },
}

// union reads {"kind": ...} and builds the member type with its factory.
func union[T any](raw json.RawMessage, factory map[string]func(json.RawMessage) (T, error), name string) (T, error) {
	var zero T
	if len(raw) == 0 || string(raw) == "null" {
		return zero, fmt.Errorf("%s is required", name)
	}
	var head struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return zero, fmt.Errorf("%s: %v", name, err)
	}
	make, ok := factory[head.Kind]
	if !ok {
		kinds := kindsOf(factory)
		return zero, fmt.Errorf("%s: unknown kind %q, want one of %v", name, head.Kind, kinds)
	}
	v, err := make(raw)
	if err != nil {
		return zero, fmt.Errorf("%s: %v", name, err)
	}
	return v, nil
}

func kindsOf[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out) // a stable message for the AI
	return out
}

// strict decodes raw (minus "kind") into T; any field that does not belong to T is an error.
func strict[T any](raw json.RawMessage) (T, error) {
	var v T
	err := strictInto(raw, &v)
	return v, err
}

func strictInto(raw json.RawMessage, v any) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	delete(fields, "kind") // already read; the rest must match exactly
	for _, name := range jsonFields(v) {
		if raw, ok := fields[name]; !ok || string(raw) == "null" {
			return fmt.Errorf("%s is required", name) // a missing number is not zero
		}
	}
	rest, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return strictUnmarshal(rest, v)
}

// jsonFields lists the JSON names of a struct's fields (every field of the language is required).
func jsonFields(v any) []string {
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	var out []string
	for i := range t.NumField() {
		if name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); name != "" && name != "-" {
			out = append(out, name)
		}
	}
	return out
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
			Kind rule.Kind `json:"kind"`
		}
		if err := json.Unmarshal(raw, &head); err != nil {
			issues = append(issues, issue.New(issue.StageSchema, issue.BadCondition, issue.At(i, ""), "%v", err))
			continue
		}
		build, ok := conditionFactory[head.Kind]
		if !ok {
			issues = append(issues, issue.New(issue.StageSchema, issue.UnknownKind, issue.At(i, "kind"),
				"unknown kind %q, want one of %v", head.Kind, rule.Kinds))
			continue
		}
		c, err := build(raw)
		if err != nil {
			issues = append(issues, issue.New(issue.StageSchema, issue.BadCondition, issue.At(i, ""), "%s: %v", head.Kind, err))
			continue
		}
		r.Conditions = append(r.Conditions, c)
	}
	return r, issues
}
