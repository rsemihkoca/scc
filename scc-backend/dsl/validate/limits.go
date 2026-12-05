package validate

import (
	"strings"

	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Bounds the JSON schema cannot express (structured outputs have no numeric or size limits).
const (
	MaxConditions = 20
	MaxValues     = 100
	MaxDays       = 3650
	MaxAge        = 120
	MaxCount      = 1000
	MaxSpend      = 1_000_000_000
)

// Limits: every number and list is within its bounds, and nothing required is empty.
type Limits struct{}

func (Limits) Name() string       { return "numbers and lists are within bounds" }
func (Limits) Stage() issue.Stage { return issue.StageSemantic }

func (Limits) Validate(r rule.Rule, _ Context) []issue.Issue {
	l := limits{}
	if len(r.Conditions) > MaxConditions {
		l.add(issue.TooMany, "conditions", "%d conditions, max %d", len(r.Conditions), MaxConditions)
	}
	for i, c := range r.Conditions {
		l.i = i
		rule.Visit[struct{}](c, &l)
	}
	return l.issues
}

// limits checks one condition at a time (Visitor); each kind has its own bounds.
type limits struct {
	i      int
	issues []issue.Issue
}

func (l *limits) add(code issue.Code, path, format string, a ...any) {
	l.issues = append(l.issues, issue.New(issue.StageSemantic, code, path, format, a...))
}

func (l *limits) within(field string, v, lo, hi int) {
	if v < lo || v > hi {
		l.add(issue.OutOfRange, issue.At(l.i, field), "%d is outside %d..%d", v, lo, hi)
	}
}

func (l *limits) window(w rule.Window) {
	if d, ok := w.(rule.LastDays); ok {
		l.within("window.days", d.Days, 1, MaxDays)
	}
}

func (l *limits) Attribute(a rule.Attribute) struct{} {
	if len(a.Values) == 0 {
		l.add(issue.EmptyValues, issue.At(l.i, "values"), "at least one value is required")
	}
	if len(a.Values) > MaxValues {
		l.add(issue.TooMany, issue.At(l.i, "values"), "%d values, max %d", len(a.Values), MaxValues)
	}
	for _, v := range a.Values {
		if strings.TrimSpace(v) == "" {
			l.add(issue.EmptyValues, issue.At(l.i, "values"), "empty value")
		}
	}
	return struct{}{}
}

func (l *limits) Age(a rule.Age) struct{} {
	switch r := a.Range.(type) {
	case rule.AgeAtLeast:
		l.within("range.years", r.Years, 0, MaxAge)
	case rule.AgeAtMost:
		l.within("range.years", r.Years, 0, MaxAge)
	case rule.AgeBetween:
		l.within("range.min", r.Min, 0, MaxAge)
		l.within("range.max", r.Max, 0, MaxAge)
		if r.Min > r.Max {
			l.add(issue.Contradiction, issue.At(l.i, "range"), "min %d > max %d", r.Min, r.Max)
		}
	}
	return struct{}{}
}

func (l *limits) SignedUp(s rule.SignedUp) struct{} {
	l.window(s.Window)
	return struct{}{}
}

func (l *limits) Event(e rule.Event) struct{} {
	l.window(e.Window)
	switch t := e.Times.(type) {
	case rule.AtLeast:
		l.within("times.count", t.Count, 1, MaxCount)
	case rule.FewerThan:
		l.within("times.count", t.Count, 1, MaxCount)
	}
	return struct{}{}
}

func (l *limits) Spend(s rule.Spend) struct{} {
	l.window(s.Window)
	switch a := s.Amount.(type) {
	case rule.MoreThan:
		l.within("amount.value", a.Value, 0, MaxSpend)
	case rule.NotLess:
		l.within("amount.value", a.Value, 1, MaxSpend)
	case rule.LessThan:
		l.within("amount.value", a.Value, 1, MaxSpend)
	case rule.NotMore:
		l.within("amount.value", a.Value, 0, MaxSpend)
	}
	return struct{}{}
}
