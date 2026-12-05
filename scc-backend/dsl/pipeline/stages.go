package pipeline

import (
	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
	"github.com/rsemihkoca/scc/scc-backend/dsl/validate"
)

// Decode: well-formed JSON, within size, only known top-level fields.
type Decode struct{}

func (Decode) Name() issue.Stage { return issue.StageDecode }
func (Decode) Run(s *State) []issue.Issue {
	if len(s.Input) > MaxInputBytes {
		return []issue.Issue{issue.New(issue.StageDecode, issue.TooLarge, "", "input is %d bytes, max %d", len(s.Input), MaxInputBytes)}
	}
	if err := strictUnmarshal(s.Input, &s.wire); err != nil {
		return []issue.Issue{issue.New(issue.StageDecode, issue.Malformed, "", "%v", err)}
	}
	return nil
}

// Schema: every condition becomes its typed form, and every closed-set value is valid.
type Schema struct{}

func (Schema) Name() issue.Stage { return issue.StageSchema }
func (Schema) Run(s *State) []issue.Issue {
	r, issues := toRule(s.wire)
	if len(issues) > 0 {
		return issues
	}
	s.Rule = r
	return Schema{}.validators(s)
}

func (Schema) validators(s *State) []issue.Issue {
	return validate.Run(validate.ForStage(issue.StageSchema), s.Rule, s.validation())
}

// Semantic: the rule makes sense for this tenant.
type Semantic struct{}

func (Semantic) Name() issue.Stage { return issue.StageSemantic }
func (Semantic) Run(s *State) []issue.Issue {
	return validate.Run(validate.ForStage(issue.StageSemantic), s.Rule, s.validation())
}

// Normalize: one canonical form and its hash.
type Normalize struct{}

func (Normalize) Name() issue.Stage { return "normalize" }
func (Normalize) Run(s *State) []issue.Issue {
	s.Rule = rule.Normalize(s.Rule)
	s.Hash = rule.Hash(s.Rule)
	if len(s.Rule.Conditions) == 0 {
		s.Warnings = append(s.Warnings, "the rule has no conditions: the audience is every contact")
	}
	return nil
}

// Compile: the typed SELECT.
type Compile struct{}

func (Compile) Name() issue.Stage { return "compile" }
func (Compile) Run(s *State) []issue.Issue {
	s.Statement = compile.Audience(s.Rule, s.Env.Now, s.Env.Location)
	return nil
}

func (s *State) validation() validate.Context {
	return validate.Context{Catalog: s.Env.Catalog, Now: s.Env.Now, Location: s.Env.Location}
}
