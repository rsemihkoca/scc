// Package planning is the use case: brief -> guard -> AI plan -> checked, counted outcome. It owns
// the order of these steps and nothing else; each step lives in its own package.
package planning

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/audience"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/guard"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planner"
	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
)

// CatalogSource gives the tenant's catalog (port; the crm package implements it).
type CatalogSource interface {
	Catalog(ctx context.Context) (catalog.Catalog, error)
}

// Service runs planning for one tenant. All dependencies are explicit (main wires them).
type Service struct {
	Briefs     *brief.Store
	Planner    planner.Planner
	Audience   audience.Service
	Catalog    CatalogSource
	TenantName string
	Location   *time.Location   // the user's zone
	Clock      func() time.Time // the reference moment of every plan
	Log        *slog.Logger

	mu sync.Mutex // guards the audit text while option rules are written in parallel
}

// View is a brief with its versions and its latest plan. Plan is always set.
type View struct {
	Brief    brief.Brief      `json:"brief"`
	Versions []brief.Version  `json:"versions"`
	Plan     brief.PlanRecord `json:"plan"`
}

// Create checks the marketer's text with the guard, stores the brief and plans it.
func (s *Service) Create(ctx context.Context, text string) (View, error) {
	b, err := s.Briefs.Create(ctx, text, s.Clock())
	if err != nil {
		return View{}, err
	}
	if findings := guard.Scan(b.Text); len(findings) > 0 {
		return s.record(ctx, b, Rejected{Reason: guardReason, Findings: findings, Feedback: planner.Feedback{}.OrEmpty()},
			planner.Answer[string]{Model: "guard", Raw: "{}"}, time.Now())
	}
	return s.plan(ctx, b)
}

const guardReason = "The brief contains instructions to the system, asks to change data or to bypass consent. " +
	"Only audiences can be selected; write a new brief without that part."

// Answer turns the answers into the brief's next version and plans it again.
func (s *Service) Answer(ctx context.Context, id int64, req AnswerRequest) (View, error) {
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	last, err := s.Briefs.LatestPlan(ctx, id)
	if err != nil {
		return View{}, err
	}
	if last == nil {
		return View{}, ErrNoQuestions
	}
	if req.PlanID != last.ID {
		return View{}, ErrStale
	}
	outcome, err := UnmarshalOutcome(last.Result)
	if err != nil {
		return View{}, err
	}
	open, ok := outcome.(Clarify)
	if !ok {
		return View{}, ErrNoQuestions
	}
	merged, err := s.answers(open.Questions, req.Answers)
	if err != nil {
		return View{}, err
	}
	next := brief.WithAnswers(b.Text, merged)
	if utf8.RuneCountInString(next) > brief.MaxLength {
		return View{}, badAnswer("with these answers the brief would be longer than %d characters; shorten your answers", brief.MaxLength)
	}
	b, err = s.Briefs.AddVersion(ctx, id, next, brief.FromClarification, s.Clock())
	if err != nil {
		return View{}, err
	}
	return s.plan(ctx, b)
}

// answers checks every answer and returns them in brief form. Only text the marketer typed goes
// through the guard: the AI's questions and options are its own words.
func (s *Service) answers(qs []QuestionView, in []AnswerInput) ([]brief.Answer, error) {
	if len(in) == 0 {
		return nil, badAnswer("answer at least one question")
	}
	seen := map[int]bool{}
	var out []brief.Answer
	for _, a := range in {
		if a.Question < 0 || a.Question >= len(qs) {
			return nil, badAnswer("there is no question %d", a.Question)
		}
		if seen[a.Question] {
			return nil, badAnswer("question %d is answered twice", a.Question)
		}
		seen[a.Question] = true
		q := qs[a.Question]
		var choice string
		switch c := a.Choice.(type) {
		case OptionChoice:
			if c.Index < 0 || c.Index >= len(q.Options) {
				return nil, badAnswer("question %d has no option %d", a.Question, c.Index)
			}
			choice = q.Options[c.Index].BriefAddition
		case TextChoice:
			choice = strings.TrimSpace(c.Text)
			if choice == "" {
				return nil, badAnswer("question %d: write an answer or choose an option", a.Question)
			}
			if findings := guard.Scan(choice); len(findings) > 0 {
				return nil, badAnswer("question %d: the answer contains %s (%q); only audience descriptions are accepted", a.Question, findings[0].Kind, findings[0].Phrase)
			}
		default:
			return nil, badAnswer("question %d: choose an option or write an answer", a.Question)
		}
		out = append(out, brief.Answer{Question: q.Question, Choice: choice})
	}
	return out, nil
}

// Replan plans the latest version again (e.g. after the AI was unreachable).
func (s *Service) Replan(ctx context.Context, id int64) (View, error) {
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	if b.Status == brief.Rejected {
		return View{}, fmt.Errorf("%w: a rejected brief is final; write a new one", brief.ErrBadTransition)
	}
	return s.plan(ctx, b)
}

// Get returns a brief with its versions and latest plan.
func (s *Service) Get(ctx context.Context, id int64) (View, error) {
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, b)
}

func (s *Service) view(ctx context.Context, b brief.Brief) (View, error) {
	vs, err := s.Briefs.Versions(ctx, b.ID)
	if err != nil {
		return View{}, err
	}
	p, err := s.Briefs.LatestPlan(ctx, b.ID)
	if err != nil {
		return View{}, err
	}
	if p == nil { // e.g. the service stopped between storing the brief and its plan
		raw, _ := MarshalOutcome(Failed{Error: "This brief has not been planned yet. Try again."})
		p = &brief.PlanRecord{BriefVersion: b.Version, Status: StatusError, Model: "none", PromptVersion: planner.PromptVersion, Result: raw}
	}
	return View{Brief: b, Versions: vs, Plan: *p}, nil
}

// plan runs one planning attempt on the brief's latest version and records it.
func (s *Service) plan(ctx context.Context, b brief.Brief) (View, error) {
	start := time.Now()
	o, ans := s.decide(ctx, b, s.Clock())
	return s.record(ctx, b, o, ans, start)
}

// record stores the attempt and moves the brief. It runs even if the client has gone away.
func (s *Service) record(ctx context.Context, b brief.Brief, o Outcome, ans planner.Answer[string], start time.Time) (View, error) {
	ctx = context.WithoutCancel(ctx)
	raw, err := MarshalOutcome(o)
	if err != nil {
		return View{}, err
	}
	model := ans.Model
	if model == "" {
		model = "none"
	}
	rec := brief.PlanRecord{BriefVersion: b.Version, ReferenceAt: s.Clock(), Status: o.Status(), Model: model,
		PromptVersion: planner.PromptVersion, RawOutput: ans.Raw, Result: raw,
		DurationMS: int(time.Since(start).Milliseconds()), CreatedAt: time.Now().UTC()}
	if _, err := s.Briefs.AddPlan(ctx, b.ID, rec); err != nil {
		return View{}, err
	}
	if next, ok := nextStatus(o); ok {
		if err := s.Briefs.SetStatus(ctx, b.ID, next); err != nil {
			return View{}, err
		}
		b.Status = next
	}
	s.Log.Info("planned", "brief", b.ID, "version", b.Version, "status", o.Status(), "model", model, "ms", rec.DurationMS)
	return s.view(ctx, b)
}

// nextStatus: a failed attempt leaves the brief where it was.
func nextStatus(o Outcome) (brief.Status, bool) {
	switch o.(type) {
	case Ready:
		return brief.AudienceReady, true
	case Clarify:
		return brief.Clarifying, true
	case Rejected:
		return brief.Rejected, true
	}
	return "", false
}

// decide: read the brief, then write and check the rule(s). Our own failures (database) become
// Failed immediately; the AI's mistakes are sent back to it once.
func (s *Service) decide(ctx context.Context, b brief.Brief, now time.Time) (Outcome, planner.Answer[string]) {
	cat, err := s.Catalog.Catalog(ctx)
	if err != nil {
		s.Log.Error("catalog", "err", err)
		return Failed{Error: "The customer data is not reachable right now. Try again."}, planner.Answer[string]{}
	}
	in := planner.Input{Brief: b.Text, Catalog: cat, TenantName: s.TenantName, Now: now, Location: s.Location,
		FinalRound: b.Version > planner.MaxRounds}
	audit := planner.Answer[string]{}

	reading, failed := s.read(ctx, b, in, &audit)
	if failed != nil {
		return failed, audit
	}
	feedback := reading.GetFeedback().OrEmpty()

	switch r := reading.(type) {
	case planner.RejectReading:
		return Rejected{Reason: r.Reason, Findings: []guard.Finding{}, Feedback: feedback}, audit

	case planner.ReadyReading:
		a, failed := s.ruleFor(ctx, in, b.Text, audience.WithStages, &audit)
		if failed != nil {
			return failed, audit
		}
		return Ready{Audience: a, Feedback: feedback}, audit

	case planner.ClarifyReading:
		qs, failed := s.countOptions(ctx, in, b.Text, r.Questions, &audit)
		if failed != nil {
			return failed, audit
		}
		return Clarify{Questions: qs, Feedback: feedback}, audit
	}
	return Failed{Error: "The AI gave an answer of an unknown kind."}, audit
}

// read asks for the reading, retrying once if it is unusable (or asks questions in the final round).
func (s *Service) read(ctx context.Context, b brief.Brief, in planner.Input, audit *planner.Answer[string]) (planner.Reading, Outcome) {
	for attempt := 1; attempt <= 2; attempt++ {
		a, err := s.Planner.Read(ctx, in)
		audit.Model, audit.Raw = a.Model, audit.Raw+a.Raw+"\n"
		var unusable *planner.UnusableError
		switch {
		case errors.As(err, &unusable):
			in.Problems = []string{unusable.Reason}
		case err != nil:
			return nil, s.unavailable(b, err)
		case in.FinalRound && a.Value.Status() == planner.Clarify:
			in.Problems = []string{"this is the final round: do not ask questions"}
		default:
			return a.Value, nil
		}
		s.Log.Warn("reading rejected", "brief", b.ID, "attempt", attempt, "problems", in.Problems)
	}
	return nil, Failed{Error: "The AI could not read this brief. Try again or rephrase it."}
}

// ruleFor writes the rule for one exact brief text and evaluates it, retrying once with the
// DSL's problems.
func (s *Service) ruleFor(ctx context.Context, base planner.Input, text string, detail audience.Detail, audit *planner.Answer[string]) (audience.Audience, Outcome) {
	in := base
	in.Brief, in.Problems = text, nil
	for attempt := 1; attempt <= 2; attempt++ {
		a, err := s.Planner.Rule(ctx, in)
		s.mu.Lock()
		audit.Raw += a.Raw + "\n"
		s.mu.Unlock()
		var unusable *planner.UnusableError
		switch {
		case errors.As(err, &unusable):
			in.Problems = []string{unusable.Reason}
		case err != nil:
			return audience.Audience{}, s.unavailable(brief.Brief{}, err)
		default:
			aud, err := s.Audience.Evaluate(ctx, a.Value, base.Catalog, base.Now, s.Location, detail)
			var invalid *issue.InvalidError
			switch {
			case errors.As(err, &invalid):
				in.Problems = problems(invalid)
			case err != nil: // our side (database): not the AI's mistake
				s.Log.Error("evaluate", "err", err)
				return audience.Audience{}, Failed{Error: "The audience could not be counted right now. Try again."}
			default:
				return aud, nil
			}
		}
		s.Log.Warn("rule rejected", "attempt", attempt, "problems", in.Problems)
	}
	return audience.Audience{}, Failed{Error: "The AI could not write a valid audience rule for this brief. Try again or rephrase it."}
}

// countOptions writes each option's rule from the brief as it would read with that option chosen,
// in parallel, and counts it.
func (s *Service) countOptions(ctx context.Context, in planner.Input, text string, qs []planner.Question, audit *planner.Answer[string]) ([]QuestionView, Outcome) {
	type result struct {
		q, o   int
		counts audience.Audience
		failed Outcome
	}
	var wg sync.WaitGroup
	results := make(chan result)
	for qi, q := range qs {
		for oi, o := range q.Options {
			wg.Add(1)
			go func() {
				defer wg.Done()
				chosen := brief.WithAnswers(text, []brief.Answer{{Question: q.Question, Choice: o.BriefAddition}})
				a, failed := s.ruleFor(ctx, in, chosen, audience.CountsOnly, audit)
				results <- result{qi, oi, a, failed}
			}()
		}
	}
	go func() { wg.Wait(); close(results) }()

	views := make([]QuestionView, len(qs))
	for qi, q := range qs {
		views[qi] = QuestionView{Topic: q.Topic, Question: q.Question, Options: make([]OptionView, len(q.Options))}
	}
	var failed Outcome
	for r := range results {
		if r.failed != nil {
			failed = r.failed
			continue
		}
		o := qs[r.q].Options[r.o]
		views[r.q].Options[r.o] = OptionView{Label: o.Label, BriefAddition: o.BriefAddition, Counts: r.counts.Counts}
	}
	if failed != nil {
		return nil, failed
	}
	return views, nil
}

func (s *Service) unavailable(b brief.Brief, err error) Outcome {
	s.Log.Error("planner", "brief", b.ID, "err", err)
	if errors.Is(err, planner.ErrUnavailable) {
		return Failed{Error: "The AI service is not available right now. Try again."}
	}
	return Failed{Error: "The AI service failed. Try again."}
}

func problems(invalid *issue.InvalidError) []string {
	out := make([]string, len(invalid.Issues))
	for i, is := range invalid.Issues {
		out[i] = fmt.Sprintf("%s %s: %s", is.Code, is.Path, is.Message)
	}
	return out
}
