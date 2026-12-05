package validate

import (
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// AttributeContradiction: "city in [A]" with "city not_in [A]" can never both hold.
type AttributeContradiction struct{}

func (AttributeContradiction) Name() string {
	return "no attribute value is both required and excluded"
}
func (AttributeContradiction) Stage() issue.Stage { return issue.StageSemantic }

func (AttributeContradiction) Validate(r rule.Rule, _ catalog.Catalog) []issue.Issue {
	required := map[rule.Field][]string{}
	each(r, func(_ int, a rule.Attribute) {
		if a.Op == rule.OpIn {
			required[a.Field] = append(required[a.Field], a.Values...)
		}
	})
	var out []issue.Issue
	each(r, func(i int, a rule.Attribute) {
		in := required[a.Field]
		if a.Op != rule.OpNotIn || len(in) == 0 {
			return
		}
		for _, v := range in {
			if !slices.Contains(a.Values, v) {
				return // something required is still allowed
			}
		}
		out = append(out, issue.New(issue.StageSemantic, issue.Contradiction, issue.At(i, "values"),
			"excludes every %s another condition requires", a.Field))
	})
	return out
}

// EventContradiction: "did X in window W" with "did not do X in window W" (same category, count).
type EventContradiction struct{}

func (EventContradiction) Name() string       { return "no event is both required and excluded" }
func (EventContradiction) Stage() issue.Stage { return issue.StageSemantic }

func (EventContradiction) Validate(r rule.Rule, _ catalog.Catalog) []issue.Issue {
	type key struct{ sameEvent string }
	seen := map[key]map[bool]bool{}
	var out []issue.Issue
	each(r, func(i int, e rule.Event) {
		positive := e
		positive.Negate = false
		k := key{rule.Canonical(positive)}
		if seen[k] == nil {
			seen[k] = map[bool]bool{}
		}
		if seen[k][!e.Negate] {
			out = append(out, issue.New(issue.StageSemantic, issue.Contradiction, issue.At(i, ""),
				"the same %s is both required and excluded", e.Event))
		}
		seen[k][e.Negate] = true
	})
	return out
}

// NoDuplicates: the same filter twice is a sign the brief was misread.
type NoDuplicates struct{}

func (NoDuplicates) Name() string       { return "no filter appears twice" }
func (NoDuplicates) Stage() issue.Stage { return issue.StageSemantic }

func (NoDuplicates) Validate(r rule.Rule, _ catalog.Catalog) []issue.Issue {
	seen := map[string]int{}
	var out []issue.Issue
	for i, c := range r.Conditions {
		key := rule.Canonical(c)
		if j, ok := seen[key]; ok {
			out = append(out, issue.New(issue.StageSemantic, issue.DuplicateFilter, issue.At(i, ""), "same as conditions[%d]", j))
			continue
		}
		seen[key] = i
	}
	return out
}
