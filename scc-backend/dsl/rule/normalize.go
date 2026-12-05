package rule

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
)

// Normalize gives a rule one canonical form: values trimmed, sorted and de-duplicated; conditions
// and channels sorted; "both channels" written as none. Rules that mean the same are equal after it.
func Normalize(r Rule) Rule {
	out := Rule{Conditions: make([]Condition, len(r.Conditions))}
	for i, c := range r.Conditions {
		out.Conditions[i] = normalizeCondition(c)
	}
	slices.SortStableFunc(out.Conditions, func(a, b Condition) int {
		return strings.Compare(Canonical(a), Canonical(b))
	})
	out.Channels = slices.Clone(r.Channels)
	slices.Sort(out.Channels)
	out.Channels = slices.Compact(out.Channels)
	if len(out.Channels) == len(Channels) {
		out.Channels = nil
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

// Canonical is a condition's canonical text: two conditions that mean the same give the same text.
func Canonical(c Condition) string {
	return string(c.Kind()) + ":" + mustJSON(normalizeCondition(c))
}

// Hash identifies a normalised rule.
func Hash(r Rule) string {
	sum := sha256.Sum256([]byte(mustJSON(Wire(r))))
	return hex.EncodeToString(sum[:])
}

// Wire is the rule in its JSON wire form (the shape the decoder reads).
func Wire(r Rule) map[string]any {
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
		panic(err) // only this package's own types are marshalled
	}
	return string(b)
}
