// Package dsl is the audience rule language (DECISIONS D04): what an audience is, how a rule is
// checked, and how it becomes a query. A rule can only ever become a SELECT: the compiler builds a
// typed jet SelectStatement, never SQL text, and has no way to express a write.
//
//	raw JSON (from the LLM)
//	  -> decode   : is it well-formed JSON of the right size and shape?   (StageDecode)
//	  -> parse    : does every condition match its kind's schema?         (StageSchema)
//	  -> check    : does the rule make sense?                             (StageSemantic)
//	  -> normalize: one canonical form, one hash
//	  -> compile  : typed SELECT over the CRM
package dsl

// Rule is an audience: every condition must hold (AND). An empty rule is everyone.
type Rule struct {
	Conditions []Condition
	// Channels the brief asks for; empty means both.
	Channels []Channel
}

// Condition is one filter. Each kind is its own type; the set is closed (see the switch in compile.go).
type Condition interface {
	Kind() Kind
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

// Age: the contact's age in whole years is within [Min, Max]. Either bound may be open.
type Age struct {
	Min *int `json:"min_age"`
	Max *int `json:"max_age"`
}

// SignedUp: the contact signed up in the last WithinDays days.
type SignedUp struct {
	WithinDays int `json:"within_days"`
}

// Event: the contact did Event at least MinCount times (default 1), optionally in one
// category and in the last WithinDays days. Negate: the contact did NOT (fewer than MinCount).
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

// Field is a contact attribute a rule may filter on.
type Field string

const (
	FieldCity     Field = "city"
	FieldCountry  Field = "country"
	FieldGender   Field = "gender"
	FieldLanguage Field = "language"
)

var Fields = []Field{FieldCity, FieldCountry, FieldGender, FieldLanguage}

type Op string

const (
	OpIn    Op = "in"
	OpNotIn Op = "not_in"
)

var Ops = []Op{OpIn, OpNotIn}

type EventType string

const (
	PageView EventType = "page_view"
	CartAdd  EventType = "cart_add"
	Purchase EventType = "purchase"
)

var EventTypes = []EventType{PageView, CartAdd, Purchase}

type Category string

var Categories = []Category{"skin_care", "makeup", "hair_care", "fragrance", "body_care"}

var Genders = []string{"female", "male", "unspecified"}

type Channel string

const (
	SMS   Channel = "sms"
	Email Channel = "email"
)

var Channels = []Channel{SMS, Email}
