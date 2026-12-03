// Package planner turns a marketer's brief into an audience rule (JSON DSL, D04) plus
// feedback on how the brief was read. The LLM sees the data schema and the brand's
// vocabulary (city names, categories), never customer records.
package planner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/internal/audience"
)

// PromptVersion changes whenever the prompt or the output schema changes; it is stored with
// every plan so a result can be traced to what produced it.
const PromptVersion = "plan-v1"

// Plan is what the planner returns for one brief.
type Plan struct {
	Rule     audience.Rule `json:"rule"`
	Feedback Feedback      `json:"feedback"`
	Model    string        `json:"model"`
	Prompt   string        `json:"prompt_version"`
	Raw      string        `json:"-"` // the model's raw output, stored for audit
}

// Feedback tells the marketer how the brief was understood (DISCUSSION: mapped / unmapped / assumptions).
type Feedback struct {
	Mapped      []Mapped   `json:"mapped"`
	Unmapped    []Unmapped `json:"unmapped"`
	Assumptions []string   `json:"assumptions"`
	Content     []string   `json:"content"` // parts of the brief about the message, not the audience
}

type Mapped struct {
	Phrase  string `json:"phrase"`
	Meaning string `json:"meaning"`
}

type Unmapped struct {
	Phrase string `json:"phrase"`
	Reason string `json:"reason"`
}

// Context is what the planner may know about the brand: vocabulary, not records.
type Context struct {
	BrandName string
	Currency  string
	Cities    []string
	Countries []string
	Languages []string
	Now       time.Time      // reference moment: when the rule is created
	Location  *time.Location // the user's time zone
}

// Planner produces a plan for a brief.
type Planner interface {
	Plan(ctx context.Context, brief string, bc Context) (*Plan, error)
}

// ErrUnusable means the model answered but the answer cannot be used (refusal, truncation,
// or a rule that fails validation). The raw output is kept on the error for audit.
type ErrUnusable struct {
	Reason string
	Raw    string
}

func (e *ErrUnusable) Error() string { return "planner output unusable: " + e.Reason }

// output is the structured output schema's shape.
type output struct {
	Conditions  []audience.Condition `json:"conditions"`
	Channels    []string             `json:"channels"`
	Mapped      []Mapped             `json:"mapped"`
	Unmapped    []Unmapped           `json:"unmapped"`
	Assumptions []string             `json:"assumptions"`
	Content     []string             `json:"content"`
}

// parse decodes and validates the model's JSON. Validation is the gate: nothing the model
// says reaches SQL unless it is a valid rule.
func parse(raw string) (*Plan, error) {
	var o output
	if err := json.Unmarshal([]byte(raw), &o); err != nil {
		return nil, &ErrUnusable{Reason: "not valid JSON: " + err.Error(), Raw: raw}
	}
	r := audience.Rule{Conditions: o.Conditions, Channels: o.Channels}
	if r.Conditions == nil {
		r.Conditions = []audience.Condition{}
	}
	if err := r.Validate(); err != nil {
		return nil, &ErrUnusable{Reason: err.Error(), Raw: raw}
	}
	fb := Feedback{Mapped: o.Mapped, Unmapped: o.Unmapped, Assumptions: o.Assumptions, Content: o.Content}
	nonNil(&fb)
	return &Plan{Rule: r, Feedback: fb, Raw: raw}, nil
}

func nonNil(fb *Feedback) {
	if fb.Mapped == nil {
		fb.Mapped = []Mapped{}
	}
	if fb.Unmapped == nil {
		fb.Unmapped = []Unmapped{}
	}
	if fb.Assumptions == nil {
		fb.Assumptions = []string{}
	}
	if fb.Content == nil {
		fb.Content = []string{}
	}
}

// Unconfigured is the planner used when no LLM key is set: it says so instead of guessing.
type Unconfigured struct{}

func (Unconfigured) Plan(_ context.Context, brief string, _ Context) (*Plan, error) {
	fb := Feedback{Unmapped: []Unmapped{{Phrase: brief, Reason: "LLM is not configured (ANTHROPIC_API_KEY missing), so the brief was not read. The audience below is everyone."}}}
	nonNil(&fb)
	return &Plan{Rule: audience.Rule{Conditions: []audience.Condition{}}, Feedback: fb, Model: "none", Prompt: PromptVersion}, nil
}

var errEmpty = errors.New("empty brief")

func check(brief string) error {
	if brief == "" {
		return errEmpty
	}
	return nil
}

func describeNow(bc Context) string {
	loc := bc.Location
	if loc == nil {
		loc = time.UTC
	}
	return fmt.Sprintf("%s (%s)", bc.Now.In(loc).Format("Monday 2 January 2006, 15:04"), loc)
}
