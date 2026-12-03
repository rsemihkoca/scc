// Package audience is the segment rule language (JSON DSL, DECISIONS D04): its types, the
// validator, and the compiler to parameterised SQL over one brand's customer data.
// The LLM only ever produces a Rule; it never writes SQL and never sees customer records.
package audience

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Rule is an audience: every condition must hold (AND). OR within one field is "in" with
// several values. An empty rule is everyone.
type Rule struct {
	Conditions []Condition `json:"conditions"`
	// Channels the brief asks for; both when it names none.
	Channels []string `json:"channels"`
}

// Condition is one filter. Kind decides which other fields apply; the rest stay empty.
type Condition struct {
	Kind string `json:"kind"` // attribute | age | signed_up | event | spend

	// attribute
	Field  string   `json:"field,omitempty"` // city | country | gender | language
	Op     string   `json:"op,omitempty"`    // in | not_in
	Values []string `json:"values,omitempty"`

	// age (inclusive, in whole years)
	MinAge *int `json:"min_age,omitempty"`
	MaxAge *int `json:"max_age,omitempty"`

	// signed_up, event, spend: only the last N days. Empty means all time.
	WithinDays *int `json:"within_days,omitempty"`

	// event
	Event    string `json:"event,omitempty"`     // page_view | cart_add | purchase
	Category string `json:"category,omitempty"`  // optional, see Categories
	MinCount *int   `json:"min_count,omitempty"` // at least N such events; default 1
	Negate   bool   `json:"negate,omitempty"`    // the customer has NO such event (count below min_count)

	// spend: total purchase amount strictly over this, in major units of the brand currency.
	Over *int `json:"over,omitempty"`
}

var (
	Kinds      = []string{"attribute", "age", "signed_up", "event", "spend"}
	Fields     = []string{"city", "country", "gender", "language"}
	Events     = []string{"page_view", "cart_add", "purchase"}
	Categories = []string{"skin_care", "makeup", "hair_care", "fragrance", "body_care"}
	Genders    = []string{"female", "male", "unspecified"}
	Channels   = []string{"sms", "email"}
)

const (
	maxConditions = 20
	maxValues     = 100
	maxDays       = 3650
)

// ErrInvalid wraps every validation failure.
var ErrInvalid = errors.New("invalid rule")

func invalid(i int, format string, a ...any) error {
	return fmt.Errorf("%w: condition %d: %s", ErrInvalid, i+1, fmt.Sprintf(format, a...))
}

// Validate checks the rule against the language. It is the only gate between LLM output and SQL.
func (r *Rule) Validate() error {
	if len(r.Conditions) > maxConditions {
		return fmt.Errorf("%w: at most %d conditions", ErrInvalid, maxConditions)
	}
	for _, ch := range r.Channels {
		if !slices.Contains(Channels, ch) {
			return fmt.Errorf("%w: unknown channel %q", ErrInvalid, ch)
		}
	}
	for i, c := range r.Conditions {
		if err := c.validate(i); err != nil {
			return err
		}
	}
	return nil
}

func (c *Condition) validate(i int) error {
	posDays := func() error {
		if c.WithinDays != nil && (*c.WithinDays < 1 || *c.WithinDays > maxDays) {
			return invalid(i, "within_days must be 1..%d", maxDays)
		}
		return nil
	}
	switch c.Kind {
	case "attribute":
		if !slices.Contains(Fields, c.Field) {
			return invalid(i, "unknown field %q", c.Field)
		}
		if c.Op != "in" && c.Op != "not_in" {
			return invalid(i, "op must be in or not_in")
		}
		if len(c.Values) == 0 || len(c.Values) > maxValues {
			return invalid(i, "values must have 1..%d items", maxValues)
		}
		for _, v := range c.Values {
			if strings.TrimSpace(v) == "" {
				return invalid(i, "empty value")
			}
			if c.Field == "gender" && !slices.Contains(Genders, v) {
				return invalid(i, "unknown gender %q", v)
			}
		}
	case "age":
		if c.MinAge == nil && c.MaxAge == nil {
			return invalid(i, "age needs min_age or max_age")
		}
		for _, a := range []*int{c.MinAge, c.MaxAge} {
			if a != nil && (*a < 0 || *a > 120) {
				return invalid(i, "age must be 0..120")
			}
		}
		if c.MinAge != nil && c.MaxAge != nil && *c.MinAge > *c.MaxAge {
			return invalid(i, "min_age > max_age")
		}
	case "signed_up":
		if c.WithinDays == nil {
			return invalid(i, "signed_up needs within_days")
		}
		return posDays()
	case "event":
		if !slices.Contains(Events, c.Event) {
			return invalid(i, "unknown event %q", c.Event)
		}
		if c.Category != "" && !slices.Contains(Categories, c.Category) {
			return invalid(i, "unknown category %q", c.Category)
		}
		if c.MinCount != nil && (*c.MinCount < 1 || *c.MinCount > 1000) {
			return invalid(i, "min_count must be 1..1000")
		}
		return posDays()
	case "spend":
		if c.Over == nil || *c.Over < 0 {
			return invalid(i, "spend needs over >= 0")
		}
		if c.Category != "" && !slices.Contains(Categories, c.Category) {
			return invalid(i, "unknown category %q", c.Category)
		}
		return posDays()
	default:
		return invalid(i, "unknown kind %q", c.Kind)
	}
	return nil
}

// WantsChannel reports whether the rule targets ch (no channel named means both).
func (r *Rule) WantsChannel(ch string) bool {
	return len(r.Channels) == 0 || slices.Contains(r.Channels, ch)
}
