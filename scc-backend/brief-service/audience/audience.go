// Package audience evaluates a rule against the tenant's CRM: validate (DSL pipeline), count,
// and the funnel of how each condition narrows the audience (shown as a sankey).
package audience

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
	"github.com/rsemihkoca/scc/scc-backend/dsl/pipeline"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Counter runs a compiled query (port; the crm package implements it).
type Counter interface {
	Count(ctx context.Context, q pipeline.Result) (compile.Counts, error)
}

// Audience is a rule's evaluation.
type Audience struct {
	Rule       json.RawMessage `json:"rule"` // canonical wire form
	Hash       string          `json:"hash"`
	Conditions []string        `json:"conditions"` // each condition in plain words
	Channels   []rule.Channel  `json:"channels"`   // empty = both
	Counts     compile.Counts  `json:"counts"`
	Funnel     []Step          `json:"funnel"`
	Warnings   []string        `json:"warnings"`
}

// Step is the audience after applying the first N conditions.
type Step struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// Service evaluates rules for one tenant.
type Service struct {
	Counter Counter
}

// Evaluate checks rawRule through the DSL pipeline and counts it. An invalid rule returns
// *issue.InvalidError.
func (s Service) Evaluate(ctx context.Context, rawRule []byte, cat catalog.Catalog, now time.Time, loc *time.Location) (Audience, error) {
	env := pipeline.Env{Now: now, Location: loc, Catalog: cat}
	res, err := pipeline.Run(rawRule, env)
	if err != nil {
		return Audience{}, err
	}
	counts, err := s.Counter.Count(ctx, res)
	if err != nil {
		return Audience{}, err
	}

	d := describer{now: now, loc: loc, currency: cat.Currency}
	a := Audience{Hash: res.Hash, Counts: counts, Channels: res.Rule.Channels, Warnings: res.Warnings}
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
	a.Conditions = make([]string, len(res.Rule.Conditions))
	for i, c := range res.Rule.Conditions {
		a.Conditions[i] = rule.Visit[string](c, d)
	}

	// Funnel: all contacts, then each condition added in turn (the last step is the audience).
	for i := 0; i <= len(res.Rule.Conditions); i++ {
		if i == len(res.Rule.Conditions) {
			a.Funnel = append(a.Funnel, Step{stepLabel(a.Conditions, i), counts.Total})
			break
		}
		prefix, err := pipeline.RunRule(rule.Rule{Conditions: res.Rule.Conditions[:i]}, env)
		if err != nil {
			return Audience{}, err
		}
		c, err := s.Counter.Count(ctx, prefix)
		if err != nil {
			return Audience{}, err
		}
		a.Funnel = append(a.Funnel, Step{stepLabel(a.Conditions, i), c.Total})
	}
	return a, nil
}

func stepLabel(conditions []string, i int) string {
	if i == 0 {
		return "All contacts"
	}
	return conditions[i-1]
}
