package validate

import (
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// AttributeContradiction: "city in [A]" with "city not_in [A]" can never both hold.
type AttributeContradiction struct{}

func (AttributeContradiction) Name() string {
	return "no attribute value is both required and excluded"
}
func (AttributeContradiction) Stage() issue.Stage { return issue.StageSemantic }

func (AttributeContradiction) Validate(r rule.Rule, _ Context) []issue.Issue {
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

// EventContradiction: something required to happen inside a period that another condition says
// never happened in a period containing it. "Bought in the last 7 days" + "never bought in the last
// 30 days"; also "spent more than X" + "never bought" over the same or a larger period.
type EventContradiction struct{}

func (EventContradiction) Name() string {
	return "nothing is required to happen in a period where it never happened"
}
func (EventContradiction) Stage() issue.Stage { return issue.StageSemantic }

// happened is a requirement that at least one event of a type (and category) occurred.
type happened struct {
	i        int
	event    rule.EventType
	category rule.Category
	window   rule.Window
}

func (EventContradiction) Validate(r rule.Rule, c Context) []issue.Issue {
	var required, never []happened
	for i, cond := range r.Conditions {
		switch e := cond.(type) {
		case rule.Event:
			switch e.Times.(type) {
			case rule.AtLeast:
				required = append(required, happened{i, e.Event, e.Category, e.Window})
			case rule.Never:
				never = append(never, happened{i, e.Event, e.Category, e.Window})
			}
		case rule.Spend:
			if positive(e.Amount) {
				required = append(required, happened{i, rule.Purchase, e.Category, e.Window})
			}
		}
	}
	var out []issue.Issue
	for _, n := range never {
		for _, q := range required {
			if q.event != n.event || !(n.category == rule.AnyCategory || n.category == q.category) {
				continue
			}
			qi, err1 := rule.Resolve(q.window, c.Now, c.Location)
			ni, err2 := rule.Resolve(n.window, c.Now, c.Location)
			if err1 != nil || err2 != nil || !qi.Within(ni) {
				continue
			}
			out = append(out, issue.New(issue.StageSemantic, issue.Contradiction, issue.At(n.i, ""),
				"says %s never happened in a period containing conditions[%d]'s, which requires it", n.event, q.i))
		}
	}
	return out
}

// positive: the amount can only hold if the contact bought something.
func positive(a rule.Amount) bool {
	switch a := a.(type) {
	case rule.MoreThan:
		return true
	case rule.NotLess:
		return a.Value > 0
	}
	return false
}

// NoDuplicates: the same filter twice is a sign the brief was misread.
type NoDuplicates struct{}

func (NoDuplicates) Name() string       { return "no filter appears twice" }
func (NoDuplicates) Stage() issue.Stage { return issue.StageSemantic }

func (NoDuplicates) Validate(r rule.Rule, _ Context) []issue.Issue {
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
