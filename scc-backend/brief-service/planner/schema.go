package planner

import (
	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/llmschema"
)

// Schema is the structured output contract. The rule part comes from the DSL (one definition).
func Schema(c catalog.Catalog) map[string]any {
	str := map[string]any{"type": "string"}
	array := func(items any) map[string]any { return map[string]any{"type": "array", "items": items} }
	object := func(props map[string]any, required ...string) map[string]any {
		return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	}
	rule := map[string]any{"$ref": "#/$defs/rule"}
	nullable := func(t any) map[string]any { return map[string]any{"anyOf": []any{t, map[string]any{"type": "null"}}} }

	option := object(map[string]any{"label": str, "brief_addition": str, "rule": rule}, "label", "brief_addition", "rule")
	question := object(map[string]any{"topic": str, "question": str, "options": array(option)}, "topic", "question", "options")
	feedback := object(map[string]any{
		"mapped":      array(object(map[string]any{"phrase": str, "meaning": str}, "phrase", "meaning")),
		"assumptions": array(str),
		"unmapped":    array(object(map[string]any{"phrase": str, "reason": str}, "phrase", "reason")),
		"content":     array(str),
	}, "mapped", "assumptions", "unmapped", "content")

	root := object(map[string]any{
		"status":        map[string]any{"type": "string", "enum": []Status{Ready, Clarify, Reject}},
		"rule":          nullable(rule),
		"questions":     array(question),
		"reject_reason": nullable(str),
		"feedback":      feedback,
	}, "status", "rule", "questions", "reject_reason", "feedback")
	root["$defs"] = map[string]any{"rule": llmschema.For(c)}
	return root
}
