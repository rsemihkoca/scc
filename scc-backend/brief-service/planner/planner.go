// Package planner is the AI step: it reads a brief and answers with exactly one of
//
//	ready   — the audience rule (DSL) and how the brief was read
//	clarify — up to 5 questions; every option is a complete, executable rule
//	reject  — the brief asks for something that cannot or must not be done
//
// The planner only translates language into structure. Every rule it returns is checked by the
// DSL pipeline before anything uses it (D14).
package planner

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
)

// PromptVersion changes with every change to the prompt or the output schema. Every version must
// pass all earlier brief cases (D13).
const PromptVersion = "plan-v1"

// MaxQuestions per round, MaxRounds of clarification (D15).
const (
	MaxQuestions = 5
	MaxRounds    = 2
)

// Planner is the port. Adapters: Claude (real), Scripted (tests, no API key).
type Planner interface {
	Plan(ctx context.Context, in Input) (Output, error)
}

// Input is everything the planner may know: the brief and the tenant's vocabulary. Never records.
type Input struct {
	Brief      string
	Catalog    catalog.Catalog
	TenantName string
	Now        time.Time
	Location   *time.Location
	// FinalRound: no more questions allowed; return ready (with unmapped) or reject.
	FinalRound bool
	// Problems found in the previous answer, if this is a retry (DSL issues, too many questions).
	Problems []string
}

// Status is the planner's verdict.
type Status string

const (
	Ready   Status = "ready"
	Clarify Status = "clarify"
	Reject  Status = "reject"
)

// Output is the planner's answer, as structured output.
type Output struct {
	Status       Status          `json:"status"`
	Rule         json.RawMessage `json:"rule"`          // ready: the rule (DSL wire JSON)
	Questions    []Question      `json:"questions"`     // clarify
	RejectReason *string         `json:"reject_reason"` // reject
	Feedback     Feedback        `json:"feedback"`

	Model string `json:"-"`
	Raw   string `json:"-"` // as received, for audit
}

// Question is one clarification question.
type Question struct {
	Topic    string   `json:"topic"`    // e.g. "VIP", "time window", "channel"
	Question string   `json:"question"` // in the brief's language
	Options  []Option `json:"options"`
}

// Option is one reading of the ambiguous part. Its rule is the whole audience under that reading,
// so the system can show exactly how many people it reaches.
type Option struct {
	Label         string          `json:"label"`          // what the marketer sees
	BriefAddition string          `json:"brief_addition"` // the clarification added to the brief if chosen
	Rule          json.RawMessage `json:"rule"`
}

// Feedback says how the brief was read.
type Feedback struct {
	Mapped      []Mapped   `json:"mapped"`
	Assumptions []string   `json:"assumptions"`
	Unmapped    []Unmapped `json:"unmapped"`
	Content     []string   `json:"content"` // about the message, not the audience (tone, discount)
}

type Mapped struct {
	Phrase  string `json:"phrase"`
	Meaning string `json:"meaning"`
}

type Unmapped struct {
	Phrase string `json:"phrase"`
	Reason string `json:"reason"`
}

// OrEmpty replaces missing lists with empty ones, so clients never see null.
func (f Feedback) OrEmpty() Feedback {
	if f.Mapped == nil {
		f.Mapped = []Mapped{}
	}
	if f.Assumptions == nil {
		f.Assumptions = []string{}
	}
	if f.Unmapped == nil {
		f.Unmapped = []Unmapped{}
	}
	if f.Content == nil {
		f.Content = []string{}
	}
	return f
}
