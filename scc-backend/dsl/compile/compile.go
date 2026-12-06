// Package compile turns a valid rule into a typed jet SELECT over the CRM schema. Every
// identifier comes from the generated table types (crm/table); every value becomes a bind
// parameter. Nothing here builds SQL text, and nothing here can write.
package compile

import (
	"fmt"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"

	"scc/dsl/catalog"
	"scc/dsl/crm/table"
	"scc/dsl/rule"
)

// minorPerMajor: amounts are stored in minor units (kuruş); rules speak in major units (TL).
const minorPerMajor = 100

// Counts is the compiled query's single result row. Both: granted sms and email.
type Counts struct {
	Total int64 `json:"total"`
	SMS   int64 `json:"sms"`
	Email int64 `json:"email"`
	Both  int64 `json:"both"`
}

// Audience returns: how many contacts match r, and how many of them granted sms / email.
// now is the rule's reference moment; loc is the user's zone (dates and ages).
func Audience(r rule.Rule, now time.Time, loc *time.Location) pg.SelectStatement {
	contacts := table.Contacts
	sms := table.Consents.AS("sms")
	email := table.Consents.AS("email")

	both := pg.CASE().WHEN(sms.ContactID.IS_NOT_NULL().AND(email.ContactID.IS_NOT_NULL())).THEN(contacts.ID)

	return pg.SELECT(
		pg.COUNT(contacts.ID).AS("total"),
		pg.COUNT(sms.ContactID).AS("sms"),
		pg.COUNT(email.ContactID).AS("email"),
		pg.COUNT(both).AS("both"),
	).FROM(
		contacts.
			LEFT_JOIN(sms, granted(sms, rule.SMS)).
			LEFT_JOIN(email, granted(email, rule.Email)),
	).WHERE(where(r, now, loc))
}

// Recipients returns, for every contact matching r, its id and whether it granted sms / email
// (rows: id, sms, email). Approval freezes these (D17); the query reads no personal data.
func Recipients(r rule.Rule, now time.Time, loc *time.Location) pg.SelectStatement {
	contacts := table.Contacts
	sms := table.Consents.AS("sms")
	email := table.Consents.AS("email")
	return pg.SELECT(
		contacts.ID.AS("id"),
		sms.ContactID.IS_NOT_NULL().AS("sms"),
		email.ContactID.IS_NOT_NULL().AS("email"),
	).FROM(
		contacts.
			LEFT_JOIN(sms, granted(sms, rule.SMS)).
			LEFT_JOIN(email, granted(email, rule.Email)),
	).WHERE(where(r, now, loc)).ORDER_BY(contacts.ID)
}

// where is the rule as one boolean expression over crm.contacts.
func where(r rule.Rule, now time.Time, loc *time.Location) pg.BoolExpression {
	w := conditions{now: now, loc: loc}
	filters := []pg.BoolExpression{pg.Bool(true)}
	for _, c := range r.Conditions {
		filters = append(filters, rule.Visit[pg.BoolExpression](c, w))
	}
	return pg.AND(filters...)
}

// granted: the contact consented to the channel and has an address the send can use there
// (crm.reachable: ids only; the same rules as the send), so the counts are who it really reaches.
func granted(c *table.ConsentsTable, ch rule.Channel) pg.BoolExpression {
	usable := pg.SELECT(reachableContact).FROM(reachable).
		WHERE(reachableContact.EQ(c.ContactID).AND(reachableChannel.EQ(pg.String(string(ch)))))
	return c.ContactID.EQ(table.Contacts.ID).
		AND(c.Channel.EQ(pg.String(string(ch)))).
		AND(c.Status.EQ(pg.String("granted"))).
		AND(pg.EXISTS(usable))
}

// crm.reachable (a view: contact_id, channel), typed here as Jet would.
var (
	reachableContact = pg.IntegerColumn("contact_id")
	reachableChannel = pg.StringColumn("channel")
	reachable        = pg.NewTable("crm", "reachable", "", reachableContact, reachableChannel)
)

// conditions is the Visitor: one method per condition kind, each returning a WHERE expression.
type conditions struct {
	now time.Time
	loc *time.Location
}

func (w conditions) Attribute(a rule.Attribute) pg.BoolExpression {
	col := column(a.Field)
	values := make([]pg.Expression, len(a.Values))
	for i, v := range a.Values {
		values[i] = pg.String(v)
	}
	if a.Op == rule.OpNotIn {
		return col.NOT_IN(values...)
	}
	return col.IN(values...)
}

// Age compares birth_date with dates computed here, so the column keeps its index.
func (w conditions) Age(a rule.Age) pg.BoolExpression {
	today := w.now.In(w.loc)
	bornOnOrBefore := func(years int) pg.BoolExpression { // at least `years` old
		return table.Contacts.BirthDate.LT_EQ(pg.DateT(YearsBefore(today, years)))
	}
	bornAfter := func(years int) pg.BoolExpression { // younger than years+1
		return table.Contacts.BirthDate.GT(pg.DateT(YearsBefore(today, years+1)))
	}
	switch r := a.Range.(type) {
	case rule.AgeAtLeast:
		return bornOnOrBefore(r.Years)
	case rule.AgeAtMost:
		return bornAfter(r.Years)
	case rule.AgeBetween:
		return bornOnOrBefore(r.Min).AND(bornAfter(r.Max))
	}
	panic(fmt.Sprintf("compile: unknown age range %T", a.Range))
}

func (w conditions) SignedUp(s rule.SignedUp) pg.BoolExpression {
	return within(table.Contacts.SignupAt, w.interval(s.Window))
}

// Event uses EXISTS / NOT EXISTS (never NOT IN, which breaks on NULLs) and counts otherwise.
func (w conditions) Event(e rule.Event) pg.BoolExpression {
	ev := table.Events.AS("e")
	match := w.events(ev, e.Event, e.Category, e.Window)
	count := pg.IntExp(pg.SELECT(pg.COUNT(pg.STAR)).FROM(ev).WHERE(match))
	switch t := e.Times.(type) {
	case rule.AtLeast:
		if t.Count == 1 {
			return pg.EXISTS(pg.SELECT(ev.ID).FROM(ev).WHERE(match))
		}
		return count.GT_EQ(pg.Int(int64(t.Count)))
	case rule.FewerThan:
		return count.LT(pg.Int(int64(t.Count)))
	case rule.Never:
		return pg.NOT(pg.EXISTS(pg.SELECT(ev.ID).FROM(ev).WHERE(match)))
	}
	panic(fmt.Sprintf("compile: unknown occurrence %T", e.Times))
}

// Spend sums purchases (zero when none) and compares; amounts are in minor units.
func (w conditions) Spend(s rule.Spend) pg.BoolExpression {
	ev := table.Events.AS("e")
	total := pg.IntExp(pg.SELECT(pg.COALESCE(pg.SUMi(ev.AmountMinor), pg.Int(0))).
		FROM(ev).WHERE(w.events(ev, rule.Purchase, s.Category, s.Window)))
	minor := func(v int) pg.IntegerExpression { return pg.Int(int64(v) * minorPerMajor) }
	switch a := s.Amount.(type) {
	case rule.MoreThan:
		return total.GT(minor(a.Value))
	case rule.NotLess:
		return total.GT_EQ(minor(a.Value))
	case rule.LessThan:
		return total.LT(minor(a.Value))
	case rule.NotMore:
		return total.LT_EQ(minor(a.Value))
	}
	panic(fmt.Sprintf("compile: unknown amount %T", s.Amount))
}

// events: this contact's events of one type, optionally in one category, within a window.
func (w conditions) events(ev *table.EventsTable, t rule.EventType, cat rule.Category, win rule.Window) pg.BoolExpression {
	m := ev.ContactID.EQ(table.Contacts.ID).AND(ev.Type.EQ(pg.String(string(t))))
	if cat != rule.AnyCategory {
		m = m.AND(ev.Category.EQ(pg.String(string(cat))))
	}
	return m.AND(within(ev.OccurredAt, w.interval(win)))
}

func (w conditions) interval(win rule.Window) rule.Interval {
	i, err := rule.Resolve(win, w.now, w.loc)
	if err != nil {
		panic(fmt.Sprintf("compile: %v", err)) // windows are checked in the semantic stage
	}
	return i
}

// within: col lies in the interval.
func within(col pg.ColumnTimestampz, i rule.Interval) pg.BoolExpression {
	var to pg.BoolExpression
	if i.ToInclusive {
		to = col.LT_EQ(pg.TimestampzT(i.To))
	} else {
		to = col.LT(pg.TimestampzT(i.To))
	}
	if i.Unbounded() {
		return to
	}
	return col.GT_EQ(pg.TimestampzT(i.From)).AND(to)
}

// column maps a catalog field to its CRM column.
func column(f rule.Field) pg.ColumnString {
	switch f {
	case catalog.City:
		return table.Contacts.City
	case catalog.Country:
		return table.Contacts.Country
	case catalog.Gender:
		return table.Contacts.Gender
	case catalog.Language:
		return table.Contacts.Language
	}
	panic(fmt.Sprintf("compile: no column for field %q", f)) // fields are checked in the schema stage
}

// YearsBefore is the same calendar day n years earlier. On 29 February, in a year without one, it
// is 28 February (AddDate would give 1 March and count someone as N a day early).
func YearsBefore(day time.Time, n int) time.Time {
	y, m, d := day.Date()
	target := y - n
	if m == time.February && d == 29 && !(target%4 == 0 && (target%100 != 0 || target%400 == 0)) {
		d = 28
	}
	return time.Date(target, m, d, 0, 0, 0, 0, day.Location())
}
