package rule

import (
	"time"
)

// ---- Window: which period a condition looks at --------------------------------------------

// Window is a period of time ending at (or before) the reference moment.
type Window interface {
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

func (Ever) isWindow()     {}
func (LastDays) isWindow() {}
func (Calendar) isWindow() {}
func (Between) isWindow()  {}

// ---- Occurrence: how many times an event happened -----------------------------------------

type Occurrence interface {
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

func (AtLeast) isOccurrence()   {}
func (FewerThan) isOccurrence() {}
func (Never) isOccurrence()     {}

// ---- Amount: a spend comparison, in whole major units (TL) --------------------------------

type Amount interface {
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

func (MoreThan) isAmount() {}
func (NotLess) isAmount()  {}
func (LessThan) isAmount() {}
func (NotMore) isAmount()  {}

// ---- AgeRange: whole years, inclusive -----------------------------------------------------

type AgeRange interface {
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

func (AgeAtLeast) isAge() {}
func (AgeAtMost) isAge()  {}
func (AgeBetween) isAge() {}
