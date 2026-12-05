package rule

import "fmt"

// Visitor handles each condition kind. Adding a kind adds a method here, so every visitor
// (compiler, validators, ...) stops compiling until it handles the new kind.
type Visitor[T any] interface {
	Attribute(Attribute) T
	Age(Age) T
	SignedUp(SignedUp) T
	Event(Event) T
	Spend(Spend) T
}

// Visit dispatches c to the visitor method for its kind. The only type switch over conditions.
func Visit[T any](c Condition, v Visitor[T]) T {
	switch c := c.(type) {
	case Attribute:
		return v.Attribute(c)
	case Age:
		return v.Age(c)
	case SignedUp:
		return v.SignedUp(c)
	case Event:
		return v.Event(c)
	case Spend:
		return v.Spend(c)
	}
	panic(fmt.Sprintf("rule: unknown condition %T", c)) // unreachable: the set is closed
}
