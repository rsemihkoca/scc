package validate

import (
	"strings"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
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

func (Limits) Validate(r rule.Rule, _ catalog.Catalog) []issue.Issue {
	l := limitsVisitor{}
	if len(r.Conditions) > MaxConditions {
		l.add(issue.TooMany, "conditions", "%d conditions, max %d", len(r.Conditions), MaxConditions)
	}
	for i, c := range r.Conditions {
		l.i = i
		rule.Visit[struct{}](c, &l)
	}
	return l.issues
}

// limitsVisitor checks one condition at a time; each kind has its own bounds.
type limitsVisitor struct {
	i      int
	issues []issue.Issue
}

func (l *limitsVisitor) add(code issue.Code, path, format string, a ...any) {
	l.issues = append(l.issues, issue.New(issue.StageSemantic, code, path, format, a...))
}

func (l *limitsVisitor) within(field string, v *int, lo, hi int) {
	if v != nil && (*v < lo || *v > hi) {
		l.add(issue.OutOfRange, issue.At(l.i, field), "%d is outside %d..%d", *v, lo, hi)
	}
}

func (l *limitsVisitor) Attribute(a rule.Attribute) struct{} {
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

func (l *limitsVisitor) Age(a rule.Age) struct{} {
	if a.Min == nil && a.Max == nil {
		l.add(issue.OutOfRange, issue.At(l.i, ""), "age needs min_age or max_age")
	}
	l.within("min_age", a.Min, 0, MaxAge)
	l.within("max_age", a.Max, 0, MaxAge)
	if a.Min != nil && a.Max != nil && *a.Min > *a.Max {
		l.add(issue.Contradiction, issue.At(l.i, ""), "min_age %d > max_age %d", *a.Min, *a.Max)
	}
	return struct{}{}
}

func (l *limitsVisitor) SignedUp(s rule.SignedUp) struct{} {
	l.within("within_days", &s.WithinDays, 1, MaxDays)
	return struct{}{}
}

func (l *limitsVisitor) Event(e rule.Event) struct{} {
	l.within("within_days", e.WithinDays, 1, MaxDays)
	l.within("min_count", e.MinCount, 1, MaxCount)
	return struct{}{}
}

func (l *limitsVisitor) Spend(s rule.Spend) struct{} {
	l.within("over", &s.Over, 0, MaxSpend)
	l.within("within_days", s.WithinDays, 1, MaxDays)
	return struct{}{}
}
