// Package issue is how the pipeline reports what is wrong with a rule.
package issue

import (
	"fmt"
	"strings"
)

// Stage is the pipeline step that found a problem. A stage runs only if the previous one passed.
type Stage string

const (
	StageDecode   Stage = "decode"   // well-formed JSON, size, top-level shape
	StageSchema   Stage = "schema"   // each condition matches its kind and the catalog's closed sets
	StageSemantic Stage = "semantic" // the rule makes sense: bounds, contradictions, real values
)

// Code identifies a problem; tests and the LLM retry loop match on it.
type Code string

const (
	TooLarge        Code = "too_large"
	Malformed       Code = "malformed_json"
	UnknownKind     Code = "unknown_kind"
	BadCondition    Code = "bad_condition"
	BadEnum         Code = "bad_enum"
	TooMany         Code = "too_many"
	OutOfRange      Code = "out_of_range"
	EmptyValues     Code = "empty_values"
	UnknownValue    Code = "unknown_value"
	Contradiction   Code = "contradiction"
	DuplicateFilter Code = "duplicate_filter"
	Tautology       Code = "tautology"
)

// Issue is one problem with a rule.
type Issue struct {
	Stage   Stage  `json:"stage"`
	Code    Code   `json:"code"`
	Path    string `json:"path"` // e.g. "conditions[2].within_days"
	Message string `json:"message"`
}

func New(stage Stage, code Code, path, format string, a ...any) Issue {
	return Issue{Stage: stage, Code: code, Path: path, Message: fmt.Sprintf(format, a...)}
}

// At is the path of condition i, or of one of its fields.
func At(i int, field string) string {
	if field == "" {
		return fmt.Sprintf("conditions[%d]", i)
	}
	return fmt.Sprintf("conditions[%d].%s", i, field)
}

// InvalidError carries every issue of the stage that failed, so one round trip can report
// everything that is wrong (to the LLM or to the marketer).
type InvalidError struct {
	Issues []Issue
}

func (e *InvalidError) Error() string {
	msgs := make([]string, len(e.Issues))
	for i, is := range e.Issues {
		msgs[i] = fmt.Sprintf("%s/%s %s: %s", is.Stage, is.Code, is.Path, is.Message)
	}
	return "invalid rule: " + strings.Join(msgs, "; ")
}

// Codes lists the issues' codes (handy in tests and logs).
func (e *InvalidError) Codes() []Code {
	out := make([]Code, len(e.Issues))
	for i, is := range e.Issues {
		out[i] = is.Code
	}
	return out
}
