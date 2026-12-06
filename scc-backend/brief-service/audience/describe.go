package audience

import (
	"fmt"
	"strings"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// describer writes each condition in plain words, with the absolute dates each window covers in
// the user's zone. One method per kind (Visitor).
type describer struct {
	now      time.Time
	loc      *time.Location
	currency string
}

func (d describer) window(w rule.Window) string {
	i, err := rule.Resolve(w, d.now, d.loc)
	if err != nil {
		return "(invalid window)"
	}
	if i.Unbounded() {
		return "ever"
	}
	const layout = "2 Jan 2006 15:04"
	to := i.To
	if !i.ToInclusive {
		to = to.Add(-time.Second)
	}
	return fmt.Sprintf("between %s and %s (%s)", i.From.In(d.loc).Format(layout), to.In(d.loc).Format(layout), origin(w, d.now, d.loc))
}

// origin says how the dates were computed, so the marketer can check them: "last 30 days, counted
// back from 6 Dec 2026 10:48", "last month".
func origin(w rule.Window, now time.Time, loc *time.Location) string {
	switch w := w.(type) {
	case rule.LastDays:
		return fmt.Sprintf("the last %d days, counted back from %s", w.Days, now.In(loc).Format("2 Jan 2006 15:04"))
	case rule.Calendar:
		return strings.ReplaceAll(string(w.Period), "_", " ") + ", calendar"
	case rule.Between:
		return "dates from the brief"
	}
	return ""
}

func category(c rule.Category) string {
	if c == rule.AnyCategory {
		return ""
	}
	return " " + strings.ReplaceAll(string(c), "_", " ")
}

func (d describer) Attribute(a rule.Attribute) string {
	verb := "is"
	if a.Op == rule.OpNotIn {
		verb = "is not"
	}
	return fmt.Sprintf("%s %s %s", a.Field, verb, strings.Join(a.Values, ", "))
}

func (d describer) Age(a rule.Age) string {
	switch r := a.Range.(type) {
	case rule.AgeAtLeast:
		return fmt.Sprintf("aged %d or older", r.Years)
	case rule.AgeAtMost:
		return fmt.Sprintf("aged %d or younger", r.Years)
	case rule.AgeBetween:
		return fmt.Sprintf("aged %d–%d", r.Min, r.Max)
	}
	return "age"
}

func (d describer) SignedUp(s rule.SignedUp) string { return "signed up " + d.window(s.Window) }

func (d describer) Event(e rule.Event) string {
	what := map[rule.EventType]string{"page_view": "visited the site", "cart_add": "added to cart", "purchase": "purchased"}[e.Event]
	if what == "" {
		what = string(e.Event)
	}
	what += category(e.Category)
	switch t := e.Times.(type) {
	case rule.Never:
		return fmt.Sprintf("never %s %s", what, d.window(e.Window))
	case rule.FewerThan:
		return fmt.Sprintf("%s fewer than %d times %s (including never)", what, t.Count, d.window(e.Window))
	case rule.AtLeast:
		if t.Count == 1 {
			return fmt.Sprintf("%s %s", what, d.window(e.Window))
		}
		return fmt.Sprintf("%s at least %d times %s", what, t.Count, d.window(e.Window))
	}
	return what
}

func (d describer) Spend(s rule.Spend) string {
	on := category(s.Category)
	if on != "" {
		on = " on" + on
	}
	var cmp string
	switch a := s.Amount.(type) {
	case rule.MoreThan:
		cmp = fmt.Sprintf("more than %d", a.Value)
	case rule.NotLess:
		cmp = fmt.Sprintf("%d or more", a.Value)
	case rule.LessThan:
		cmp = fmt.Sprintf("less than %d (including people who spent nothing)", a.Value)
	case rule.NotMore:
		cmp = fmt.Sprintf("%d or less (including people who spent nothing)", a.Value)
	}
	return fmt.Sprintf("spent %s %s%s %s", cmp, d.currency, on, d.window(s.Window))
}
