package dsl

import (
	"fmt"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"

	"github.com/rsemihkoca/scc/scc-backend/dsl/crm/table"
)

// Every identifier below comes from the generated table types (crm/table, from scc-db); every
// value becomes a bind parameter. Nothing in this file builds SQL text.

// minorPerMajor: amounts are stored in minor units (kuruş); rules speak in major units (TL).
const minorPerMajor = 100

// AudienceCounts is the shape of a compiled query's single result row.
type AudienceCounts struct {
	Total int64 `alias:"total"`
	SMS   int64 `alias:"sms"`
	Email int64 `alias:"email"`
}

// compile builds: how many contacts match, and how many of them granted sms / email.
func compile(r Rule, now time.Time, loc *time.Location) pg.SelectStatement {
	contacts := table.Contacts
	sms := table.Consents.AS("sms")
	email := table.Consents.AS("email")

	granted := func(c *table.ConsentsTable, ch Channel) pg.BoolExpression {
		return c.ContactID.EQ(contacts.ID).
			AND(c.Channel.EQ(pg.String(string(ch)))).
			AND(c.Status.EQ(pg.String("granted")))
	}

	where := []pg.BoolExpression{pg.Bool(true)}
	for _, c := range r.Conditions {
		where = append(where, condition(c, now, loc))
	}

	return pg.SELECT(
		pg.COUNT(contacts.ID).AS("total"),
		pg.COUNT(sms.ContactID).AS("sms"),
		pg.COUNT(email.ContactID).AS("email"),
	).FROM(
		contacts.
			LEFT_JOIN(sms, granted(sms, SMS)).
			LEFT_JOIN(email, granted(email, Email)),
	).WHERE(pg.AND(where...))
}

func condition(c Condition, now time.Time, loc *time.Location) pg.BoolExpression {
	contacts := table.Contacts
	switch c := c.(type) {
	case Attribute:
		col := attributeColumn(c.Field)
		values := make([]pg.Expression, len(c.Values))
		for i, v := range c.Values {
			values[i] = pg.String(v)
		}
		if c.Op == OpNotIn {
			return col.NOT_IN(values...)
		}
		return col.IN(values...)

	case Age:
		// Age in whole years at `now`, in the user's zone; compared on birth_date so the index is usable.
		today := now.In(loc)
		parts := []pg.BoolExpression{pg.Bool(true)}
		if c.Min != nil { // born on or before today minus Min years
			parts = append(parts, contacts.BirthDate.LT_EQ(pg.DateT(today.AddDate(-*c.Min, 0, 0))))
		}
		if c.Max != nil { // younger than Max+1
			parts = append(parts, contacts.BirthDate.GT(pg.DateT(today.AddDate(-(*c.Max + 1), 0, 0))))
		}
		return pg.AND(parts...)

	case SignedUp:
		return contacts.SignupAt.GT_EQ(pg.TimestampzT(since(now, c.WithinDays)))

	case Event:
		e := table.Events.AS("e")
		n := 1
		if c.MinCount != nil {
			n = *c.MinCount
		}
		match := eventMatch(e, c.Event, c.Category, c.WithinDays, now)
		var has pg.BoolExpression
		if n == 1 {
			has = pg.EXISTS(pg.SELECT(e.ID).FROM(e).WHERE(match))
		} else {
			has = pg.IntExp(pg.SELECT(pg.COUNT(pg.STAR)).FROM(e).WHERE(match)).GT_EQ(pg.Int(int64(n)))
		}
		if c.Negate {
			return pg.NOT(has)
		}
		return has

	case Spend:
		e := table.Events.AS("e")
		total := pg.SELECT(pg.COALESCE(pg.SUMi(e.AmountMinor), pg.Int(0))).
			FROM(e).WHERE(eventMatch(e, Purchase, c.Category, c.WithinDays, now))
		return pg.IntExp(total).GT(pg.Int(int64(c.Over) * minorPerMajor))
	}
	panic(fmt.Sprintf("dsl: no compiler for condition %T", c)) // the condition set is closed
}

// eventMatch: events of this contact, of this type, optionally in a category and within a window
// that ends at now (events after the rule's reference moment are never counted).
func eventMatch(e *table.EventsTable, t EventType, cat *Category, within *int, now time.Time) pg.BoolExpression {
	m := e.ContactID.EQ(table.Contacts.ID).
		AND(e.Type.EQ(pg.String(string(t)))).
		AND(e.OccurredAt.LT_EQ(pg.TimestampzT(now)))
	if cat != nil {
		m = m.AND(e.Category.EQ(pg.String(string(*cat))))
	}
	if within != nil {
		m = m.AND(e.OccurredAt.GT_EQ(pg.TimestampzT(since(now, *within))))
	}
	return m
}

func attributeColumn(f Field) pg.ColumnString {
	switch f {
	case FieldCity:
		return table.Contacts.City
	case FieldCountry:
		return table.Contacts.Country
	case FieldGender:
		return table.Contacts.Gender
	case FieldLanguage:
		return table.Contacts.Language
	}
	panic(fmt.Sprintf("dsl: unknown field %q", f)) // fields are checked in StageSchema
}

// since is now minus n whole days: "the last 30 days" is the 30*24 hours before the reference moment.
func since(now time.Time, days int) time.Time {
	return now.Add(-time.Duration(days) * 24 * time.Hour)
}
