package dsl

// JSONSchema is the rule's JSON Schema for the LLM's structured output. It is built from the same
// enums the parser uses, so the language has one definition. Structured outputs guarantee the
// shape; numeric bounds are not expressible there and are enforced in StageSemantic.
func JSONSchema() map[string]any {
	str := map[string]any{"type": "string"}
	integer := map[string]any{"type": "integer"}
	boolean := map[string]any{"type": "boolean"}
	nullable := func(t map[string]any) map[string]any {
		return map[string]any{"anyOf": []any{t, map[string]any{"type": "null"}}}
	}
	enum := func(values any) map[string]any { return map[string]any{"type": "string", "enum": values} }
	array := func(items any) map[string]any { return map[string]any{"type": "array", "items": items} }
	object := func(kind Kind, props map[string]any) map[string]any {
		props["kind"] = map[string]any{"type": "string", "const": kind}
		required := make([]string, 0, len(props))
		for k := range props {
			required = append(required, k)
		}
		return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	}
	category := nullable(enum(Categories))

	condition := map[string]any{"anyOf": []any{
		object(KindAttribute, map[string]any{"field": enum(Fields), "op": enum(Ops), "values": array(str)}),
		object(KindAge, map[string]any{"min_age": nullable(integer), "max_age": nullable(integer)}),
		object(KindSignedUp, map[string]any{"within_days": integer}),
		object(KindEvent, map[string]any{"event": enum(EventTypes), "category": category,
			"within_days": nullable(integer), "min_count": nullable(integer), "negate": boolean}),
		object(KindSpend, map[string]any{"over": integer, "category": category, "within_days": nullable(integer)}),
	}}
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"conditions": array(condition),
			"channels":   array(enum(Channels)),
		},
		"required":             []string{"conditions", "channels"},
		"additionalProperties": false,
	}
}
