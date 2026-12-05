package dsl

import (
	"fmt"
	"slices"
	"strings"
)

// Limits the JSON schema cannot express (structured outputs support no numeric or size bounds).
const (
	MaxConditions = 20
	MaxValues     = 100
	MaxDays       = 3650
	MaxAge        = 120
	MaxCount      = 1000
	MaxSpend      = 1_000_000_000
)

// Vocabulary is the tenant's actual values. When set, attribute values must come from it, so a
// misspelled or invented city ("Istanbul" for "İstanbul") is reported instead of matching nobody.
type Vocabulary struct {
	Cities, Countries, Languages []string
}

// Check is one semantic rule. Add a Check to semanticChecks when a new case shows a rule that
// passes the schema but must not be accepted; give it a test case in tests/pipeline_test.go.
type Check struct {
	Name string
	Run  func(r Rule, v Vocabulary) []Issue
}

var semanticChecks = []Check{
	{"limits: condition count", checkConditionCount},
	{"limits: values, days, ages, counts, amounts", checkBounds},
	{"vocabulary: attribute values exist in the tenant's data", checkVocabulary},
	{"contradiction: the same value both required and excluded", checkAttributeContradiction},
	{"contradiction: an event both required and excluded", checkEventContradiction},
	{"duplicate: the same filter twice", checkDuplicates},
}

// SemanticChecks lists the checks by name, in order (documentation and tests).
func SemanticChecks() []string {
	names := make([]string, len(semanticChecks))
	for i, c := range semanticChecks {
		names[i] = c.Name
	}
	return names
}

func checkSemantics(r Rule, v Vocabulary) []Issue {
	var out []Issue
	for _, c := range semanticChecks {
		out = append(out, c.Run(r, v)...)
	}
	return out
}

func semantic(code Code, path, format string, a ...any) Issue {
	return issue(StageSemantic, code, path, format, a...)
}

func checkConditionCount(r Rule, _ Vocabulary) []Issue {
	if len(r.Conditions) > MaxConditions {
		return []Issue{semantic(CodeTooMany, "conditions", "%d conditions, max %d", len(r.Conditions), MaxConditions)}
	}
	return nil
}

func checkBounds(r Rule, _ Vocabulary) []Issue {
	var out []Issue
	inRange := func(path string, v *int, lo, hi int) {
		if v != nil && (*v < lo || *v > hi) {
			out = append(out, semantic(CodeOutOfRange, path, "%d is outside %d..%d", *v, lo, hi))
		}
	}
	for i, c := range r.Conditions {
		switch c := c.(type) {
		case Attribute:
			if len(c.Values) == 0 {
				out = append(out, semantic(CodeEmptyValues, cond(i, "values"), "at least one value is required"))
			}
			if len(c.Values) > MaxValues {
				out = append(out, semantic(CodeTooMany, cond(i, "values"), "%d values, max %d", len(c.Values), MaxValues))
			}
			for _, val := range c.Values {
				if strings.TrimSpace(val) == "" {
					out = append(out, semantic(CodeEmptyValues, cond(i, "values"), "empty value"))
				}
			}
		case Age:
			if c.Min == nil && c.Max == nil {
				out = append(out, semantic(CodeOutOfRange, cond(i, ""), "age needs min_age or max_age"))
			}
			inRange(cond(i, "min_age"), c.Min, 0, MaxAge)
			inRange(cond(i, "max_age"), c.Max, 0, MaxAge)
			if c.Min != nil && c.Max != nil && *c.Min > *c.Max {
				out = append(out, semantic(CodeContradiction, cond(i, ""), "min_age %d > max_age %d", *c.Min, *c.Max))
			}
		case SignedUp:
			inRange(cond(i, "within_days"), &c.WithinDays, 1, MaxDays)
		case Event:
			inRange(cond(i, "within_days"), c.WithinDays, 1, MaxDays)
			inRange(cond(i, "min_count"), c.MinCount, 1, MaxCount)
		case Spend:
			inRange(cond(i, "over"), &c.Over, 0, MaxSpend)
			inRange(cond(i, "within_days"), c.WithinDays, 1, MaxDays)
		}
	}
	return out
}

func checkVocabulary(r Rule, v Vocabulary) []Issue {
	known := map[Field][]string{FieldCity: v.Cities, FieldCountry: v.Countries, FieldLanguage: v.Languages}
	var out []Issue
	for i, c := range r.Conditions {
		a, ok := c.(Attribute)
		if !ok || len(known[a.Field]) == 0 {
			continue
		}
		for _, val := range a.Values {
			if !slices.Contains(known[a.Field], val) {
				out = append(out, semantic(CodeUnknownValue, cond(i, "values"), "%s %q does not exist in the tenant's data", a.Field, val))
			}
		}
	}
	return out
}

// checkAttributeContradiction: "city in [A]" and "city not_in [A]" can never both hold.
func checkAttributeContradiction(r Rule, _ Vocabulary) []Issue {
	required := map[Field]map[string]int{}
	var out []Issue
	for i, c := range r.Conditions {
		if a, ok := c.(Attribute); ok && a.Op == OpIn {
			if required[a.Field] == nil {
				required[a.Field] = map[string]int{}
			}
			for _, v := range a.Values {
				required[a.Field][v] = i
			}
		}
	}
	for i, c := range r.Conditions {
		a, ok := c.(Attribute)
		if !ok || a.Op != OpNotIn {
			continue
		}
		in := required[a.Field]
		if len(in) == 0 {
			continue
		}
		remaining := 0
		for v := range in {
			if !slices.Contains(a.Values, v) {
				remaining++
			}
		}
		if remaining == 0 {
			out = append(out, semantic(CodeContradiction, cond(i, "values"), "excludes every %s that another condition requires", a.Field))
		}
	}
	return out
}

// checkEventContradiction: "did X in window W" and "did not do X in window W" (same category).
func checkEventContradiction(r Rule, _ Vocabulary) []Issue {
	type key struct {
		event    EventType
		category Category
		days     int
		count    int
	}
	k := func(e Event) key {
		out := key{event: e.Event, count: 1}
		if e.Category != nil {
			out.category = *e.Category
		}
		if e.WithinDays != nil {
			out.days = *e.WithinDays
		}
		if e.MinCount != nil {
			out.count = *e.MinCount
		}
		return out
	}
	seen := map[key]map[bool]bool{}
	var out []Issue
	for i, c := range r.Conditions {
		e, ok := c.(Event)
		if !ok {
			continue
		}
		kk := k(e)
		if seen[kk] == nil {
			seen[kk] = map[bool]bool{}
		}
		if seen[kk][!e.Negate] {
			out = append(out, semantic(CodeContradiction, cond(i, ""), "the same %s is both required and excluded", e.Event))
		}
		seen[kk][e.Negate] = true
	}
	return out
}

func checkDuplicates(r Rule, _ Vocabulary) []Issue {
	seen := map[string]int{}
	var out []Issue
	for i, c := range r.Conditions {
		key := canonical(c)
		if j, ok := seen[key]; ok {
			out = append(out, semantic(CodeDuplicateFilter, cond(i, ""), "same as conditions[%d]", j))
			continue
		}
		seen[key] = i
	}
	return out
}

// canonical is a condition's normalised JSON form (see normalize.go); equal filters give equal strings.
func canonical(c Condition) string {
	return fmt.Sprintf("%s:%s", c.Kind(), mustJSON(normalizeCondition(c)))
}
