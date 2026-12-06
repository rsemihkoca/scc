package planner

import (
	"github.com/rsemihkoca/scc/scc-backend/dsl/llmschema"
)

// ReadSchema: the reading, one flat object, "status" first: the model decides what it is answering
// before it writes the rest (properties are written in schema order). Decode turns it into the
// closed union and rejects fields that do not belong to its status.
func ReadSchema() map[string]any {
	f := func(k string, v any) llmschema.Field { return llmschema.Field{Key: k, Value: v} }
	str, array := llmschema.String(), llmschema.ArrayOf
	feedback := llmschema.Object(
		f("mapped", array(llmschema.Object(f("phrase", str), f("meaning", str)))),
		f("assumptions", array(str)),
		f("unmapped", array(llmschema.Object(f("phrase", str), f("reason", str)))),
		f("content", array(str)),
	)
	option := llmschema.Object(f("label", str), f("brief_addition", str))
	question := llmschema.Object(f("topic", str), f("question", str), f("options", array(option)))
	return llmschema.Object(
		f("status", llmschema.EnumOf([]Status{Ready, Clarify, Reject})),
		f("reason", str),
		f("questions", array(question)),
		f("feedback", feedback),
	)
}
