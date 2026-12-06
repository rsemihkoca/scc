// Package plannertest is the planner's test double.
package plannertest

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"scc/brief-service/planner"
)

// Scripted answers from scripts of (brief substring -> raw JSON), per call, and remembers every
// input it was asked. The first matching script wins. Answers go through the same decoding as the
// real model's.
type Scripted struct {
	Reads    []Script
	Rules    []Script
	Messages []Script
	Options  []Script
	Restates []Script

	mu        sync.Mutex
	ReadCalls []planner.Input
	RuleCalls []planner.Input
}

// Script is one scripted answer.
type Script struct {
	WhenBriefContains string
	OnRetry           bool // answer only a retry (the input lists problems)
	JSON              string
}

func (s *Scripted) Complete(_ context.Context, c planner.Call, in planner.Input) (planner.Raw, error) {
	s.mu.Lock()
	var script []Script
	switch c.Name {
	case planner.ReadCall.Name:
		s.ReadCalls = append(s.ReadCalls, in)
		script = s.Reads
	case planner.RuleCall.Name:
		s.RuleCalls = append(s.RuleCalls, in)
		script = s.Rules
	case planner.RestateCall.Name:
		script = s.Restates
	case planner.OptionsCall.Name:
		script = s.Options
	default:
		script = s.Messages
	}
	s.mu.Unlock()
	for _, a := range script {
		if strings.Contains(in.Brief, a.WhenBriefContains) && a.OnRetry == (len(in.Problems) > 0) {
			return planner.Raw{Text: a.JSON, Model: "scripted"}, nil
		}
	}
	return planner.Raw{}, fmt.Errorf("scripted %s: no answer for brief %q (retry=%v)", c.Name, in.Brief, len(in.Problems) > 0)
}
