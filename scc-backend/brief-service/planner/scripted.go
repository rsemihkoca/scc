package planner

import (
	"context"
	"fmt"
	"strings"
)

// Scripted is the planner for tests and for running without an API key: it answers from a script
// of (brief substring -> raw JSON answer). It goes through the same Decode as the real planner.
type Scripted struct {
	Answers []ScriptedAnswer
	Calls   []Input // every input it was asked, for assertions
}

type ScriptedAnswer struct {
	WhenBriefContains string
	OnRetry           bool // answer only the retry (the input lists problems)
	JSON              string
}

func (s *Scripted) Plan(_ context.Context, in Input) (Output, error) {
	s.Calls = append(s.Calls, in)
	for _, a := range s.Answers {
		if strings.Contains(in.Brief, a.WhenBriefContains) && a.OnRetry == (len(in.Problems) > 0) {
			out, err := Decode([]byte(a.JSON))
			out.Model = "scripted"
			return out, err
		}
	}
	return Output{}, fmt.Errorf("scripted planner: no answer for brief %q", in.Brief)
}

// Unconfigured is used when no API key is set: it says so instead of guessing.
type Unconfigured struct{}

func (Unconfigured) Plan(context.Context, Input) (Output, error) {
	reason := "The AI is not configured (ANTHROPIC_API_KEY is missing), so the brief was not read."
	return Output{Status: Reject, RejectReason: &reason, Model: "none", Raw: "{}"}, nil
}
