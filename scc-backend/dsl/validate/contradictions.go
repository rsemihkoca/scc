package validate

import (
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// AttributeContradiction: no value of a field can satisfy every attribute condition on it.
// "city in [İstanbul]" with "city in [Ankara]", or with "city not_in [İstanbul]".
type AttributeContradiction struct{}

func (AttributeContradiction) Name() string {
	return "some value of each field satisfies all its attribute conditions"
}
func (AttributeContradiction) Stage() issue.Stage { return issue.StageSemantic }

func (AttributeContradiction) Validate(r rule.Rule, _ Context) []issue.Issue {
	allowed := map[rule.Field][]string{} // values every "in" so far allows
	excluded := map[rule.Field][]string{}
	var out []issue.Issue
	each(r, func(i int, a rule.Attribute) {
		switch a.Op {
		case rule.OpIn:
			if prev, ok := allowed[a.Field]; ok {
				allowed[a.Field] = slices.DeleteFunc(slices.Clone(prev), func(v string) bool { return !slices.Contains(a.Values, v) })
			} else {
				allowed[a.Field] = slices.Clone(a.Values)
			}
		case rule.OpNotIn:
			excluded[a.Field] = append(excluded[a.Field], a.Values...)
		}
		in, ok := allowed[a.Field]
		if !ok {
			return
		}
		left := slices.DeleteFunc(slices.Clone(in), func(v string) bool { return slices.Contains(excluded[a.Field], v) })
		if len(left) == 0 {
			out = append(out, issue.New(issue.StageSemantic, issue.Contradiction, issue.At(i, "values"),
				"no %s can meet this and the other %s conditions together", a.Field, a.Field))
			allowed[a.Field] = []string{"\x00"} // report once
		}
	})
	return out
}

// EventContradiction: something is required to happen at least n times inside a period, while
// another condition says it happened fewer than m <= n times in a period containing it.
// "Bought in the last 7 days" + "never bought in the last 30"; "bought 3+ times this month" +
// "bought fewer than 2 times this year"; "spent more than X" + "never bought", over the same or a
// larger period. never = fewer than 1.
type EventContradiction struct{}

func (EventContradiction) Name() string {
	return "nothing is required more often than another condition allows"
}
func (EventContradiction) Stage() issue.Stage { return issue.StageSemantic }

// count is "at least n" (min) or "fewer than n" (max) of one event type and category in a window.
type count struct {
	i        int
	event    rule.EventType
	category rule.Category
	window   rule.Window
	n        int
}

func (EventContradiction) Validate(r rule.Rule, c Context) []issue.Issue {
	var mins, maxes []count
	for i, cond := range r.Conditions {
		switch e := cond.(type) {
		case rule.Event:
			switch t := e.Times.(type) {
			case rule.AtLeast:
				mins = append(mins, count{i, e.Event, e.Category, e.Window, t.Count})
			case rule.FewerThan:
				maxes = append(maxes, count{i, e.Event, e.Category, e.Window, t.Count})
			case rule.Never:
				maxes = append(maxes, count{i, e.Event, e.Category, e.Window, 1})
			}
		case rule.Spend:
			if positive(e.Amount) {
				mins = append(mins, count{i, rule.Purchase, e.Category, e.Window, 1})
			}
		}
	}
	var out []issue.Issue
	for _, hi := range maxes {
		for _, lo := range mins {
			sameEvents := lo.event == hi.event && (hi.category == rule.AnyCategory || hi.category == lo.category)
			if !sameEvents || lo.n < hi.n {
				continue
			}
			li, err1 := rule.Resolve(lo.window, c.Now, c.Location)
			hi2, err2 := rule.Resolve(hi.window, c.Now, c.Location)
			if err1 != nil || err2 != nil || !li.Within(hi2) {
				continue
			}
			out = append(out, issue.New(issue.StageSemantic, issue.Contradiction, issue.At(hi.i, ""),
				"allows fewer than %d %s in a period containing conditions[%d]'s, which requires at least %d", hi.n, hi.event, lo.i, lo.n))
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
