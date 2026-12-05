package dsl

import (
	"fmt"
	"strings"
)

// Stage is the pipeline step that found a problem. Each stage only runs when the previous one passed.
type Stage string

const (
	StageDecode   Stage = "decode"   // JSON well-formed, size, top-level shape
	StageSchema   Stage = "schema"   // each condition matches its kind: fields, types, enums
	StageSemantic Stage = "semantic" // the rule makes sense: bounds, contradictions, vocabulary
)

// Code identifies a problem; tests and the LLM retry loop match on it.
type Code string

const (
	CodeTooLarge        Code = "too_large"
	CodeMalformed       Code = "malformed_json"
	CodeUnknownKind     Code = "unknown_kind"
	CodeBadCondition    Code = "bad_condition"
	CodeBadEnum         Code = "bad_enum"
	CodeTooMany         Code = "too_many"
	CodeOutOfRange      Code = "out_of_range"
	CodeEmptyValues     Code = "empty_values"
	CodeUnknownValue    Code = "unknown_value"
	CodeContradiction   Code = "contradiction"
	CodeDuplicateFilter Code = "duplicate_filter"
)

// Issue is one problem with a rule.
type Issue struct {
	Stage   Stage  `json:"stage"`
	Code    Code   `json:"code"`
	Path    string `json:"path"` // e.g. "conditions[2].within_days"
	Message string `json:"message"`
}

// InvalidError is returned when a rule fails a stage. It carries every issue of that stage,
// so one round trip can tell the LLM (or the user) everything that is wrong.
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

func issue(stage Stage, code Code, path, format string, a ...any) Issue {
	return Issue{Stage: stage, Code: code, Path: path, Message: fmt.Sprintf(format, a...)}
}

func cond(i int, field string) string {
	if field == "" {
		return fmt.Sprintf("conditions[%d]", i)
	}
	return fmt.Sprintf("conditions[%d].%s", i, field)
}
