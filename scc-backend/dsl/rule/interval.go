package rule

import (
	"fmt"
	"time"
)

// Interval is a resolved Window: from From (inclusive; zero means "since records began") to To
// (inclusive if ToInclusive, otherwise exclusive). To never passes the reference moment.
type Interval struct {
	From        time.Time
	To          time.Time
	ToInclusive bool
}

// Unbounded reports whether the interval starts at the beginning of the records.
func (i Interval) Unbounded() bool { return i.From.IsZero() }

// Resolve turns a window into an interval at the reference moment now, in the user's zone.
// Code, not the AI, does every date calculation (D14).
func Resolve(w Window, now time.Time, loc *time.Location) (Interval, error) {
	upToNow := func(from time.Time) Interval { return Interval{From: from, To: now, ToInclusive: true} }
	closed := func(from, to time.Time) Interval {
		if to.After(now) {
			return upToNow(from)
		}
		return Interval{From: from, To: to}
	}
	local := now.In(loc)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	monday := midnight.AddDate(0, 0, -((int(midnight.Weekday()) + 6) % 7))
	month := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)
	year := time.Date(local.Year(), 1, 1, 0, 0, 0, 0, loc)

	switch w := w.(type) {
	case Ever:
		return upToNow(time.Time{}), nil
	case LastDays:
		return upToNow(now.Add(-time.Duration(w.Days) * 24 * time.Hour)), nil
	case Calendar:
		switch w.Period {
		case Today:
			return upToNow(midnight), nil
		case Yesterday:
			return closed(midnight.AddDate(0, 0, -1), midnight), nil
		case ThisWeek:
			return upToNow(monday), nil
		case LastWeek:
			return closed(monday.AddDate(0, 0, -7), monday), nil
		case ThisMonth:
			return upToNow(month), nil
		case LastMonth:
			return closed(month.AddDate(0, -1, 0), month), nil
		case ThisYear:
			return upToNow(year), nil
		case LastYear:
			return closed(year.AddDate(-1, 0, 0), year), nil
		}
		return Interval{}, fmt.Errorf("unknown period %q", w.Period)
	case Between:
		from, err := w.From.Time(loc)
		if err != nil {
			return Interval{}, fmt.Errorf("from: %v", err)
		}
		to, err := w.To.Time(loc)
		if err != nil {
			return Interval{}, fmt.Errorf("to: %v", err)
		}
		return closed(from, to.AddDate(0, 0, 1)), nil // "to" is included: up to the next midnight
	}
	return Interval{}, fmt.Errorf("unknown window %T", w)
}

// Within reports whether a lies inside b (b starts no later and ends no earlier).
func (a Interval) Within(b Interval) bool {
	startsInside := b.Unbounded() || (!a.Unbounded() && !a.From.Before(b.From))
	return startsInside && !a.To.After(b.To)
}
