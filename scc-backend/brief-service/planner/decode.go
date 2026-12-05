package planner

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// UnusableError: the model answered, but not in a usable form. Raw is kept for audit.
type UnusableError struct {
	Reason string
	Raw    string
}

func (e *UnusableError) Error() string { return "planner output unusable: " + e.Reason }

// Decode reads the planner's JSON strictly and checks the envelope (not the rules: the DSL does that).
func Decode(raw []byte) (Output, error) {
	var out Output
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return Output{Raw: string(raw)}, &UnusableError{Reason: "not valid JSON: " + err.Error(), Raw: string(raw)}
	}
	out.Raw = string(raw)
	if problem := envelopeProblem(out); problem != "" {
		return out, &UnusableError{Reason: problem, Raw: string(raw)}
	}
	return out, nil
}

func envelopeProblem(o Output) string {
	switch o.Status {
	case Ready:
		if len(o.Rule) == 0 || string(o.Rule) == "null" {
			return "status ready without a rule"
		}
	case Clarify:
		if len(o.Questions) == 0 {
			return "status clarify without questions"
		}
		if len(o.Questions) > MaxQuestions {
			return fmt.Sprintf("%d questions, max %d", len(o.Questions), MaxQuestions)
		}
		for i, q := range o.Questions {
			if len(q.Options) == 0 {
				return fmt.Sprintf("question %d has no options", i+1)
			}
		}
	case Reject:
		if o.RejectReason == nil || *o.RejectReason == "" {
			return "status reject without a reason"
		}
	default:
		return fmt.Sprintf("unknown status %q", o.Status)
	}
	return ""
}
