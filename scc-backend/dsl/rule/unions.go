package rule

import (
	"encoding/json"
	"time"
)

// ---- Window: which period a condition looks at --------------------------------------------

// Window is a period of time ending at (or before) the reference moment.
type Window interface {
	WindowKind() string
	isWindow()
}

// Ever: all recorded history.
type Ever struct{}

// LastDays: the N*24 hours before the reference moment ("son 30 gün").
type LastDays struct {
	Days int `json:"days"`
}

// Calendar: a named calendar period in the user's time zone ("geçen ay", "dün"). Resolved by
// code (D14), never by the AI.
type Calendar struct {
	Period Period `json:"period"`
}

// Between: from one date to another, both included, in the user's time zone.
type Between struct {
	From Date `json:"from"`
	To   Date `json:"to"`
}

type Period string

const (
	Today     Period = "today"
	Yesterday Period = "yesterday"
	ThisWeek  Period = "this_week" // weeks start on Monday
	LastWeek  Period = "last_week"
	ThisMonth Period = "this_month"
	LastMonth Period = "last_month"
	ThisYear  Period = "this_year"
	LastYear  Period = "last_year"
)

var Periods = []Period{Today, Yesterday, ThisWeek, LastWeek, ThisMonth, LastMonth, ThisYear, LastYear}

// Date is a calendar date, "YYYY-MM-DD".
type Date string

const DateLayout = "2006-01-02"

// Time parses the date as midnight in loc.
func (d Date) Time(loc *time.Location) (time.Time, error) {
	return time.ParseInLocation(DateLayout, string(d), loc)
}

func (Ever) WindowKind() string     { return "ever" }
func (LastDays) WindowKind() string { return "last_days" }
func (Calendar) WindowKind() string { return "calendar" }
func (Between) WindowKind() string  { return "between" }
func (Ever) isWindow()              {}
func (LastDays) isWindow()          {}
func (Calendar) isWindow()          {}
func (Between) isWindow()           {}

func (w Ever) MarshalJSON() ([]byte, error) { type t Ever; return withKind(w.WindowKind(), t(w)) }
func (w LastDays) MarshalJSON() ([]byte, error) {
	type t LastDays
	return withKind(w.WindowKind(), t(w))
}
func (w Calendar) MarshalJSON() ([]byte, error) {
	type t Calendar
	return withKind(w.WindowKind(), t(w))
}
func (w Between) MarshalJSON() ([]byte, error) { type t Between; return withKind(w.WindowKind(), t(w)) }

// ---- Occurrence: how many times an event happened -----------------------------------------

type Occurrence interface {
	OccurrenceKind() string
	isOccurrence()
}

// AtLeast: Count or more times (1 = "did").
type AtLeast struct {
	Count int `json:"count"`
}

// FewerThan: fewer than Count times; zero included.
type FewerThan struct {
	Count int `json:"count"`
}

// Never: not once ("did not").
type Never struct{}

func (AtLeast) OccurrenceKind() string   { return "at_least" }
func (FewerThan) OccurrenceKind() string { return "fewer_than" }
func (Never) OccurrenceKind() string     { return "never" }
func (AtLeast) isOccurrence()            {}
func (FewerThan) isOccurrence()          {}
func (Never) isOccurrence()              {}

func (o AtLeast) MarshalJSON() ([]byte, error) {
	type t AtLeast
	return withKind(o.OccurrenceKind(), t(o))
}
func (o FewerThan) MarshalJSON() ([]byte, error) {
	type t FewerThan
	return withKind(o.OccurrenceKind(), t(o))
}
func (o Never) MarshalJSON() ([]byte, error) { type t Never; return withKind(o.OccurrenceKind(), t(o)) }

// ---- Amount: a spend comparison, in whole major units (TL) --------------------------------

type Amount interface {
	AmountKind() string
	isAmount()
}

type (
	MoreThan struct {
		Value int `json:"value"`
	} // >  ("5.000 TL'den fazla")
	NotLess struct {
		Value int `json:"value"`
	} // >= ("5.000 TL ve üzeri")
	LessThan struct {
		Value int `json:"value"`
	} // <  (zero spend included)
	NotMore struct {
		Value int `json:"value"`
	} // <= (zero spend included)
)

func (MoreThan) AmountKind() string { return "more_than" }
func (NotLess) AmountKind() string  { return "at_least" }
func (LessThan) AmountKind() string { return "less_than" }
func (NotMore) AmountKind() string  { return "at_most" }
func (MoreThan) isAmount()          {}
func (NotLess) isAmount()           {}
func (LessThan) isAmount()          {}
func (NotMore) isAmount()           {}

func (a MoreThan) MarshalJSON() ([]byte, error) {
	type t MoreThan
	return withKind(a.AmountKind(), t(a))
}
func (a NotLess) MarshalJSON() ([]byte, error) { type t NotLess; return withKind(a.AmountKind(), t(a)) }
func (a LessThan) MarshalJSON() ([]byte, error) {
	type t LessThan
	return withKind(a.AmountKind(), t(a))
}
func (a NotMore) MarshalJSON() ([]byte, error) { type t NotMore; return withKind(a.AmountKind(), t(a)) }

// ---- AgeRange: whole years, inclusive -----------------------------------------------------

type AgeRange interface {
	AgeKind() string
	isAge()
}

type (
	AgeAtLeast struct {
		Years int `json:"years"`
	}
	AgeAtMost struct {
		Years int `json:"years"`
	}
	AgeBetween struct {
		Min int `json:"min"`
		Max int `json:"max"`
	}
)

func (AgeAtLeast) AgeKind() string { return "at_least" }
func (AgeAtMost) AgeKind() string  { return "at_most" }
func (AgeBetween) AgeKind() string { return "between" }
func (AgeAtLeast) isAge()          {}
func (AgeAtMost) isAge()           {}
func (AgeBetween) isAge()          {}

func (a AgeAtLeast) MarshalJSON() ([]byte, error) {
	type t AgeAtLeast
	return withKind(a.AgeKind(), t(a))
}
func (a AgeAtMost) MarshalJSON() ([]byte, error) {
	type t AgeAtMost
	return withKind(a.AgeKind(), t(a))
}
func (a AgeBetween) MarshalJSON() ([]byte, error) {
	type t AgeBetween
	return withKind(a.AgeKind(), t(a))
}

// withKind marshals v as an object and adds "kind".
func withKind(kind string, v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	m["kind"], _ = json.Marshal(kind)
	return json.Marshal(m)
}
