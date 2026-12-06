package planning

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"scc/brief-service/audience"
	"scc/brief-service/guard"
	"scc/brief-service/planner"
	"scc/dsl/compile"
	"scc/dsl/rule"
)

// Outcome is what the marketer sees for a brief version: exactly one of Planning, Ready, Clarify,
// Rejected or Failed. On the wire it is an object with a "status" (a closed union; no nulls).
type Outcome interface {
	Status() string
	isOutcome() // sealed: only this package's five types
}

// Planning: an attempt is running for this version (stored with the version, so every reader,
// another tab or a refreshed page, sees it and nobody starts a second one).
type Planning struct {
	Since    time.Time       `json:"since"`
	Progress AttemptProgress `json:"progress" doc:"where the attempt is now (not stored)"`
}

// Ready: the audience, counted.
type Ready struct {
	Audience audience.Audience `json:"audience"`
	Feedback planner.Feedback  `json:"feedback"`
}

// Clarify: questions whose options are counted.
type Clarify struct {
	Questions []QuestionView   `json:"questions"`
	Feedback  planner.Feedback `json:"feedback"`
}

// Rejected: the brief cannot or must not be run. Findings is what the guard matched (may be empty).
type Rejected struct {
	Reason   string           `json:"reason"`
	Findings []guard.Finding  `json:"findings"`
	Feedback planner.Feedback `json:"feedback"`
}

// Failed: something went wrong that is not the brief's fault; the attempt can be retried.
type Failed struct {
	Error string `json:"error"`
}

const (
	StatusPlanning = "planning"
	StatusReady    = "ready"
	StatusClarify  = "clarify"
	StatusReject   = "reject"
	StatusError    = "error"
)

func (Planning) isOutcome() {}
func (Ready) isOutcome()    {}
func (Clarify) isOutcome()  {}
func (Rejected) isOutcome() {}
func (Failed) isOutcome()   {}

func (Planning) Status() string { return StatusPlanning }
func (Ready) Status() string    { return StatusReady }
func (Clarify) Status() string  { return StatusClarify }
func (Rejected) Status() string { return StatusReject }
func (Failed) Status() string   { return StatusError }

// QuestionView is a clarification question with the audience of each option.
type QuestionView struct {
	Topic    string       `json:"topic"`
	Question string       `json:"question"`
	Options  []OptionView `json:"options"`
}

type OptionView struct {
	Label         string          `json:"label"`
	BriefAddition string          `json:"brief_addition"`
	Counts        compile.Counts  `json:"counts"`
	Conditions    []string        `json:"conditions" doc:"what the option counts, written by code from its rule (D22)"`
	Kinds         []string        `json:"kinds" doc:"what each condition filters on, same order"`
	Channels      []rule.Channel  `json:"channels" enum:"sms,email" doc:"empty means both"`
	Rule          json.RawMessage `json:"rule" doc:"the option's validated rule; reused when it is chosen"`
}

// MarshalOutcome writes the outcome with its status.
func MarshalOutcome(o Outcome) (json.RawMessage, error) {
	b, err := json.Marshal(o)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	m["status"], _ = json.Marshal(o.Status())
	return json.Marshal(m)
}

// Outcomes is the union's registry: each status and its type. The only list of them: decoding and
// the API's schema (oneOf with a discriminator) both come from it.
var Outcomes = map[string]Outcome{
	StatusPlanning: Planning{},
	StatusReady:    Ready{},
	StatusClarify:  Clarify{},
	StatusReject:   Rejected{},
	StatusError:    Failed{},
}

// UnmarshalOutcome reads a stored outcome back into its type.
func UnmarshalOutcome(raw []byte) (Outcome, error) {
	var head struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return nil, err
	}
	return decodeMember[Outcome](Outcomes, head.Status, raw)
}

// decodeMember decodes raw into the registry's type for key.
func decodeMember[T any](registry map[string]T, key string, raw []byte) (T, error) {
	var zero T
	member, ok := registry[key]
	if !ok {
		return zero, fmt.Errorf("unknown kind %q", key)
	}
	v := reflect.New(reflect.TypeOf(member))
	if err := json.Unmarshal(raw, v.Interface()); err != nil {
		return zero, err
	}
	return v.Elem().Interface().(T), nil
}
