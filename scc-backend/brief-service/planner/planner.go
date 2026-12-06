// Package planner is the AI step, in two calls with one job each:
//
//	Read — understand the brief: ready | clarify (questions with options) | reject, plus feedback
//	Rule — write the audience rule (DSL) for one exact brief text
//
// Two calls because one schema holding both the reading and the rule is beyond what structured
// outputs compile; it also separates understanding from formalising. Every option's rule is
// written from the brief exactly as it would read with that option chosen, so the count shown
// next to an option is the audience the marketer gets when choosing it.
//
// The planner only translates language into structure; every rule is checked by the DSL pipeline
// (D14). Answers are closed unions: no field is ever null.
package planner

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
)

// PromptVersion changes with every change to the prompts or the output schemas. Every version
// must pass all earlier brief cases (D13).
const PromptVersion = "plan-v5"

// MaxQuestions per round, MaxRounds of clarification (D15).
const (
	MaxQuestions = 5
	MaxOptions   = 4 // per question; every option costs an AI call to count
	MaxRounds    = 2
)

// Planner is the port. Adapters: Claude (real), Scripted (tests, no API key).
type Planner interface {
	Read(ctx context.Context, in Input) (Answer[Reading], error)
	Rule(ctx context.Context, in Input) (Answer[json.RawMessage], error)
}

// Input is everything the planner may know: the brief and the tenant's vocabulary. Never records.
type Input struct {
	Brief      string
	Catalog    catalog.Catalog
	TenantName string
	Now        time.Time
	Location   *time.Location
	FinalRound bool     // Read: no more questions; answer ready or reject
	Problems   []string // what was wrong with the previous answer, if this is a retry
}

// Answer is what the planner said, and how.
type Answer[T any] struct {
	Value T
	Model string
	Raw   string // as received, for audit
}

// ErrUnavailable: the AI could not be reached or is not configured. Not the brief's fault.
var ErrUnavailable = errors.New("the AI is unavailable")

// Status is the reading's verdict; also the union's discriminator.
type Status string

const (
	Ready   Status = "ready"
	Clarify Status = "clarify"
	Reject  Status = "reject"
)

// Reading is one of ReadyReading, ClarifyReading, RejectReading.
type Reading interface {
	Status() Status
	GetFeedback() Feedback
	isReading() // sealed: only this package's three types
}

func (ReadyReading) isReading()   {}
func (ClarifyReading) isReading() {}
func (RejectReading) isReading()  {}

// ReadyReading: the brief is clear; the rule is written next.
type ReadyReading struct {
	Feedback Feedback `json:"feedback"`
}

// ClarifyReading: questions whose answers change the audience.
type ClarifyReading struct {
	Questions []Question `json:"questions"`
	Feedback  Feedback   `json:"feedback"`
}

// RejectReading: the brief cannot or must not be run.
type RejectReading struct {
	Reason   string   `json:"reason"`
	Feedback Feedback `json:"feedback"`
}

func (ReadyReading) Status() Status   { return Ready }
func (ClarifyReading) Status() Status { return Clarify }
func (RejectReading) Status() Status  { return Reject }

func (r ReadyReading) GetFeedback() Feedback   { return r.Feedback }
func (r ClarifyReading) GetFeedback() Feedback { return r.Feedback }
func (r RejectReading) GetFeedback() Feedback  { return r.Feedback }

// Question is one clarification question.
type Question struct {
	Topic    string   `json:"topic"`    // e.g. "VIP", "time window", "channel"
	Question string   `json:"question"` // in the brief's language
	Options  []Option `json:"options"`
}

// Option is one reading of the ambiguous part. BriefAddition is what the brief gains if it is
// chosen; its rule is written from that brief.
type Option struct {
	Label         string `json:"label"`
	BriefAddition string `json:"brief_addition"`
}

// Feedback says how the brief was read. Lists are never null.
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

// OrEmpty replaces missing lists with empty ones.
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
