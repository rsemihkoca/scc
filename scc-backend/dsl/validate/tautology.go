package validate

import (
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// NoTautology: a condition that every contact meets filters nothing. It is never what a brief
// asked for; seeing one means the rule was written from a misreading (found with the real model:
// "aged 0 or older", "signed up ever" in place of the real conditions).
type NoTautology struct{}

func (NoTautology) Name() string       { return "every condition filters something" }
func (NoTautology) Stage() issue.Stage { return issue.StageSemantic }

func (NoTautology) Validate(r rule.Rule, _ Context) []issue.Issue {
	var out []issue.Issue
	for i, c := range r.Conditions {
		if always(c) {
			out = append(out, issue.New(issue.StageSemantic, issue.Tautology, issue.At(i, ""),
				"every contact meets this condition, so it filters nothing; remove it or write the condition the brief asks for"))
		}
	}
	return out
}

func always(c rule.Condition) bool {
	switch c := c.(type) {
	case rule.Age:
		switch a := c.Range.(type) {
		case rule.AgeAtLeast:
			return a.Years == 0
		case rule.AgeAtMost:
			return a.Years >= MaxAge
		case rule.AgeBetween:
			return a.Min == 0 && a.Max >= MaxAge
		}
	case rule.SignedUp:
		_, ever := c.Window.(rule.Ever)
		return ever
	case rule.Spend:
		switch a := c.Amount.(type) {
		case rule.NotLess:
			return a.Value == 0
		}
	}
	return false
}
