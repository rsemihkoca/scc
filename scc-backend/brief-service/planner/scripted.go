package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// Scripted is the planner for tests and for running without an API key: it answers from scripts
// of (brief substring -> raw JSON), through the same decoding as the real planner. The first
// matching entry wins.
type Scripted struct {
	Reads []Scripted1
	Rules []Scripted1

	mu        sync.Mutex
	ReadCalls []Input
	RuleCalls []Input
}

// Scripted1 is one scripted answer.
type Scripted1 struct {
	WhenBriefContains string
	OnRetry           bool // answer only a retry (the input lists problems)
	JSON              string
}

func (s *Scripted) find(script []Scripted1, in Input) (string, error) {
	for _, a := range script {
		if strings.Contains(in.Brief, a.WhenBriefContains) && a.OnRetry == (len(in.Problems) > 0) {
			return a.JSON, nil
		}
	}
	return "", fmt.Errorf("scripted planner: no answer for brief %q (retry=%v)", in.Brief, len(in.Problems) > 0)
}

func (s *Scripted) Read(_ context.Context, in Input) (Answer[Reading], error) {
	s.mu.Lock()
	s.ReadCalls = append(s.ReadCalls, in)
	s.mu.Unlock()
	raw, err := s.find(s.Reads, in)
	if err != nil {
		return Answer[Reading]{}, err
	}
	r, err := DecodeReading([]byte(raw))
	return Answer[Reading]{Value: r, Model: "scripted", Raw: raw}, err
}

func (s *Scripted) Rule(_ context.Context, in Input) (Answer[json.RawMessage], error) {
	s.mu.Lock()
	s.RuleCalls = append(s.RuleCalls, in)
	s.mu.Unlock()
	raw, err := s.find(s.Rules, in)
	return Answer[json.RawMessage]{Value: json.RawMessage(raw), Model: "scripted", Raw: raw}, err
}

// Unconfigured is used when no API key is set: every call fails as unavailable.
type Unconfigured struct{}

func (Unconfigured) Read(context.Context, Input) (Answer[Reading], error) {
	return Answer[Reading]{}, fmt.Errorf("%w: ANTHROPIC_API_KEY is not set", ErrUnavailable)
}

func (Unconfigured) Rule(context.Context, Input) (Answer[json.RawMessage], error) {
	return Answer[json.RawMessage]{}, fmt.Errorf("%w: ANTHROPIC_API_KEY is not set", ErrUnavailable)
}
