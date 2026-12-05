// Package rule is the audience rule model. It holds no logic about validity or SQL.
package rule

// Rule is an audience: every condition must hold (AND). An empty rule is everyone.
type Rule struct {
	Conditions []Condition
	Channels   []Channel // empty means both
}

// Condition is one filter. The set of kinds is closed: only this package can add one (isCondition),
// and every consumer handles all kinds through Visitor.
type Condition interface {
	Kind() Kind
	isCondition()
}

// Kind names a condition type on the wire ("kind": "...").
type Kind string

const (
	KindAttribute Kind = "attribute"
	KindAge       Kind = "age"
	KindSignedUp  Kind = "signed_up"
	KindEvent     Kind = "event"
	KindSpend     Kind = "spend"
)

// Kinds lists every kind, in a fixed order.
var Kinds = []Kind{KindAttribute, KindAge, KindSignedUp, KindEvent, KindSpend}

// Attribute: a contact field is (or is not) one of the values.
type Attribute struct {
	Field  Field    `json:"field"`
	Op     Op       `json:"op"`
	Values []string `json:"values"`
}

// Age: the contact's age in whole years is within [Min, Max]; either bound may be open.
type Age struct {
	Min *int `json:"min_age"`
	Max *int `json:"max_age"`
}

// SignedUp: the contact signed up in the last WithinDays days.
type SignedUp struct {
	WithinDays int `json:"within_days"`
}

// Event: the contact did Event at least MinCount times (default 1), optionally in one category and
// in the last WithinDays days. Negate: the contact did NOT (fewer than MinCount times).
type Event struct {
	Event      EventType `json:"event"`
	Category   *Category `json:"category"`
	WithinDays *int      `json:"within_days"`
	MinCount   *int      `json:"min_count"`
	Negate     bool      `json:"negate"`
}

// Spend: the contact's purchases add up to strictly more than Over (major currency units),
// optionally in one category and in the last WithinDays days.
type Spend struct {
	Over       int       `json:"over"`
	Category   *Category `json:"category"`
	WithinDays *int      `json:"within_days"`
}

func (Attribute) Kind() Kind { return KindAttribute }
func (Age) Kind() Kind       { return KindAge }
func (SignedUp) Kind() Kind  { return KindSignedUp }
func (Event) Kind() Kind     { return KindEvent }
func (Spend) Kind() Kind     { return KindSpend }

func (Attribute) isCondition() {}
func (Age) isCondition()       {}
func (SignedUp) isCondition()  {}
func (Event) isCondition()     {}
func (Spend) isCondition()     {}

// MinCountOrDefault is how many times an Event must have happened.
func (e Event) MinCountOrDefault() int {
	if e.MinCount == nil {
		return 1
	}
	return *e.MinCount
}

// Value types. Which values exist is the tenant catalog's business, not the model's.
type (
	Field     string
	Op        string
	EventType string
	Category  string
	Channel   string
)

const (
	OpIn    Op = "in"
	OpNotIn Op = "not_in"

	Purchase EventType = "purchase" // spend sums purchases

	SMS   Channel = "sms"
	Email Channel = "email"
)

var (
	Ops      = []Op{OpIn, OpNotIn}
	Channels = []Channel{SMS, Email}
)
