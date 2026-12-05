package planner

import (
	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/llmschema"
)

func object(props map[string]any) map[string]any {
	required := make([]string, 0, len(props))
	for k := range props {
		required = append(required, k)
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

var (
	str   = map[string]any{"type": "string"}
	array = func(items any) map[string]any { return map[string]any{"type": "array", "items": items} }
)

// ReadSchema: the reading, one flat object. Decode turns it into the closed union and rejects
// fields that do not belong to its status (a reject with questions, a ready with a reason).
func ReadSchema() map[string]any {
	feedback := object(map[string]any{
		"mapped":      array(object(map[string]any{"phrase": str, "meaning": str})),
		"assumptions": array(str),
		"unmapped":    array(object(map[string]any{"phrase": str, "reason": str})),
		"content":     array(str),
	})
	option := object(map[string]any{"label": str, "brief_addition": str})
	question := object(map[string]any{"topic": str, "question": str, "options": array(option)})
	return object(map[string]any{
		"status":    map[string]any{"type": "string", "enum": []Status{Ready, Clarify, Reject}},
		"questions": array(question),
		"reason":    str,
		"feedback":  feedback,
	})
}

// RuleSchema: one rule, from the DSL (one definition of the language).
func RuleSchema(c catalog.Catalog) map[string]any { return llmschema.For(c) }
