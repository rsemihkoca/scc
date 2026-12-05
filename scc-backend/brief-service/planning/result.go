package planning

import (
	"github.com/rsemihkoca/scc/scc-backend/brief-service/audience"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/guard"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planner"
	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
)

// Result is what the marketer sees after one planning attempt. Exactly one of Audience,
// Questions, RejectReason or Error is set, according to Status.
type Result struct {
	Status       string             `json:"status"` // ready | clarify | reject | error
	Audience     *audience.Audience `json:"audience,omitempty"`
	Questions    []QuestionView     `json:"questions,omitempty"`
	RejectReason string             `json:"reject_reason,omitempty"`
	Findings     []guard.Finding    `json:"findings,omitempty"` // why the guard blocked the brief
	Feedback     planner.Feedback   `json:"feedback"`
	Error        string             `json:"error,omitempty"`
}

// QuestionView is a clarification question with the audience of each option.
type QuestionView struct {
	Topic    string       `json:"topic"`
	Question string       `json:"question"`
	Options  []OptionView `json:"options"`
}

type OptionView struct {
	Label         string         `json:"label"`
	BriefAddition string         `json:"brief_addition"`
	Counts        compile.Counts `json:"counts"`
}

const (
	StatusReady   = "ready"
	StatusClarify = "clarify"
	StatusReject  = "reject"
	StatusError   = "error"
)
