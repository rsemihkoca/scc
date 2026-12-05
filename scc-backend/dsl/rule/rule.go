// Package rule is the audience rule model. It holds no logic about validity or SQL.
//
// No field is ever null: where something can be absent or take different shapes, it is a closed
// set of types (a union) — a Window, an Occurrence, an Amount, an AgeRange — each with its own
// "kind" on the wire.
package rule

// Rule is an audience: every condition must hold (AND). An empty rule is everyone.
type Rule struct {
	Conditions []Condition
	Channels   []Channel // empty means both
}

// Condition is one filter. The set is closed (isCondition is unexported); every consumer handles
// all kinds through Visitor.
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

var Kinds = []Kind{KindAttribute, KindAge, KindSignedUp, KindEvent, KindSpend}

// Attribute: a contact field is (or is not) one of the values.
type Attribute struct {
	Field  Field    `json:"field"`
	Op     Op       `json:"op"`
	Values []string `json:"values"`
}

// Age: the contact's age in whole years, at the reference moment, is within Range.
type Age struct {
	Range AgeRange `json:"range"`
}

// SignedUp: the contact signed up within Window.
type SignedUp struct {
	Window Window `json:"window"`
}

// Event: how many times the contact did Event (in Category, within Window).
type Event struct {
	Event    EventType  `json:"event"`
	Category Category   `json:"category"` // AnyCategory or one category
	Window   Window     `json:"window"`
	Times    Occurrence `json:"times"`
}

// Spend: the contact's purchases (in Category, within Window) compared with Amount.
type Spend struct {
	Category Category `json:"category"`
	Window   Window   `json:"window"`
	Amount   Amount   `json:"amount"`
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

// MarshalJSON writes the condition with its kind, the same shape the decoder reads.
func (c Attribute) MarshalJSON() ([]byte, error) {
	type t Attribute
	return withKind(string(c.Kind()), t(c))
}
func (c Age) MarshalJSON() ([]byte, error) { type t Age; return withKind(string(c.Kind()), t(c)) }
func (c SignedUp) MarshalJSON() ([]byte, error) {
	type t SignedUp
	return withKind(string(c.Kind()), t(c))
}
func (c Event) MarshalJSON() ([]byte, error) { type t Event; return withKind(string(c.Kind()), t(c)) }
func (c Spend) MarshalJSON() ([]byte, error) { type t Spend; return withKind(string(c.Kind()), t(c)) }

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

	// AnyCategory: no category filter. A value, not a missing field.
	AnyCategory Category = "any"

	Purchase EventType = "purchase" // spend sums purchases

	SMS   Channel = "sms"
	Email Channel = "email"
)

var (
	Ops      = []Op{OpIn, OpNotIn}
	Channels = []Channel{SMS, Email}
)
