package audience

import (
	"fmt"
	"strings"
	"time"
)

// Compiled is a rule as SQL over the customer data store, plus the absolute time window
// every relative "last N days" was resolved to.
type Compiled struct {
	SQL  string
	Args []any
}

// minorPerMajor converts "over" (major units) to amount_minor. Every seeded currency has 2 decimals.
const minorPerMajor = 100

// Compile turns a valid rule into a parameterised query selecting customer ids. now is the
// reference moment (the moment the rule is created). Column names come only from
// whitelists in this file, never from the rule.
func Compile(r *Rule, now time.Time) (Compiled, error) {
	if err := r.Validate(); err != nil {
		return Compiled{}, err
	}
	var b strings.Builder
	var args []any
	b.WriteString("SELECT c.id FROM customers c WHERE 1 = 1")
	for _, c := range r.Conditions {
		b.WriteString("\n  AND ")
		switch c.Kind {
		case "attribute":
			if c.Op == "not_in" {
				fmt.Fprintf(&b, "c.%s NOT IN (%s)", c.Field, marks(len(c.Values)))
			} else {
				fmt.Fprintf(&b, "c.%s IN (%s)", c.Field, marks(len(c.Values)))
			}
			for _, v := range c.Values {
				args = append(args, v)
			}
		case "age":
			var parts []string
			if c.MinAge != nil { // born on or before today minus min years
				parts = append(parts, "c.birth_date <= ?")
				args = append(args, BirthDateFor(now, *c.MinAge))
			}
			if c.MaxAge != nil { // younger than max+1
				parts = append(parts, "c.birth_date > ?")
				args = append(args, BirthDateFor(now, *c.MaxAge+1))
			}
			b.WriteString("(" + strings.Join(parts, " AND ") + ")")
		case "signed_up":
			b.WriteString("c.signup_at >= ?")
			args = append(args, Since(now, *c.WithinDays))
		case "event":
			where, wargs := eventWhere(c.Event, c.Category, c.WithinDays, now)
			n := 1
			if c.MinCount != nil {
				n = *c.MinCount
			}
			neg := ""
			if c.Negate {
				neg = "NOT "
			}
			if n == 1 {
				fmt.Fprintf(&b, "%sEXISTS (SELECT 1 FROM events e WHERE %s)", neg, where)
				args = append(args, wargs...)
			} else {
				fmt.Fprintf(&b, "%s((SELECT COUNT(*) FROM events e WHERE %s) >= ?)", neg, where)
				args = append(args, append(wargs, n)...)
			}
		case "spend":
			where, wargs := eventWhere("purchase", c.Category, c.WithinDays, now)
			fmt.Fprintf(&b, "(SELECT COALESCE(SUM(e.amount_minor), 0) FROM events e WHERE %s) > ?", where)
			args = append(args, append(wargs, *c.Over*minorPerMajor)...)
		}
	}
	return Compiled{SQL: b.String(), Args: args}, nil
}

func eventWhere(typ, category string, within *int, now time.Time) (string, []any) {
	where := "e.customer_id = c.id AND e.type = ?"
	args := []any{typ}
	if category != "" {
		where += " AND e.category = ?"
		args = append(args, category)
	}
	if within != nil {
		where += " AND e.occurred_at >= ?"
		args = append(args, Since(now, *within))
	}
	return where, args
}

func marks(n int) string {
	return strings.TrimSuffix(strings.Repeat("?, ", n), ", ")
}

// Since is now minus n days, in the stored timestamp format (RFC3339 UTC, whole seconds).
func Since(now time.Time, days int) string {
	return now.UTC().Add(-time.Duration(days) * 24 * time.Hour).Truncate(time.Second).Format(time.RFC3339)
}

// BirthDateFor is the latest birth date of someone who is at least `age` years old at now.
func BirthDateFor(now time.Time, age int) string {
	return now.AddDate(-age, 0, 0).Format("2006-01-02")
}
