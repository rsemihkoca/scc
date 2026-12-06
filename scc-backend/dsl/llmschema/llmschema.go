// Package llmschema builds the JSON Schema the LLM's structured output must follow, from one
// tenant's catalog. The language has one definition: the same closed sets the validators check.
// No field is nullable: every alternative is its own object with a "kind" (a union).
// Numeric bounds are not expressible in structured outputs and are enforced by validate.Limits.
package llmschema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Defs returns the rule schema and the unions it uses, as $defs entries. The rule is "#/$defs/rule".
// Every union and its members come from the tables in rule/union.go; a member's properties come
// from its struct fields, each field's schema from its type (fieldSchema).
func Defs(c catalog.Catalog) map[string]any {
	defs := map[string]any{
		"rule": object(props{"conditions": array(ref(rule.Conditions.Def)), "channels": array(enum(rule.Channels))}),
	}
	for _, u := range rule.Unions {
		alts := make([]map[string]any, len(u.Members))
		for i, m := range u.Members {
			p := props{}
			for f := range m.Type.Fields() {
				p[rule.JSONName(f)] = fieldSchema(f.Type, c)
			}
			alts[i] = kind(m.Kind, p)
		}
		defs[u.Def] = anyOf(alts...)
	}
	return defs
}

// fieldSchema is the schema of one field type: closed sets from the language or the tenant's
// catalog, a $ref for a union.
func fieldSchema(t reflect.Type, c catalog.Catalog) any {
	if u, ok := rule.UnionOf(t); ok {
		return ref(u.Def)
	}
	switch t {
	case reflect.TypeFor[rule.Field]():
		return enum(c.FieldNames())
	case reflect.TypeFor[rule.Op]():
		return enum(rule.Ops)
	case reflect.TypeFor[rule.EventType]():
		return enum(c.Events)
	case reflect.TypeFor[rule.Category]():
		return enum(append([]rule.Category{rule.AnyCategory}, c.Categories...))
	case reflect.TypeFor[rule.Period]():
		return enum(rule.Periods)
	case reflect.TypeFor[rule.Date]():
		return date()
	case reflect.TypeFor[[]string]():
		return array(str())
	case reflect.TypeFor[int]():
		return integer()
	}
	panic(fmt.Sprintf("llmschema: no schema for field type %s", t)) // a new field type needs a line here
}

func ref(name string) map[string]any { return map[string]any{"$ref": "#/$defs/" + name} }

// For returns a standalone schema for one rule.
func For(c catalog.Catalog) map[string]any {
	return map[string]any{"$ref": "#/$defs/rule", "$defs": Defs(c)}
}

type props = map[string]any

// Object is a closed object whose properties are all required and keep the order given: the model
// writes them in this order (like an XSD sequence), so what decides the rest comes first.
func Object(fields ...Field) map[string]any {
	keys := make([]string, len(fields))
	for i, f := range fields {
		keys[i] = f.Key
	}
	return map[string]any{"type": "object", "properties": Ordered(fields), "required": keys, "additionalProperties": false}
}

// String, ArrayOf and EnumOf are the other building blocks other schemas (the planner's) use.
func String() map[string]any                  { return str() }
func ArrayOf(items any) map[string]any        { return array(items) }
func EnumOf[T any](values []T) map[string]any { return enum(values) }

func str() map[string]any     { return map[string]any{"type": "string"} }
func integer() map[string]any { return map[string]any{"type": "integer"} }
func date() map[string]any    { return map[string]any{"type": "string"} } // YYYY-MM-DD, checked by validate.WindowsAreReal (a format here grows the grammar too much)
func array(items any) map[string]any {
	return map[string]any{"type": "array", "items": items}
}
func enum[T any](values []T) map[string]any       { return map[string]any{"type": "string", "enum": values} }
func anyOf(alts ...map[string]any) map[string]any { return map[string]any{"anyOf": alts} }

// object: closed, every property required, properties in a fixed order.
func object(p props) map[string]any { return objectOrdered(sortedKeys(p), p) }

// objectOrdered keeps the property order as given. Order matters to structured outputs: the model
// writes properties in schema order, so a union's "kind" must come first or the model has to
// write other fields before it has chosen which alternative it is writing.
func objectOrdered(keys []string, p props) map[string]any {
	ordered := make(Ordered, len(keys))
	for i, k := range keys {
		ordered[i] = Field{k, p[k]}
	}
	return map[string]any{"type": "object", "properties": ordered, "required": keys, "additionalProperties": false}
}

// kind is one alternative of a union: an object whose "kind" is fixed, written first.
func kind(name string, p props) map[string]any {
	all := props{"kind": map[string]any{"type": "string", "const": name}}
	for k, v := range p {
		all[k] = v
	}
	return objectOrdered(append([]string{"kind"}, sortedKeys(p)...), all)
}

func sortedKeys(p props) []string {
	keys := make([]string, 0, len(p))
	for k := range p {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Ordered is a JSON object whose keys keep their order (Go maps marshal in sorted order).
type Ordered []Field

type Field struct {
	Key   string
	Value any
}

func (o Ordered) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := json.Marshal(f.Key)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(f.Value)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
