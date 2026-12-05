package dsl

import (
	"errors"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"
)

// Env is what a rule is compiled against.
type Env struct {
	Now        time.Time      // the reference moment: when the rule is created
	Location   *time.Location // the user's time zone (dates, ages)
	Vocabulary Vocabulary     // the tenant's values; empty lists skip the vocabulary check
}

// Query is a rule that passed every stage, ready to run.
type Query struct {
	Rule      Rule               // normalised
	Hash      string             // identifies the normalised rule
	Statement pg.SelectStatement // read-only by construction: a SELECT, nothing else
	Warnings  []string           // accepted, but the user should know
}

// SQL returns the statement's text and bind parameters.
func (q Query) SQL() (string, []any) { return q.Statement.Sql() }

// Compile runs the whole pipeline on raw JSON. A failing stage returns *InvalidError with all of
// that stage's issues; later stages do not run.
func Compile(input []byte, env Env) (Query, error) {
	w, issues := decode(input)
	if len(issues) > 0 {
		return Query{}, &InvalidError{Issues: issues}
	}
	r, issues := parse(w)
	if len(issues) > 0 {
		return Query{}, &InvalidError{Issues: issues}
	}
	return CompileRule(r, env)
}

// CompileRule runs the pipeline from the semantic stage on an already typed rule.
func CompileRule(r Rule, env Env) (Query, error) {
	if env.Now.IsZero() {
		return Query{}, errors.New("dsl: Env.Now is required")
	}
	if env.Location == nil {
		env.Location = time.UTC
	}
	if issues := checkSemantics(r, env.Vocabulary); len(issues) > 0 {
		return Query{}, &InvalidError{Issues: issues}
	}
	r = normalize(r)

	q := Query{Rule: r, Hash: Hash(r), Statement: compile(r, env.Now, env.Location)}
	if len(r.Conditions) == 0 {
		q.Warnings = append(q.Warnings, "the rule has no conditions: the audience is every contact")
	}
	return q, nil
}
