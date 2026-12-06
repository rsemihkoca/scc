package planner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"unicode/utf8"
)

// UnusableError: the model answered, but not in a usable form. Raw is kept for audit.
type UnusableError struct {
	Reason string
	Raw    string
}

func (e *UnusableError) Error() string { return "planner output unusable: " + e.Reason }

// Limits on the planner's free text: it is shown to the marketer and, for brief_addition, merged
// into the brief. Long text is a sign of a misread or of injected content.
const (
	MaxLabel         = 200
	MaxBriefAddition = 300
	MaxFeedbackItems = 20
)

// wireReading is the reading as the schema allows it.
type wireReading struct {
	Status    Status     `json:"status"`
	Questions []Question `json:"questions"`
	Reason    string     `json:"reason"`
	Feedback  Feedback   `json:"feedback"`
}

// DecodeReading reads a reading strictly and returns the member of the union its status names.
func DecodeReading(raw []byte) (Reading, error) {
	unusable := func(format string, a ...any) error {
		return &UnusableError{Reason: fmt.Sprintf(format, a...), Raw: string(raw)}
	}
	var w wireReading
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return nil, unusable("not valid JSON: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, unusable("trailing data")
	}
	f := w.Feedback.OrEmpty()
	if len(f.Mapped) > MaxFeedbackItems || len(f.Assumptions) > MaxFeedbackItems || len(f.Unmapped) > MaxFeedbackItems || len(f.Content) > MaxFeedbackItems {
		return nil, unusable("more than %d feedback items in a list", MaxFeedbackItems)
	}
	switch w.Status {
	case Ready:
		if len(w.Questions) > 0 || w.Reason != "" {
			return nil, unusable("status ready must have no questions and no reason")
		}
		return ReadyReading{Feedback: f}, nil
	case Reject:
		if len(w.Questions) > 0 {
			return nil, unusable("status reject must have no questions")
		}
		if w.Reason == "" {
			return nil, unusable("status reject without a reason")
		}
		return RejectReading{Reason: w.Reason, Feedback: f}, nil
	case Clarify:
		if w.Reason != "" {
			return nil, unusable("status clarify must have no reason")
		}
		if problem := questionsProblem(w.Questions); problem != "" {
			return nil, unusable("%s", problem)
		}
		return ClarifyReading{Questions: w.Questions, Feedback: f}, nil
	}
	return nil, unusable("unknown status %q", w.Status)
}

func questionsProblem(qs []Question) string {
	if len(qs) == 0 {
		return "status clarify without questions"
	}
	if len(qs) > MaxQuestions {
		return fmt.Sprintf("%d questions, max %d", len(qs), MaxQuestions)
	}
	for i, q := range qs {
		if len(q.Options) == 0 || len(q.Options) > MaxOptions {
			return fmt.Sprintf("question %d must have 1-%d options", i+1, MaxOptions)
		}
		if q.Topic == "" || q.Question == "" {
			return fmt.Sprintf("question %d needs a topic and a question", i+1)
		}
		if utf8.RuneCountInString(q.Question) > MaxLabel {
			return fmt.Sprintf("question %d longer than %d characters", i+1, MaxLabel)
		}
		for j, o := range q.Options {
			if utf8.RuneCountInString(o.Label) > MaxLabel {
				return fmt.Sprintf("question %d option %d: label longer than %d characters", i+1, j+1, MaxLabel)
			}
			if o.BriefAddition == "" || utf8.RuneCountInString(o.BriefAddition) > MaxBriefAddition {
				return fmt.Sprintf("question %d option %d: brief_addition must be 1-%d characters", i+1, j+1, MaxBriefAddition)
			}
		}
	}
	return ""
}
