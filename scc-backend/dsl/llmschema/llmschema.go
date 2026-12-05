// Package llmschema builds the JSON Schema the LLM's structured output must follow, from one
// tenant's catalog. The language has one definition: the same closed sets the validators check.
// Structured outputs guarantee the shape; numeric bounds are not expressible there and are
// enforced by validate.Limits.
package llmschema

import (
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// For returns the rule schema for a tenant.
func For(c catalog.Catalog) map[string]any {
	category := nullable(enum(c.Categories))
	condition := map[string]any{"anyOf": []any{
		object(rule.KindAttribute, map[string]any{"field": enum(c.FieldNames()), "op": enum(rule.Ops), "values": array(str())}),
		object(rule.KindAge, map[string]any{"min_age": nullable(integer()), "max_age": nullable(integer())}),
		object(rule.KindSignedUp, map[string]any{"within_days": integer()}),
		object(rule.KindEvent, map[string]any{"event": enum(c.Events), "category": category,
			"within_days": nullable(integer()), "min_count": nullable(integer()), "negate": boolean()}),
		object(rule.KindSpend, map[string]any{"over": integer(), "category": category, "within_days": nullable(integer())}),
	}}
	return map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"conditions": array(condition), "channels": array(enum(rule.Channels))},
		"required":             []string{"conditions", "channels"},
		"additionalProperties": false,
	}
}

func str() map[string]any     { return map[string]any{"type": "string"} }
func integer() map[string]any { return map[string]any{"type": "integer"} }
func boolean() map[string]any { return map[string]any{"type": "boolean"} }
func array(items any) map[string]any {
	return map[string]any{"type": "array", "items": items}
}
func enum[T any](values []T) map[string]any { return map[string]any{"type": "string", "enum": values} }
func nullable(t map[string]any) map[string]any {
	return map[string]any{"anyOf": []any{t, map[string]any{"type": "null"}}}
}

// object is one condition kind: closed, every property required, "kind" fixed.
func object(kind rule.Kind, props map[string]any) map[string]any {
	props["kind"] = map[string]any{"type": "string", "const": kind}
	required := make([]string, 0, len(props))
	for k := range props {
		required = append(required, k)
	}
	slices.Sort(required)
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}
