// Package catalog is what one tenant's data contains: which contact fields exist and which
// values they hold, which events and categories exist. Every tenant has its own catalog, so the
// rule language stays the same while the vocabulary changes per tenant. The LLM schema, the
// schema stage and the vocabulary checks all read it.
package catalog

import (
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Catalog describes one tenant.
type Catalog struct {
	Fields     map[rule.Field]FieldSpec
	Events     []rule.EventType
	Categories []rule.Category
	Currency   string
}

// FieldSpec is a contact field a rule may filter on.
type FieldSpec struct {
	// Values the field holds. Closed: only these are valid (e.g. gender). Otherwise the values
	// come from the tenant's data and a value not in the list is reported as unknown.
	Values []string
	Closed bool
}

// HasField reports whether rules may filter on f.
func (c Catalog) HasField(f rule.Field) bool {
	_, ok := c.Fields[f]
	return ok
}

// HasEvent reports whether e is one of the tenant's events.
func (c Catalog) HasEvent(e rule.EventType) bool { return slices.Contains(c.Events, e) }

// HasCategory reports whether k is one of the tenant's categories.
func (c Catalog) HasCategory(k rule.Category) bool { return slices.Contains(c.Categories, k) }

// FieldNames lists the fields in a fixed order.
func (c Catalog) FieldNames() []rule.Field {
	out := make([]rule.Field, 0, len(c.Fields))
	for f := range c.Fields {
		out = append(out, f)
	}
	slices.Sort(out)
	return out
}

// Field names of the CRM schema (scc-db/crm). compile maps each to its column.
const (
	City     rule.Field = "city"
	Country  rule.Field = "country"
	Gender   rule.Field = "gender"
	Language rule.Field = "language"
)

// Values is the tenant's actual values of the open fields (read from its CRM).
type Values struct {
	Cities, Countries, Languages []string
}

// CRM is the catalog of a tenant on our CRM schema: its fields, events and categories are fixed
// by the schema, the values of the open fields come from its data. Currency defaults to TRY; the
// service sets the tenant's own (crm.tenant.currency).
func CRM(v Values) Catalog {
	return Catalog{
		Fields: map[rule.Field]FieldSpec{
			City:     {Values: v.Cities},
			Country:  {Values: v.Countries},
			Language: {Values: v.Languages},
			Gender:   {Values: []string{"female", "male", "unspecified"}, Closed: true},
		},
		Events:     []rule.EventType{"page_view", "cart_add", rule.Purchase},
		Categories: []rule.Category{"skin_care", "makeup", "hair_care", "fragrance", "body_care"},
		Currency:   "TRY",
	}
}
