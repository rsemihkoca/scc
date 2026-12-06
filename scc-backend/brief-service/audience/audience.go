// Package audience evaluates a rule against the tenant's CRM: validate (DSL pipeline), count, and
// break the audience down stage by stage for the sankey.
package audience

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
	"github.com/rsemihkoca/scc/scc-backend/dsl/pipeline"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Query is a compiled SELECT (jet statements implement it).
type Query interface{ Sql() (string, []any) }

// Group is one value of a field and how many contacts hold it.
type Group struct {
	Value string
	Count int64
}

// Counter runs compiled queries read-only (port; the crm package implements it).
type Counter interface {
	Count(ctx context.Context, q Query) (compile.Counts, error)
	Breakdown(ctx context.Context, q Query) ([]Group, error)
}

// Audience is a rule's evaluation.
type Audience struct {
	Rule       json.RawMessage `json:"rule" doc:"the canonical rule (DSL wire form)"`
	Hash       string          `json:"hash"`
	Conditions []string        `json:"conditions"` // each condition in plain words, in stage order
	Channels   []rule.Channel  `json:"channels" enum:"sms,email" doc:"empty means both"`
	Counts     compile.Counts  `json:"counts"`
	Stages     []Stage         `json:"stages"`
	Warnings   []string        `json:"warnings"`
	Minors     int64           `json:"minors" doc:"people in the audience under 18: shown as a warning, never blocked (D16)"`
}

// Stage is the population entering one filter, split into segments; Kept segments go on.
type Stage struct {
	Label    string    `json:"label"`
	Segments []Segment `json:"segments"`
}

type Segment struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
	Kept  bool   `json:"kept"`
}

// Detail says how much to compute.
type Detail int

const (
	CountsOnly Detail = iota // clarification options: the counts are enough
	WithStages               // the chosen audience: counts and the sankey stages
)

// Service evaluates rules for one tenant.
type Service struct {
	Counter Counter
}

// Evaluate checks rawRule through the DSL pipeline and counts it. An invalid rule returns
// *issue.InvalidError.
func (s Service) Evaluate(ctx context.Context, rawRule []byte, cat catalog.Catalog, now time.Time, loc *time.Location, detail Detail) (Audience, error) {
	env := pipeline.Env{Now: now, Location: loc, Catalog: cat}
	res, err := pipeline.Run(rawRule, env)
	if err != nil {
		return Audience{}, err
	}
	counts, err := s.Counter.Count(ctx, res.Statement)
	if err != nil {
		return Audience{}, err
	}

	conds := inStageOrder(res.Rule.Conditions)
	d := describer{now: now, loc: loc, currency: cat.Currency}
	a := Audience{Hash: res.Hash, Counts: counts, Channels: res.Rule.Channels, Warnings: res.Warnings,
		Conditions: make([]string, len(conds)), Stages: []Stage{}}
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
	}
	if counts.Total > 0 {
		minors := res.Rule
		minors.Conditions = append(slices.Clone(minors.Conditions), rule.Age{Range: rule.AgeAtMost{Years: 17}})
		m, err := s.Counter.Count(ctx, compile.Audience(minors, now, loc))
		if err != nil {
			return Audience{}, err
		}
		a.Minors = m.Total
	}
	if detail == WithStages {
		if a.Stages, err = s.stages(ctx, conds, counts, a.Channels, now, loc); err != nil {
			return Audience{}, err
		}
	}
	return a, nil
}

// stages: for each condition, the population that reached it (the conditions before it), split
// into what it keeps and what it drops; then the audience split by consent.
func (s Service) stages(ctx context.Context, conds []rule.Condition, final compile.Counts, channels []rule.Channel, now time.Time, loc *time.Location) ([]Stage, error) {
	var out []Stage
	entering := int64(-1) // what reached the next stage; computed by the first behaviour stage
	for i, c := range conds {
		before := rule.Rule{Conditions: conds[:i]}
		after := rule.Rule{Conditions: conds[:i+1]}
		var st Stage
		var err error
		if a, ok := c.(rule.Attribute); ok {
			st, err = s.attributeStage(ctx, a, before, now, loc)
			entering = -1
		} else {
			st, entering, err = s.keptStage(ctx, c, before, after, entering, now, loc)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	// Consent: kept only on the channels the rule targets (none named = both).
	targets := func(ch rule.Channel) bool { return len(channels) == 0 || slices.Contains(channels, ch) }
	sms := final.SMS - final.Both
	email := final.Email - final.Both
	none := final.Total - final.SMS - final.Email + final.Both
	both := Segment{"SMS and email", final.Both, true}
	if !targets(rule.SMS) || !targets(rule.Email) {
		both.Label = map[bool]string{true: "SMS (and email)", false: "Email (and SMS)"}[targets(rule.SMS)]
	}
	out = append(out, Stage{Label: "Consent", Segments: []Segment{
		both,
		{"SMS only", sms, targets(rule.SMS)},
		{"Email only", email, targets(rule.Email)},
		{"No consent", none, false},
	}})
	return out, nil
}

// attributeStage splits the population by the field's values: the values the condition keeps (or,
// for not_in, drops) each on their own, the two largest others, then everything else.
func (s Service) attributeStage(ctx context.Context, a rule.Attribute, before rule.Rule, now time.Time, loc *time.Location) (Stage, error) {
	groups, err := s.Counter.Breakdown(ctx, compile.Breakdown(before, a.Field, now, loc))
	if err != nil {
		return Stage{}, err
	}
	named := func(v string) bool { return slices.Contains(a.Values, v) }
	kept := func(v string) bool { return named(v) == (a.Op == rule.OpIn) }

	st := Stage{Label: titleCase(string(a.Field))}
	var rest int64
	others := 0
	for _, g := range groups {
		switch {
		case named(g.Value):
			st.Segments = append(st.Segments, Segment{g.Value, g.Count, kept(g.Value)})
		case others < 2:
			st.Segments = append(st.Segments, Segment{g.Value, g.Count, kept(g.Value)})
			others++
		default:
			rest += g.Count
		}
	}
	slices.SortStableFunc(st.Segments, func(x, y Segment) int { // kept first, then larger first
		if x.Kept != y.Kept {
			if x.Kept {
				return -1
			}
			return 1
		}
		return cmp.Compare(y.Count, x.Count)
	})
	if rest > 0 { // always last: kept with not_in, dropped with in
		other := Segment{"other " + plural(string(a.Field)), rest, a.Op == rule.OpNotIn}
		if other.Kept {
			i := slices.IndexFunc(st.Segments, func(s Segment) bool { return !s.Kept })
			if i == -1 {
				i = len(st.Segments)
			}
			st.Segments = slices.Insert(st.Segments, i, other)
		} else {
			st.Segments = append(st.Segments, other)
		}
	}
	return st, nil
}

// keptStage: what the condition keeps and drops. entering is the count that reached it when the
// previous stage already knows it (-1: count it).
func (s Service) keptStage(ctx context.Context, c rule.Condition, before, after rule.Rule, entering int64, now time.Time, loc *time.Location) (Stage, int64, error) {
	if entering < 0 {
		in, err := s.Counter.Count(ctx, compile.Audience(before, now, loc))
		if err != nil {
			return Stage{}, 0, err
		}
		entering = in.Total
	}
	out, err := s.Counter.Count(ctx, compile.Audience(after, now, loc))
	if err != nil {
		return Stage{}, 0, err
	}
	return Stage{Label: stageLabel(c), Segments: []Segment{
		{short(c), out.Total, true},
		{"others", entering - out.Total, false},
	}}, out.Total, nil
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

func stageLabel(c rule.Condition) string {
	switch c := c.(type) {
	case rule.Age:
		return "Age"
	case rule.SignedUp:
		return "Signed up"
	case rule.Event:
		return titleCase(strings.ReplaceAll(string(c.Event), "_", " "))
	case rule.Spend:
		return "Spend"
	}
	return fmt.Sprintf("%v", c.Kind())
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func plural(field string) string {
	return map[string]string{"city": "cities", "country": "countries", "gender": "genders", "language": "languages"}[field]
}
