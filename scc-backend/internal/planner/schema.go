package planner

import "github.com/rsemihkoca/scc/scc-backend/internal/audience"

func strEnum(v []string) map[string]any { return map[string]any{"type": "string", "enum": v} }
func nullable(t map[string]any) map[string]any {
	return map[string]any{"anyOf": []any{t, map[string]any{"type": "null"}}}
}
func obj(props map[string]any) map[string]any {
	req := make([]string, 0, len(props))
	for k := range props {
		req = append(req, k)
	}
	return map[string]any{"type": "object", "properties": props, "required": req, "additionalProperties": false}
}
func kind(k string) map[string]any { return map[string]any{"type": "string", "const": k} }

var (
	intT  = map[string]any{"type": "integer"}
	strT  = map[string]any{"type": "string"}
	boolT = map[string]any{"type": "boolean"}
)

// outputSchema is the structured output contract. It mirrors audience.Condition, one
// variant per kind; structured outputs guarantee the shape, audience.Validate the values.
func outputSchema() map[string]any {
	cat := nullable(strEnum(audience.Categories))
	condition := map[string]any{"anyOf": []any{
		obj(map[string]any{"kind": kind("attribute"), "field": strEnum(audience.Fields), "op": strEnum([]string{"in", "not_in"}),
			"values": map[string]any{"type": "array", "items": strT}}),
		obj(map[string]any{"kind": kind("age"), "min_age": nullable(intT), "max_age": nullable(intT)}),
		obj(map[string]any{"kind": kind("signed_up"), "within_days": intT}),
		obj(map[string]any{"kind": kind("event"), "event": strEnum(audience.Events), "category": cat,
			"within_days": nullable(intT), "min_count": nullable(intT), "negate": boolT}),
		obj(map[string]any{"kind": kind("spend"), "over": intT, "category": cat, "within_days": nullable(intT)}),
	}}
	arr := func(items any) map[string]any { return map[string]any{"type": "array", "items": items} }
	return obj(map[string]any{
		"conditions":  arr(condition),
		"channels":    arr(strEnum(audience.Channels)),
		"mapped":      arr(obj(map[string]any{"phrase": strT, "meaning": strT})),
		"unmapped":    arr(obj(map[string]any{"phrase": strT, "reason": strT})),
		"assumptions": arr(strT),
		"content":     arr(strT),
	})
}
