package planning

import (
	"encoding/json"
	"errors"
	"fmt"
)

// AnswerRequest answers the questions of one plan. PlanID must be the brief's latest plan, so a
// stale or repeated answer (two tabs, a double click) cannot add a version.
type AnswerRequest struct {
	PlanID  int64         `json:"plan_id"`
	Answers []AnswerInput `json:"answers"`
}

// AnswerInput answers one question with an option or with the marketer's own words.
type AnswerInput struct {
	Question int    `json:"question"`
	Choice   Choice `json:"-"`
}

// Choice is OptionChoice or TextChoice ({"kind": "option" | "text", ...}).
type Choice interface{ isChoice() }

type OptionChoice struct {
	Index int `json:"index"`
}

type TextChoice struct {
	Text string `json:"text"`
}

func (OptionChoice) isChoice() {}
func (TextChoice) isChoice()   {}

func (a *AnswerInput) UnmarshalJSON(b []byte) error {
	var w struct {
		Question int             `json:"question"`
		Choice   json.RawMessage `json:"choice"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return err
	}
	var head struct {
		Kind  string `json:"kind"`
		Index int    `json:"index"`
		Text  string `json:"text"`
	}
	if err := json.Unmarshal(w.Choice, &head); err != nil {
		return fmt.Errorf("choice: %w", err)
	}
	a.Question = w.Question
	switch head.Kind {
	case "option":
		a.Choice = OptionChoice{Index: head.Index}
	case "text":
		a.Choice = TextChoice{Text: head.Text}
	default:
		return fmt.Errorf("choice.kind must be option or text, got %q", head.Kind)
	}
	return nil
}

var (
	ErrNoQuestions  = errors.New("the brief has no open questions")
	ErrStale        = errors.New("these questions are no longer current; reload the brief")
	ErrBusy         = errors.New("this brief is being planned right now; wait for it to finish")
	ErrNotRetryable = errors.New("only a failed planning attempt can be retried")
)

// BadAnswerError: an answer cannot be used (wrong index, empty, blocked text, too long).
type BadAnswerError struct{ Msg string }

func (e *BadAnswerError) Error() string { return e.Msg }

func badAnswer(format string, a ...any) error { return &BadAnswerError{Msg: fmt.Sprintf(format, a...)} }
