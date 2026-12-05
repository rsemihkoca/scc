package audience

import (
	"fmt"
	"strings"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// describer writes each condition in plain words, with absolute dates (the marketer sees exactly
// which days a window covers). One method per kind (Visitor).
type describer struct {
	now time.Time
	loc *time.Location
}

func (d describer) since(days *int) string {
	if days == nil {
		return "ever"
	}
	from := d.now.Add(-time.Duration(*days) * 24 * time.Hour).In(d.loc)
	return fmt.Sprintf("in the last %d days (since %s)", *days, from.Format("2 Jan 2006 15:04"))
}

func (d describer) Attribute(a rule.Attribute) string {
	verb := "is"
	if a.Op == rule.OpNotIn {
		verb = "is not"
	}
	return fmt.Sprintf("%s %s %s", a.Field, verb, strings.Join(a.Values, ", "))
}

func (d describer) Age(a rule.Age) string {
	switch {
	case a.Min != nil && a.Max != nil:
		return fmt.Sprintf("aged %d–%d", *a.Min, *a.Max)
	case a.Min != nil:
		return fmt.Sprintf("aged %d or older", *a.Min)
	default:
		return fmt.Sprintf("aged %d or younger", *a.Max)
	}
}

func (d describer) SignedUp(s rule.SignedUp) string {
	return "signed up " + d.since(&s.WithinDays)
}

func (d describer) Event(e rule.Event) string {
	what := map[rule.EventType]string{"page_view": "viewed", "cart_add": "added to cart", "purchase": "purchased"}[e.Event]
	if what == "" {
		what = string(e.Event)
	}
	if e.Category != nil {
		what += " " + strings.ReplaceAll(string(*e.Category), "_", " ")
	}
	times := ""
	if n := e.MinCountOrDefault(); n > 1 {
		times = fmt.Sprintf(" at least %d times", n)
	}
	not := ""
	if e.Negate {
		not = "has NOT "
	}
	return fmt.Sprintf("%s%s%s %s", not, what, times, d.since(e.WithinDays))
}

func (d describer) Spend(s rule.Spend) string {
	on := ""
	if s.Category != nil {
		on = " on " + strings.ReplaceAll(string(*s.Category), "_", " ")
	}
	return fmt.Sprintf("spent more than %d TL%s %s", s.Over, on, d.since(s.WithinDays))
}
