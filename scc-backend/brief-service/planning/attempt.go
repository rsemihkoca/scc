package planning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go.opentelemetry.io/otel/attribute"
	"runtime/debug"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"scc/brief-service/audience"
	"scc/brief-service/brief"
	"scc/brief-service/budget"
	"scc/brief-service/guard"
	"scc/brief-service/observe"
	"scc/brief-service/planner"
	"scc/dsl/issue"
	"scc/dsl/pipeline"
)

// One planning attempt: read the brief, write and check the rule(s), count, record. Every way it
// can fail is a cause below, with the one sentence the marketer sees for it.

// cause is why an attempt failed. Not the brief's fault: the attempt can be retried.
type cause int

const (
	crmDown cause = iota
	unreadable
	noValidRule
	noValidOptions
	countFailed
	aiDown
	aiFailed
	notRecorded
)

var causeText = map[cause]string{
	crmDown:        "The customer data is not reachable right now. Try again.",
	unreadable:     "The AI could not read this brief. Try again or rephrase it.",
	noValidRule:    "The AI could not write a valid audience rule for this brief. Try again or rephrase it.",
	noValidOptions: "The AI could not write valid audiences for the options of a question. Try again or rephrase the brief.",
	countFailed:    "The audience could not be counted right now. Try again.",
	aiDown:         "The AI service is not available right now. Try again.",
	aiFailed:       "The AI service failed. Try again.",
	notRecorded:    "Demo mode (no ANTHROPIC_API_KEY): only recorded briefs, such as the examples on the start screen, can be planned. Add a key to .env to plan any brief.",
}

// failure is an attempt's error: its cause, and the error behind it (logged, never shown).
type failure struct {
	cause cause
	err   error
}

func (f failure) Error() string { return fmt.Sprintf("%s: %v", causeText[f.cause], f.err) }

// aiFailure classifies an error from the model.
func aiFailure(err error) failure {
	switch {
	case errors.Is(err, planner.ErrNotRecorded):
		return failure{notRecorded, err}
	case errors.Is(err, planner.ErrUnavailable):
		return failure{aiDown, err}
	}
	return failure{aiFailed, err}
}

// knownRule is a rule already written and counted for an exact brief text (see knownRules).
type knownRule struct {
	text string
	rule json.RawMessage
}

// plan runs one planning attempt on the brief's latest version and records it. With Background
// set, it returns at once with the brief as it is ("planning", with its progress) and the attempt
// runs on; readers follow it by reading the brief.
func (s *Service) plan(ctx context.Context, b brief.Brief, known []knownRule) (View, error) {
	audit := &auditLog{progress: AttemptProgress{Step: "reading"}}
	s.running.Store(b.ID, audit) // this attempt holds the brief now; readers see its progress
	if !s.Background {
		defer s.running.CompareAndDelete(b.ID, audit)
		return s.attempt(ctx, b, known, audit)
	}
	go func() {
		defer s.running.CompareAndDelete(b.ID, audit)
		defer func() { // a bug in one attempt fails that attempt, not the service
			if p := recover(); p != nil {
				s.Log.Error("attempt panicked", "brief", b.ID, "panic", p, "stack", string(debug.Stack()))
			}
		}()
		if _, err := s.attempt(ctx, b, known, audit); err != nil {
			s.Log.Error("attempt", "brief", b.ID, "err", err)
		}
	}()
	return s.view(ctx, b)
}

func (s *Service) attempt(ctx context.Context, b brief.Brief, known []knownRule, audit *auditLog) (view View, err error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), planTimeout)
	defer cancel()
	ctx = observe.WithBrief(ctx, b.UID) // the request's log line and every line of the attempt carry it
	ctx, span := observe.Start(ctx, observe.OpPlanAttempt, observe.BriefAttr(b.UID), attribute.Int("version", b.Version))
	defer func() { observe.End(span, err) }()
	start, now := time.Now(), s.Clock() // now: the one reference moment of this attempt
	if s.Budget != nil {
		if err := s.Budget(ctx); err != nil {
			var over *budget.ExceededError
			if !errors.As(err, &over) {
				return View{}, err
			}
			return s.record(ctx, b, Failed{Error: over.Msg}, planner.Answer[string]{}, now, start)
		}
	}
	restated := s.restate(ctx, b, now) // alongside the planning: no extra wait
	o, err := s.decide(ctx, b, now, known, audit)
	<-restated
	var f failure
	if errors.As(err, &f) {
		s.Log.Error("attempt failed", "brief", b.ID, "cause", causeText[f.cause], "err", f.err)
		o = Failed{Error: causeText[f.cause]}
	} else if err != nil {
		return View{}, err
	}
	observe.PlanAttempts.WithLabelValues(o.Status()).Inc()
	observe.PlanSeconds.Observe(time.Since(start).Seconds())
	return s.record(ctx, b, o, audit.answer(), now, start)
}

// restate writes a clarified version as one brief for the marketer to read (the wrong part replaced
// by what the answer settled), in the background; the channel closes when it is stored or given up.
// Planning does not use it: it plans the version's own text, with its "(Clarified: …)" lines.
func (s *Service) restate(ctx context.Context, b brief.Brief, now time.Time) <-chan struct{} {
	done := make(chan struct{})
	if !strings.Contains(b.Text, "\n(Clarified: ") {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		defer func() { // a bug here loses only the restated text, never the service
			if p := recover(); p != nil {
				s.Log.Error("restate panicked", "brief", b.ID, "panic", p)
			}
		}()
		a, err := s.Planner.Restate(ctx, planner.Input{Brief: b.Text, TenantName: s.TenantName, Now: now, Location: s.Location, Problems: []string{}})
		if err == nil {
			err = s.Briefs.SetRestated(ctx, b.ID, b.Version, a.Value)
		}
		if err != nil {
			s.Log.WarnContext(ctx, "brief not restated: shown with its answers instead", "brief", b.ID, "err", err)
		}
	}()
	return done
}

// record stores the attempt and moves the brief, together. It runs even if the client has gone away.
func (s *Service) record(ctx context.Context, b brief.Brief, o Outcome, ans planner.Answer[string], now, start time.Time) (View, error) {
	ctx = context.WithoutCancel(ctx)
	raw, err := MarshalOutcome(o)
	if err != nil {
		return View{}, err
	}
	model := ans.Model
	if model == "" {
		model = "none"
	}
	rec := brief.PlanRecord{BriefVersion: b.Version, ReferenceAt: now, Status: o.Status(), Model: model,
		PromptVersion: planner.PromptVersion, RawOutput: ans.Raw, Result: raw,
		DurationMS: int(time.Since(start).Milliseconds()), CreatedAt: s.Clock().UTC(), TraceID: observe.TraceID(ctx)}
	b, err = s.Briefs.Record(ctx, b.ID, rec, events(o, b.Version)...)
	if err != nil {
		return View{}, err
	}
	s.Log.Info("planned", "brief", b.ID, "version", b.Version, "status", o.Status(), "model", model, "ms", rec.DurationMS)
	return s.view(ctx, b)
}

// events: what an outcome means for the brief's lifecycle. A rejection of a later version is a
// rejected answer, not a rejected brief. A failed attempt is no event.
func events(o Outcome, version int) []brief.Event {
	switch o.(type) {
	case Ready:
		return []brief.Event{brief.AudienceFound}
	case Clarify:
		return []brief.Event{brief.QuestionsAsked}
	case Rejected:
		if version > 1 {
			return []brief.Event{brief.AnswerRejected}
		}
		return []brief.Event{brief.BriefRejected}
	}
	return []brief.Event{}
}

// decide: read the brief, then write and check the rule(s). The AI's mistakes are sent back to it
// once; our own failures (database, AI unreachable) are a failure at once.
func (s *Service) decide(ctx context.Context, b brief.Brief, now time.Time, known []knownRule, audit *auditLog) (Outcome, error) {
	cat, err := s.Catalog.Catalog(ctx)
	if err != nil {
		return nil, failure{crmDown, err}
	}
	env := pipeline.Env{Now: now, Location: s.Location, Catalog: cat}
	in := planner.Input{Brief: b.Text, Catalog: cat, TenantName: s.TenantName, Now: now, Location: s.Location,
		FinalRound: b.Version > planner.MaxRounds}

	reading, err := s.read(ctx, in, audit)
	if err != nil {
		return nil, err
	}
	feedback := reading.GetFeedback().OrEmpty()
	switch r := reading.(type) {
	case planner.RejectReading:
		return Rejected{Reason: r.Reason, Findings: []guard.Finding{}, Feedback: feedback}, nil
	case planner.ReadyReading:
		audit.at("writing_rule", 0)
		a, err := s.audienceFor(ctx, in, env, known, audit)
		if err != nil {
			return nil, err
		}
		return Ready{Audience: a, Feedback: feedback}, nil
	case planner.ClarifyReading:
		n := 0
		for _, q := range r.Questions {
			n += len(q.Options)
		}
		audit.at("counting_options", n)
		qs, err := s.countOptions(ctx, in, env, r.Questions, audit)
		if err != nil {
			return nil, err
		}
		return Clarify{Questions: qs, Feedback: feedback}, nil
	}
	return nil, failure{unreadable, fmt.Errorf("unknown reading %T", reading)}
}

// read asks for the reading, once more if it is unusable (or asks questions in the final round).
func (s *Service) read(ctx context.Context, in planner.Input, audit *auditLog) (planner.Reading, error) {
	for attempt := 1; attempt <= 2; attempt++ {
		a, err := s.Planner.Read(ctx, in)
		audit.add(a.Model, a.Raw)
		var unusable *planner.UnusableError
		switch {
		case errors.As(err, &unusable):
			in.Problems = []string{unusable.Reason}
		case err != nil:
			return nil, aiFailure(err)
		case in.FinalRound && a.Value.Status() == planner.Clarify:
			in.Problems = []string{"this is the final round: do not ask questions"}
		default:
			return a.Value, nil
		}
		s.Log.Warn("reading rejected", "attempt", attempt, "problems", in.Problems)
	}
	return nil, failure{unreadable, errors.New("unusable twice")}
}

// audienceFor is the audience of the brief's exact text: the known rule if there is one that still
// holds, otherwise a rule written by the AI.
func (s *Service) audienceFor(ctx context.Context, in planner.Input, env pipeline.Env, known []knownRule, audit *auditLog) (audience.Audience, error) {
	for _, k := range known {
		if k.text != in.Brief {
			continue
		}
		if a, err := s.Audience.Evaluate(ctx, k.rule, env, audience.WithFunnels); err == nil {
			return a, nil
		}
		// the known rule no longer holds (e.g. the vocabulary changed): write a new one
	}
	a, err := s.writeRule(ctx, in, env, audience.WithFunnels, audit)
	if errors.Is(err, errInvalidRule) {
		return a, failure{noValidRule, err}
	}
	return a, err
}

// errInvalidRule: the AI could not write a valid rule for a text, even after a retry.
var errInvalidRule = errors.New("no valid rule")

// writeRule asks the AI for the rule of in.Brief and evaluates it, once more with the DSL's problems.
func (s *Service) writeRule(ctx context.Context, in planner.Input, env pipeline.Env, detail audience.Detail, audit *auditLog) (audience.Audience, error) {
	in.Problems = []string{}
	for attempt := 1; attempt <= 2; attempt++ {
		a, err := s.Planner.Rule(ctx, in)
		audit.add(a.Model, a.Raw)
		var unusable *planner.UnusableError
		switch {
		case errors.As(err, &unusable):
			in.Problems = []string{unusable.Reason}
		case err != nil:
			return audience.Audience{}, aiFailure(err)
		default:
			if detail == audience.WithFunnels {
				audit.at("counting", 0)
			}
			aud, err := s.Audience.Evaluate(ctx, a.Value, env, detail)
			var invalid *issue.InvalidError
			if errors.As(err, &invalid) {
				in.Problems = problems(invalid)
				break
			}
			if err != nil { // a database error is ours, not the AI's: no retry
				return aud, failure{countFailed, err}
			}
			return aud, nil
		}
		s.Log.Warn("rule rejected", "attempt", attempt, "problems", in.Problems)
	}
	return audience.Audience{}, errInvalidRule
}

// maxParallelRules bounds the AI calls made at once for clarification options.
const maxParallelRules = 3

// option is one option's result: its view, or dropped (the AI wrote no valid rule for it).
type option struct {
	view    OptionView
	dropped bool
}

// countOptions writes each option's rule from the brief as it would read with that option chosen,
// a few at a time, and counts it. An option without a valid rule is dropped; a question left with
// no options, or an unreachable AI, fails the attempt.
func (s *Service) countOptions(ctx context.Context, in planner.Input, env pipeline.Env, qs []planner.Question, audit *auditLog) ([]QuestionView, error) {
	results := make([][]option, len(qs))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(maxParallelRules)
	for qi, q := range qs {
		results[qi] = make([]option, len(q.Options))
		for oi, o := range q.Options {
			g.Go(func() (err error) {
				defer func() { // a bug in one option fails the attempt (shown, retryable), not the service
					if p := recover(); p != nil {
						err = fmt.Errorf("option %d of question %d panicked: %v", oi, qi, p)
					}
				}()
				chosen := in
				chosen.Brief = brief.WithAnswers(in.Brief, []brief.Answer{{Question: q.Question, Choice: o.BriefAddition}})
				a, err := s.writeRule(gctx, chosen, env, audience.CountsOnly, audit)
				audit.optionDone()
				if errors.Is(err, errInvalidRule) {
					s.Log.Warn("option dropped", "question", qi, "option", oi)
					results[qi][oi] = option{dropped: true}
					return nil
				}
				results[qi][oi] = option{view: OptionView{Label: o.Label, BriefAddition: o.BriefAddition, Counts: a.Counts,
					Conditions: a.Conditions, Kinds: a.Kinds, Channels: a.Channels, Rule: a.Rule}}
				return err
			})
		}
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	views := make([]QuestionView, len(qs))
	for qi, q := range qs {
		views[qi] = QuestionView{Topic: q.Topic, Question: q.Question, Options: []OptionView{}}
		for _, r := range results[qi] {
			if !r.dropped {
				views[qi].Options = append(views[qi].Options, r.view)
			}
		}
		if len(views[qi].Options) == 0 {
			return nil, failure{noValidOptions, fmt.Errorf("question %d", qi)}
		}
	}
	return views, nil
}

func problems(invalid *issue.InvalidError) []string {
	out := make([]string, len(invalid.Issues))
	for i, is := range invalid.Issues {
		out[i] = fmt.Sprintf("%s %s: %s", is.Code, is.Path, is.Message)
	}
	return out
}
