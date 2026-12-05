// Package compile turns a valid rule into a typed jet SELECT over the CRM schema. Every
// identifier comes from the generated table types (crm/table); every value becomes a bind
// parameter. Nothing here builds SQL text, and nothing here can write.
package compile

import (
	"fmt"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/crm/table"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// minorPerMajor: amounts are stored in minor units (kuruş); rules speak in major units (TL).
const minorPerMajor = 100

// Counts is the compiled query's single result row.
type Counts struct {
	Total int64 `json:"total"`
	SMS   int64 `json:"sms"`
	Email int64 `json:"email"`
}

// Audience returns: how many contacts match r, and how many of them granted sms / email.
// now is the rule's reference moment; loc is the user's zone (dates and ages).
func Audience(r rule.Rule, now time.Time, loc *time.Location) pg.SelectStatement {
	contacts := table.Contacts
	sms := table.Consents.AS("sms")
	email := table.Consents.AS("email")

	where := conditions{now: now, loc: loc}
	filters := []pg.BoolExpression{pg.Bool(true)}
	for _, c := range r.Conditions {
		filters = append(filters, rule.Visit[pg.BoolExpression](c, where))
	}

	return pg.SELECT(
		pg.COUNT(contacts.ID).AS("total"),
		pg.COUNT(sms.ContactID).AS("sms"),
		pg.COUNT(email.ContactID).AS("email"),
	).FROM(
		contacts.
			LEFT_JOIN(sms, granted(sms, rule.SMS)).
			LEFT_JOIN(email, granted(email, rule.Email)),
	).WHERE(pg.AND(filters...))
}

func granted(c *table.ConsentsTable, ch rule.Channel) pg.BoolExpression {
	return c.ContactID.EQ(table.Contacts.ID).
		AND(c.Channel.EQ(pg.String(string(ch)))).
		AND(c.Status.EQ(pg.String("granted")))
}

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
	parts := []pg.BoolExpression{pg.Bool(true)}
	if a.Min != nil { // born on or before today minus Min years
		parts = append(parts, table.Contacts.BirthDate.LT_EQ(pg.DateT(today.AddDate(-*a.Min, 0, 0))))
	}
	if a.Max != nil { // younger than Max+1
		parts = append(parts, table.Contacts.BirthDate.GT(pg.DateT(today.AddDate(-(*a.Max+1), 0, 0))))
	}
	return pg.AND(parts...)
}

func (w conditions) SignedUp(s rule.SignedUp) pg.BoolExpression {
	return table.Contacts.SignupAt.GT_EQ(pg.TimestampzT(daysBefore(w.now, s.WithinDays)))
}

// Event uses EXISTS / NOT EXISTS (never NOT IN, which breaks on NULLs).
func (w conditions) Event(e rule.Event) pg.BoolExpression {
	ev := table.Events.AS("e")
	match := w.events(ev, e.Event, e.Category, e.WithinDays)
	var has pg.BoolExpression
	if n := e.MinCountOrDefault(); n == 1 {
		has = pg.EXISTS(pg.SELECT(ev.ID).FROM(ev).WHERE(match))
	} else {
		has = pg.IntExp(pg.SELECT(pg.COUNT(pg.STAR)).FROM(ev).WHERE(match)).GT_EQ(pg.Int(int64(n)))
	}
	if e.Negate {
		return pg.NOT(has)
	}
	return has
}

func (w conditions) Spend(s rule.Spend) pg.BoolExpression {
	ev := table.Events.AS("e")
	total := pg.SELECT(pg.COALESCE(pg.SUMi(ev.AmountMinor), pg.Int(0))).
		FROM(ev).WHERE(w.events(ev, rule.Purchase, s.Category, s.WithinDays))
	return pg.IntExp(total).GT(pg.Int(int64(s.Over) * minorPerMajor))
}

// events: this contact's events of one type, optionally in a category and within a window that
// ends at the reference moment (later events never count).
func (w conditions) events(ev *table.EventsTable, t rule.EventType, cat *rule.Category, within *int) pg.BoolExpression {
	m := ev.ContactID.EQ(table.Contacts.ID).
		AND(ev.Type.EQ(pg.String(string(t)))).
		AND(ev.OccurredAt.LT_EQ(pg.TimestampzT(w.now)))
	if cat != nil {
		m = m.AND(ev.Category.EQ(pg.String(string(*cat))))
	}
	if within != nil {
		m = m.AND(ev.OccurredAt.GT_EQ(pg.TimestampzT(daysBefore(w.now, *within))))
	}
	return m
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

// daysBefore: "the last 30 days" is the 30*24 hours before the reference moment.
func daysBefore(now time.Time, days int) time.Time {
	return now.Add(-time.Duration(days) * 24 * time.Hour)
}
