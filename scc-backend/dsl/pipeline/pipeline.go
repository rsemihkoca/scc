// Package pipeline runs a rule through its stages, in order (Chain of Responsibility):
//
//	Decode -> Schema -> Semantic -> Normalize -> Compile
//
// Each stage reads and fills the shared State. A stage that finds problems stops the pipeline and
// returns all of its issues as *issue.InvalidError; later stages do not run.
package pipeline

import (
	"errors"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Stage is one step of the pipeline.
type Stage interface {
	Name() issue.Stage
	Run(s *State) []issue.Issue
}

// Stages is the pipeline, in order. The only place the order is defined.
var Stages = []Stage{Decode{}, Schema{}, Semantic{}, Normalize{}, Compile{}}

// Env is what a rule is compiled against.
type Env struct {
	Now      time.Time       // the reference moment: when the rule is created
	Location *time.Location  // the user's time zone (dates, ages); UTC if nil
	Catalog  catalog.Catalog // the tenant's fields, values, events, categories
}

// State is what the stages share: the input, and what each stage produced.
type State struct {
	Input []byte
	Env   Env
	wire  wireRule

	Rule      rule.Rule          // typed (after Schema), canonical (after Normalize)
	Hash      string             // identifies the canonical rule
	Statement pg.SelectStatement // a SELECT and nothing else
	Warnings  []string           // accepted, but the marketer should know
}

// Result is a rule that passed every stage.
type Result struct {
	Rule      rule.Rule
	Hash      string
	Statement pg.SelectStatement
	Warnings  []string
}

// SQL returns the statement's text and bind parameters.
func (r Result) SQL() (string, []any) { return r.Statement.Sql() }

// Run runs raw JSON through every stage.
func Run(input []byte, env Env) (Result, error) {
	return run(&State{Input: input, Env: env}, Stages)
}

// RunRule runs an already typed rule from the Schema stage's checks on.
func RunRule(r rule.Rule, env Env) (Result, error) {
	return run(&State{Rule: r, Env: env}, []Stage{schemaChecks{}, Semantic{}, Normalize{}, Compile{}})
}

func run(s *State, stages []Stage) (Result, error) {
	if s.Env.Now.IsZero() {
		return Result{}, errors.New("pipeline: Env.Now is required")
	}
	if s.Env.Location == nil {
		s.Env.Location = time.UTC
	}
	for _, st := range stages {
		if issues := st.Run(s); len(issues) > 0 {
			return Result{}, &issue.InvalidError{Issues: issues}
		}
	}
	return Result{Rule: s.Rule, Hash: s.Hash, Statement: s.Statement, Warnings: s.Warnings}, nil
}

// schemaChecks is the Schema stage without decoding, for rules built in Go.
type schemaChecks struct{}

func (schemaChecks) Name() issue.Stage { return issue.StageSchema }
func (schemaChecks) Run(s *State) []issue.Issue {
	return Schema{}.validators(s)
}
