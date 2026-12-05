// Package validate holds every check a rule must pass, one Validator per file. Each validator
// belongs to one stage; the pipeline runs a stage's validators together and reports all their
// issues at once.
//
// To add a check: write a failing case in tests/pipeline_test.go, add a Validator here, register
// it in All.
package validate

import (
	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Validator is one check (a specification the rule must satisfy).
type Validator interface {
	Name() string       // what it checks, in words
	Stage() issue.Stage // when it runs
	Validate(r rule.Rule, c catalog.Catalog) []issue.Issue
}

// All is the registry: every validator, in the order they run.
func All() []Validator {
	return []Validator{
		// schema: closed sets of the language and of the tenant
		KnownChannels{},
		KnownFields{},
		KnownOperators{},
		KnownEvents{},
		KnownCategories{},
		ClosedFieldValues{},

		// semantic: does the rule make sense?
		Limits{},
		ValuesExistInData{},
		AttributeContradiction{},
		EventContradiction{},
		NoDuplicates{},
	}
}

// ForStage returns the registered validators of one stage, in order.
func ForStage(s issue.Stage) []Validator {
	var out []Validator
	for _, v := range All() {
		if v.Stage() == s {
			out = append(out, v)
		}
	}
	return out
}

// Run runs validators and collects every issue.
func Run(vs []Validator, r rule.Rule, c catalog.Catalog) []issue.Issue {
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
