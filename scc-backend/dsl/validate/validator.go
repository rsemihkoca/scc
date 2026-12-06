// Package validate holds every check a rule must pass. Checks belong to one of two stages (the
// two lists below); the pipeline runs a stage's checks together and reports all their issues at
// once.
//
// To add a check: write a failing case in tests/pipeline_test.go, add a Validator, put it in its
// stage's list.
package validate

import (
	"time"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Context is what a validator may know besides the rule.
type Context struct {
	Catalog  catalog.Catalog
	Now      time.Time
	Location *time.Location
}

// Validator is one check (a specification the rule must satisfy).
type Validator interface {
	Name() string // what it checks, in words
	Validate(r rule.Rule, c Context) []issue.Issue
}

// SchemaChecks: the closed sets of the language and of the tenant.
var SchemaChecks = []Validator{
	KnownChannels{},
	KnownFields{},
	KnownOperators{},
	KnownEvents{},
	KnownCategories{},
	KnownPeriods{},
	ClosedFieldValues{},
}

// SemanticChecks: does the rule make sense for this tenant?
var SemanticChecks = []Validator{
	Limits{},
	WindowsAreReal{},
	ValuesExistInData{},
	AttributeContradiction{},
	EventContradiction{},
	NoDuplicates{},
	NoTautology{},
}

// Run runs validators and collects every issue.
func Run(vs []Validator, r rule.Rule, c Context) []issue.Issue {
	var out []issue.Issue
	for _, v := range vs {
		out = append(out, v.Validate(r, c)...)
	}
	return out
}

// each calls f for every condition of kind T, with its index.
func each[T rule.Condition](r rule.Rule, f func(i int, c T)) {
	for i, c := range r.Conditions {
		if t, ok := c.(T); ok {
			f(i, t)
		}
	}
}

// windows calls f for every condition that has a window.
func windows(r rule.Rule, f func(i int, w rule.Window)) {
	for i, c := range r.Conditions {
		switch c := c.(type) {
		case rule.SignedUp:
			f(i, c.Window)
		case rule.Event:
			f(i, c.Window)
		case rule.Spend:
			f(i, c.Window)
		}
	}
}
