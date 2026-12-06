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
	"fmt"
	"time"

	"scc/dsl/catalog"
	"scc/dsl/llmschema"
)

// PromptVersion changes with every change to the prompts or the output schemas. Every version
// must pass all earlier brief cases (D13).
const PromptVersion = "plan-v9" // v9: an event has one category (two categories are asked about); v8: a list of values of one field is not OR; a phrase's window covers what was not done (v7: ask about every assumption that changes the count)

// MaxQuestions per round, MaxRounds of clarification (D15).
const (
	MaxQuestions = 5
	MaxOptions   = 4 // per question; every option costs an AI call to count
	MaxRounds    = 2
)

// Model is the port: one structured completion. Adapters: Claude (the real model), Replay (recorded
// answers, no API key), Unconfigured, plannertest.Scripted (tests); Recording decorates any of them.
// A new kind of question is a new Call, never a new method on every adapter (open/closed).
type Model interface {
	Complete(ctx context.Context, c Call, in Input) (Raw, error)
}

// Raw is a model's answer as received.
type Raw struct {
	Text  string
	Model string
}

// Call is one kind of question: its name (recordings are keyed by it), system prompt and schema.
type Call struct {
	Name   string
	System string
	Schema func(in Input) map[string]any
}

var (
	MessageCall = Call{Name: "message", System: messagePrompt, Schema: func(Input) map[string]any { return MessageSchema() }}
	ReadCall    = Call{Name: "read", System: readPrompt, Schema: func(Input) map[string]any { return ReadSchema() }}
	RuleCall    = Call{Name: "rule", System: rulePrompt, Schema: func(in Input) map[string]any { return llmschema.For(in.Catalog) }}
)

// Streamer is a model that can also hand over its answer while it is being written (the message
// text is shown as it is written). A model without it answers at once (replay, tests).
type Streamer interface {
	Stream(ctx context.Context, c Call, in Input, onText func(string)) (Raw, error)
}

// Planner asks the model and decodes its answers: the only place answers are decoded.
type Planner struct {
	Model Model
}

// Read asks how the brief reads: ready, clarify or reject.
func (p Planner) Read(ctx context.Context, in Input) (Answer[Reading], error) {
	raw, err := p.Model.Complete(ctx, ReadCall, in)
	a := Answer[Reading]{Model: raw.Model, Raw: raw.Text}
	if err != nil {
		return a, err
	}
	a.Value, err = DecodeReading([]byte(raw.Text))
	return a, err
}

// Rule asks for the audience rule of one exact brief text; the DSL pipeline checks it.
func (p Planner) Rule(ctx context.Context, in Input) (Answer[json.RawMessage], error) {
	raw, err := p.Model.Complete(ctx, RuleCall, in)
	return Answer[json.RawMessage]{Value: json.RawMessage(raw.Text), Model: raw.Model, Raw: raw.Text}, err
}

// Message writes the SMS and the email for the brief, handing over the text as it is written.
func (p Planner) Message(ctx context.Context, in Input, onText func(string)) (Answer[Message], error) {
	var raw Raw
	var err error
	if s, ok := p.Model.(Streamer); ok {
		raw, err = s.Stream(ctx, MessageCall, in, onText)
	} else {
		raw, err = p.Model.Complete(ctx, MessageCall, in)
		onText(raw.Text)
	}
	a := Answer[Message]{Model: raw.Model, Raw: raw.Text}
	if err != nil {
		return a, err
	}
	a.Value, err = DecodeMessage([]byte(raw.Text))
	return a, err
}

// Unconfigured is the model when there is neither an API key nor recordings.
type Unconfigured struct{}

func (Unconfigured) Complete(context.Context, Call, Input) (Raw, error) {
	return Raw{}, fmt.Errorf("%w: ANTHROPIC_API_KEY is not set", ErrUnavailable)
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
	Audience   []string // Message: who receives it, in words (written by code from the rule)
	Notes      []string // Message: what the brief says about the message (tone, offer)
	Request    string   // Options: the marketer's own words about what to change ("" for none)
	Current    Message  // Options: the messages as they are now (empty before any is written)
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
