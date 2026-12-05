package dsl

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
)

// normalize gives a rule one canonical form: values trimmed, sorted and deduplicated, conditions
// and channels sorted. Two rules that mean the same thing get the same Hash.
func normalize(r Rule) Rule {
	out := Rule{Conditions: make([]Condition, len(r.Conditions))}
	for i, c := range r.Conditions {
		out.Conditions[i] = normalizeCondition(c)
	}
	slices.SortStableFunc(out.Conditions, func(a, b Condition) int {
		return strings.Compare(string(a.Kind())+mustJSON(a), string(b.Kind())+mustJSON(b))
	})
	out.Channels = slices.Clone(r.Channels)
	slices.Sort(out.Channels)
	out.Channels = slices.Compact(out.Channels)
	if len(out.Channels) == len(Channels) {
		out.Channels = nil // both channels named == no restriction
	}
	return out
}

func normalizeCondition(c Condition) Condition {
	a, ok := c.(Attribute)
	if !ok {
		return c
	}
	vals := make([]string, len(a.Values))
	for i, v := range a.Values {
		vals[i] = strings.TrimSpace(v)
	}
	slices.Sort(vals)
	a.Values = slices.Compact(vals)
	return a
}

// Hash identifies a normalised rule.
func Hash(r Rule) string {
	sum := sha256.Sum256([]byte(mustJSON(Encode(r))))
	return hex.EncodeToString(sum[:])
}

// Encode is the rule's wire form, the same shape decode reads.
func Encode(r Rule) map[string]any {
	conds := make([]map[string]any, len(r.Conditions))
	for i, c := range r.Conditions {
		var m map[string]any
		_ = json.Unmarshal([]byte(mustJSON(c)), &m)
		m["kind"] = c.Kind()
		conds[i] = m
	}
	ch := r.Channels
	if ch == nil {
		ch = []Channel{}
	}
	return map[string]any{"conditions": conds, "channels": ch}
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // only our own types are marshalled
	}
	return string(b)
}
