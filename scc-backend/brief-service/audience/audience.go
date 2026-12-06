// Package audience evaluates a rule against the tenant's CRM: validate (DSL pipeline), count, and
// show how it narrows on each channel (funnels).
package audience

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"go.opentelemetry.io/otel/attribute"
	"scc/brief-service/observe"
	"slices"
	"time"

	"scc/dsl/catalog"
	"scc/dsl/compile"
	"scc/dsl/pipeline"
	"scc/dsl/rule"
)

// Query is a compiled SELECT (jet statements implement it).
type Query interface{ Sql() (string, []any) }

// CountFunc runs one compiled audience query.
type CountFunc func(ctx context.Context, q Query) (compile.Counts, error)

// Counter runs compiled queries read-only (port; the crm package implements it). Every count of one
// evaluation runs in one Snapshot: the headline, the minors and every funnel step see the CRM at the
// same moment, so they always add up even while the CRM is being written.
type Counter interface {
	Snapshot(ctx context.Context, f func(count CountFunc) error) error
}

// Audience is a rule's evaluation.
type Audience struct {
	Rule       json.RawMessage `json:"rule" doc:"the canonical rule (DSL wire form)"`
	Hash       string          `json:"hash"`
	Conditions []string        `json:"conditions"` // each condition in plain words, in stage order
	Kinds      []string        `json:"kinds" doc:"what each condition filters on, same order: City, Gender, Age, Event, Sign-up, Spend…"`
	Channels   []rule.Channel  `json:"channels" enum:"sms,email" doc:"empty means both"`
	Counts     compile.Counts  `json:"counts"`
	Funnels    []Funnel        `json:"funnels" doc:"one per targeted channel; empty when only counts were asked for"`
	Warnings   []string        `json:"warnings"`
	Minors     int64           `json:"minors" doc:"people in the audience under 18: shown as a warning, never blocked (D16)"`
}

// Funnel is how the audience narrows on one channel: from everyone, step by step. Each step's count
// is who is still in after it; what a step removed is the previous count minus its own.
type Funnel struct {
	Channel  rule.Channel `json:"channel" enum:"sms,email"`
	Everyone int64        `json:"everyone"`
	Steps    []Step       `json:"steps"`
}

type Step struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// Detail says how much to compute.
type Detail int

const (
	CountsOnly  Detail = iota // clarification options: the counts are enough
	WithFunnels               // the chosen audience: counts and its funnels
)

// Service evaluates rules for one tenant.
type Service struct {
	Counter Counter
}

// Evaluate checks rawRule through the DSL pipeline and counts it. An invalid rule returns
// *issue.InvalidError.
func (s Service) Evaluate(ctx context.Context, rawRule []byte, env pipeline.Env, detail Detail) (a Audience, err error) {
	ctx, span := observe.Start(ctx, observe.OpEvaluate, attribute.Bool("detail", detail == WithFunnels))
	defer func() { span.SetAttributes(a.traced()...); observe.End(span, err) }()
	cat, now, loc := env.Catalog, env.Now, env.Location
	res, err := pipeline.Run(rawRule, env)
	if err != nil {
		return Audience{}, err
	}
	err = s.Counter.Snapshot(ctx, func(count CountFunc) error {
		var err error
		a, err = s.evaluate(ctx, count, res, cat, now, loc, detail)
		return err
	})
	return a, err
}

func (s Service) evaluate(ctx context.Context, count CountFunc, res pipeline.Result, cat catalog.Catalog, now time.Time, loc *time.Location, detail Detail) (Audience, error) {
	counts, err := count(ctx, res.Statement)
	if err != nil {
		return Audience{}, err
	}

	conds := inStageOrder(res.Rule.Conditions)
	d := describer{now: now, loc: loc, currency: cat.Currency}
	a := Audience{Hash: res.Hash, Counts: counts, Channels: res.Rule.Channels, Warnings: res.Warnings,
		Conditions: make([]string, len(conds)), Kinds: make([]string, len(conds)), Funnels: []Funnel{}}
	a.Rule, _ = json.Marshal(rule.Wire(res.Rule))
	if a.Channels == nil {
		a.Channels = []rule.Channel{}
	}
	if a.Warnings == nil {
		a.Warnings = []string{}
	}
	if counts.Total == 0 {
		a.Warnings = append(a.Warnings, "No one matches this rule. Check the conditions, or this audience is simply empty today.")
	}
	for i, c := range conds {
		a.Conditions[i] = rule.Visit[string](c, d)
		a.Kinds[i] = kindOf(c)
	}
	if counts.Total > 0 {
		minors := res.Rule
		minors.Conditions = append(slices.Clone(minors.Conditions), rule.Age{Range: rule.AgeAtMost{Years: 17}})
		m, err := count(ctx, compile.Audience(minors, now, loc))
		if err != nil {
			return Audience{}, err
		}
		a.Minors = m.Total
	}
	if detail == WithFunnels {
		if a.Funnels, err = s.funnels(ctx, count, conds, a.Conditions, counts, a.Channels, now, loc); err != nil {
			return Audience{}, err
		}
	}
	return a, nil
}

// traced is the evaluation as a trace shows it: the counts, each condition, and every funnel step
// with how many are still in ("everyone: 10000", "gave email consent: 7972", "city is Ankara: 1511").
func (a Audience) traced() []attribute.KeyValue {
	out := []attribute.KeyValue{
		attribute.Int64("total", a.Counts.Total), attribute.Int64("sms", a.Counts.SMS), attribute.Int64("email", a.Counts.Email),
		attribute.Int64("minors", a.Minors), attribute.StringSlice("conditions", a.Conditions), attribute.String("rule_hash", a.Hash),
	}
	for _, f := range a.Funnels {
		steps := []string{fmt.Sprintf("everyone: %d", f.Everyone)}
		for _, st := range f.Steps {
			steps = append(steps, fmt.Sprintf("%s: %d", st.Label, st.Count))
		}
		out = append(out, attribute.StringSlice("funnel."+string(f.Channel), steps))
	}
	return out
}

// funnels: one per channel the rule targets. Everyone, then who gave consent on that channel, then
// each condition in turn; every step counts who is still in on that channel. One count query per
// step (each returns both channels), the last one is the audience itself.
func (s Service) funnels(ctx context.Context, count CountFunc, conds []rule.Condition, describe []string, final compile.Counts, channels []rule.Channel, now time.Time, loc *time.Location) ([]Funnel, error) {
	prefix := make([]compile.Counts, len(conds)+1) // prefix[i]: the first i conditions
	for i := range conds {
		c, err := count(ctx, compile.Audience(rule.Rule{Conditions: conds[:i]}, now, loc))
		if err != nil {
			return nil, err
		}
		prefix[i] = c
	}
	prefix[len(conds)] = final
	targets := channels
	if len(targets) == 0 {
		targets = []rule.Channel{rule.SMS, rule.Email}
	}
	out := make([]Funnel, 0, len(targets))
	for _, ch := range targets {
		on := func(c compile.Counts) int64 {
			if ch == rule.SMS {
				return c.SMS
			}
			return c.Email
		}
		f := Funnel{Channel: ch, Everyone: prefix[0].Total,
			Steps: []Step{{Label: map[rule.Channel]string{rule.SMS: "gave SMS consent (with a usable phone)", rule.Email: "gave email consent (with a usable address)"}[ch], Count: on(prefix[0])}}}
		for i := range conds {
			f.Steps = append(f.Steps, Step{Label: describe[i], Count: on(prefix[i+1])})
		}
		out = append(out, f)
	}
	return out, nil
}

// KindsOf is the kind of each of a rule's conditions, in the order the audience lists them.
func KindsOf(r rule.Rule) []string {
	conds := inStageOrder(r.Conditions)
	out := make([]string, len(conds))
	for i, c := range conds {
		out[i] = kindOf(c)
	}
	return out
}

// kindOf names what a condition filters on, as a badge shows it.
func kindOf(c rule.Condition) string {
	switch c := c.(type) {
	case rule.Attribute:
		return map[rule.Field]string{catalog.Country: "Country", catalog.City: "City", catalog.Gender: "Gender", catalog.Language: "Language"}[c.Field]
	case rule.Age:
		return "Age"
	case rule.SignedUp:
		return "Sign-up"
	case rule.Event:
		return "Event"
	case rule.Spend:
		return "Spend"
	}
	return "Filter"
}

// inStageOrder puts conditions in the order a marketer reads a funnel: who they are (country,
// city, gender, language, age), then when they joined, then what they did, then what they spent.
func inStageOrder(conds []rule.Condition) []rule.Condition {
	rank := func(c rule.Condition) int {
		switch c := c.(type) {
		case rule.Attribute:
			return map[rule.Field]int{catalog.Country: 0, catalog.City: 1, catalog.Gender: 2, catalog.Language: 3}[c.Field]
		case rule.Age:
			return 4
		case rule.SignedUp:
			return 5
		case rule.Event:
			return 6
		case rule.Spend:
			return 7
		}
		return 8
	}
	out := slices.Clone(conds)
	slices.SortStableFunc(out, func(a, b rule.Condition) int { return cmp.Compare(rank(a), rank(b)) })
	return out
}
