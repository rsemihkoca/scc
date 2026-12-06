package rule

import (
	"fmt"
	"reflect"
	"strings"
)

// Union is a closed set of types told apart on the wire by "kind". Each union has one table below:
// the only place its kinds are spelled. Decoding (pipeline), writing (Encode) and the AI's schema
// (llmschema) all read the tables, so a new member is one line here (open/closed).
type Union struct {
	Def       string       // its name in the AI's schema ($defs)
	Interface reflect.Type // the Go interface every member implements
	Members   []Member
}

// Member is one type of a union and its kind.
type Member struct {
	Kind string
	Type reflect.Type
}

func member[T any](kind string) Member { return Member{Kind: kind, Type: reflect.TypeFor[T]()} }

var (
	Conditions = Union{Def: "condition", Interface: reflect.TypeFor[Condition](), Members: []Member{
		member[Attribute](string(KindAttribute)),
		member[Age](string(KindAge)),
		member[SignedUp](string(KindSignedUp)),
		member[Event](string(KindEvent)),
		member[Spend](string(KindSpend)),
	}}
	Windows = Union{Def: "window", Interface: reflect.TypeFor[Window](), Members: []Member{
		member[Ever]("ever"),
		member[LastDays]("last_days"),
		member[Calendar]("calendar"),
		member[Between]("between"),
	}}
	Occurrences = Union{Def: "times", Interface: reflect.TypeFor[Occurrence](), Members: []Member{
		member[AtLeast]("at_least"),
		member[FewerThan]("fewer_than"),
		member[Never]("never"),
	}}
	Amounts = Union{Def: "amount", Interface: reflect.TypeFor[Amount](), Members: []Member{
		member[MoreThan]("more_than"),
		member[NotLess]("at_least"),
		member[LessThan]("less_than"),
		member[NotMore]("at_most"),
	}}
	AgeRanges = Union{Def: "age_range", Interface: reflect.TypeFor[AgeRange](), Members: []Member{
		member[AgeAtLeast]("at_least"),
		member[AgeAtMost]("at_most"),
		member[AgeBetween]("between"),
	}}

	// Unions lists them all.
	Unions = []Union{Conditions, Windows, Occurrences, Amounts, AgeRanges}
)

// Kinds lists the union's kinds, in table order.
func (u Union) Kinds() []string {
	out := make([]string, len(u.Members))
	for i, m := range u.Members {
		out[i] = m.Kind
	}
	return out
}

// Find returns the member of one kind.
func (u Union) Find(kind string) (Member, bool) {
	for _, m := range u.Members {
		if m.Kind == kind {
			return m, true
		}
	}
	return Member{}, false
}

// UnionOf returns the union whose interface is t (a field's type), if any.
func UnionOf(t reflect.Type) (Union, bool) {
	for _, u := range Unions {
		if u.Interface == t {
			return u, true
		}
	}
	return Union{}, false
}

// KindOf is the wire kind of a union member value.
func KindOf(v any) string { return kindOf[reflect.TypeOf(v)] }

var kindOf = func() map[reflect.Type]string {
	m := map[reflect.Type]string{}
	for _, u := range Unions {
		for _, mem := range u.Members {
			if _, dup := m[mem.Type]; dup {
				panic(fmt.Sprintf("rule: %s is in two unions", mem.Type))
			}
			m[mem.Type] = mem.Kind
		}
	}
	return m
}()

// JSONName is a struct field's name on the wire.
func JSONName(f reflect.StructField) string {
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	return name
}

// Encode is a value in its wire form: structs become objects keyed by their JSON names, and a
// union member also gets its "kind". The decoder reads exactly this shape.
func Encode(v any) any { return encode(reflect.ValueOf(v)) }

func encode(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return encode(v.Elem())
	case reflect.Struct:
		out := map[string]any{}
		for i := range v.NumField() {
			if name := JSONName(v.Type().Field(i)); name != "" && name != "-" {
				out[name] = encode(v.Field(i))
			}
		}
		if kind, ok := kindOf[v.Type()]; ok {
			out["kind"] = kind
		}
		return out
	case reflect.Slice:
		if v.IsNil() {
			return nil
		}
		out := make([]any, v.Len())
		for i := range v.Len() {
			out[i] = encode(v.Index(i))
		}
		return out
	}
	return v.Interface()
}
