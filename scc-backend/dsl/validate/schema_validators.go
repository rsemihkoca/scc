package validate

import (
	"fmt"
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Schema-stage validators: every value that must come from a closed set does.

func badEnum(path string, got, allowed any) issue.Issue {
	return issue.New(issue.StageSchema, issue.BadEnum, path, "%q is not one of %v", got, allowed)
}

// KnownChannels: channels are sms or email.
type KnownChannels struct{}

func (KnownChannels) Name() string       { return "channels are sms or email" }
func (KnownChannels) Stage() issue.Stage { return issue.StageSchema }
func (KnownChannels) Validate(r rule.Rule, _ Context) []issue.Issue {
	var out []issue.Issue
	for i, ch := range r.Channels {
		if !slices.Contains(rule.Channels, ch) {
			out = append(out, badEnum(fmt.Sprintf("channels[%d]", i), ch, rule.Channels))
		}
	}
	return out
}

// KnownFields: attributes only filter on the tenant's fields (never on email, phone, ...).
type KnownFields struct{}

func (KnownFields) Name() string       { return "attribute fields exist in the tenant's catalog" }
func (KnownFields) Stage() issue.Stage { return issue.StageSchema }
func (KnownFields) Validate(r rule.Rule, ctx Context) []issue.Issue {
	var out []issue.Issue
	each(r, func(i int, a rule.Attribute) {
		if !ctx.Catalog.HasField(a.Field) {
			out = append(out, badEnum(issue.At(i, "field"), a.Field, ctx.Catalog.FieldNames()))
		}
	})
	return out
}

// KnownOperators: in or not_in.
type KnownOperators struct{}

func (KnownOperators) Name() string       { return "attribute operators are in or not_in" }
func (KnownOperators) Stage() issue.Stage { return issue.StageSchema }
func (KnownOperators) Validate(r rule.Rule, _ Context) []issue.Issue {
	var out []issue.Issue
	each(r, func(i int, a rule.Attribute) {
		if !slices.Contains(rule.Ops, a.Op) {
			out = append(out, badEnum(issue.At(i, "op"), a.Op, rule.Ops))
		}
	})
	return out
}

// KnownEvents: events are the tenant's event types.
type KnownEvents struct{}

func (KnownEvents) Name() string       { return "events exist in the tenant's catalog" }
func (KnownEvents) Stage() issue.Stage { return issue.StageSchema }
func (KnownEvents) Validate(r rule.Rule, ctx Context) []issue.Issue {
	var out []issue.Issue
	each(r, func(i int, e rule.Event) {
		if !ctx.Catalog.HasEvent(e.Event) {
			out = append(out, badEnum(issue.At(i, "event"), e.Event, ctx.Catalog.Events))
		}
	})
	return out
}

// KnownCategories: categories (on events and spend) are the tenant's categories.
type KnownCategories struct{}

func (KnownCategories) Name() string       { return "categories exist in the tenant's catalog" }
func (KnownCategories) Stage() issue.Stage { return issue.StageSchema }
func (KnownCategories) Validate(r rule.Rule, ctx Context) []issue.Issue {
	var out []issue.Issue
	check := func(i int, k rule.Category) {
		if k != rule.AnyCategory && !ctx.Catalog.HasCategory(k) {
			out = append(out, badEnum(issue.At(i, "category"), k, append([]rule.Category{rule.AnyCategory}, ctx.Catalog.Categories...)))
		}
	}
	each(r, func(i int, e rule.Event) { check(i, e.Category) })
	each(r, func(i int, s rule.Spend) { check(i, s.Category) })
	return out
}

// ClosedFieldValues: a closed field (gender) only takes its listed values.
type ClosedFieldValues struct{}

func (ClosedFieldValues) Name() string       { return "closed fields only take their listed values" }
func (ClosedFieldValues) Stage() issue.Stage { return issue.StageSchema }
func (ClosedFieldValues) Validate(r rule.Rule, ctx Context) []issue.Issue {
	var out []issue.Issue
	each(r, func(i int, a rule.Attribute) {
		spec, ok := ctx.Catalog.Fields[a.Field]
		if !ok || !spec.Closed {
			return
		}
		for _, v := range a.Values {
			if !slices.Contains(spec.Values, v) {
				out = append(out, badEnum(issue.At(i, "values"), v, spec.Values))
			}
		}
	})
	return out
}

// KnownPeriods: calendar windows name a known period.
type KnownPeriods struct{}

func (KnownPeriods) Name() string       { return "calendar periods are known" }
func (KnownPeriods) Stage() issue.Stage { return issue.StageSchema }
func (KnownPeriods) Validate(r rule.Rule, _ Context) []issue.Issue {
	var out []issue.Issue
	windows(r, func(i int, w rule.Window) {
		if c, ok := w.(rule.Calendar); ok && !slices.Contains(rule.Periods, c.Period) {
			out = append(out, badEnum(issue.At(i, "window.period"), c.Period, rule.Periods))
		}
	})
	return out
}
