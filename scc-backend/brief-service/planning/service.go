// Package planning is the use case: brief -> guard -> AI plan -> checked, counted outcome. It owns
// the order of these steps and nothing else; each step lives in its own package.
package planning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/sync/errgroup"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/audience"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/budget"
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
	// Budget takes one AI request from the budget before an attempt calls the AI (D25); nil: no
	// budget (tests, replayed answers).
	Budget func(ctx context.Context) error

	running sync.Map // brief id -> struct{}: one planning attempt per brief at a time
}

// planTimeout bounds one attempt. Attempts are detached from the HTTP request: a refreshed page or
// a closed tab does not cancel them, the result is stored and the next read shows it.
const planTimeout = 2 * time.Minute

// claim marks the brief as being planned; false if an attempt is already running.
func (s *Service) claim(id int64) bool {
	_, busy := s.running.LoadOrStore(id, struct{}{})
	return !busy
}

func (s *Service) release(id int64) { s.running.Delete(id) }

// View is a brief with its versions and its latest plan. Plan is always set.
type View struct {
	Brief    brief.Brief      `json:"brief"`
	Versions []brief.Version  `json:"versions"`
	Plan     brief.PlanRecord `json:"plan"`
}

// Create checks the marketer's text with the guard, stores the brief and plans it.
func (s *Service) Create(ctx context.Context, text string) (View, error) {
	text, err := brief.UserText(text)
	if err != nil {
		return View{}, err
	}
	now := s.Clock()
	b, err := s.Briefs.Create(ctx, text, now, s.placeholder(now))
	if err != nil {
		return View{}, err
	}
	s.claim(b.ID) // a new brief: nobody else knows its id yet
	defer s.release(b.ID)
	if findings := guard.Scan(b.Text); len(findings) > 0 {
		return s.record(ctx, b, Rejected{Reason: guardReason, Findings: findings, Feedback: planner.Feedback{}.OrEmpty()},
			planner.Answer[string]{Model: "guard", Raw: "{}"}, now, time.Now())
	}
	return s.plan(ctx, b, nil)
}

// placeholder is the plan a version has while its planning attempt runs.
func (s *Service) placeholder(now time.Time) brief.PlanRecord {
	raw, _ := MarshalOutcome(Planning{Since: now.UTC()})
	return brief.PlanRecord{ReferenceAt: now, Status: StatusPlanning, Model: "none", PromptVersion: planner.PromptVersion,
		RawOutput: "", Result: raw, CreatedAt: now.UTC()}
}

const guardReason = "The brief contains instructions to the system, asks to change data or to bypass consent. " +
	"Only audiences can be selected; write a new brief without that part."

// Answer turns the answers into the brief's next version and plans it again.
func (s *Service) Answer(ctx context.Context, id int64, req AnswerRequest) (View, error) {
	if !s.claim(id) {
		return View{}, ErrBusy
	}
	defer s.release(id)
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	last, err := s.Briefs.LatestPlan(ctx, id)
	if err != nil {
		return View{}, err
	}
	if req.PlanID != last.ID || last.BriefVersion != b.Version {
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
	now := s.Clock()
	b, err = s.Briefs.AddVersion(ctx, id, b.Version, next, brief.FromClarification, now, s.placeholder(now))
	if errors.Is(err, brief.ErrStaleVersion) {
		return View{}, ErrStale
	}
	if err != nil {
		return View{}, err
	}
	return s.plan(ctx, b, knownRules(open.Questions, req.Answers, next))
}

// knownRules: when the answer is a single option, the new version's text is exactly the text that
// option's rule was written and counted from, so that rule is reused: the marketer gets the
// audience the option showed, not a fresh AI reading of the same words.
func knownRules(qs []QuestionView, answers []AnswerInput, next string) map[string]json.RawMessage {
	if len(answers) != 1 {
		return nil
	}
	c, ok := answers[0].Choice.(OptionChoice)
	if !ok {
		return nil
	}
	return map[string]json.RawMessage{next: qs[answers[0].Question].Options[c.Index].Rule}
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
			if findings := guard.Scan(choice); len(findings) > 0 { // the AI's words become brief text too
				return nil, badAnswer("question %d: this option cannot be used; write your own answer", a.Question)
			}
		case TextChoice:
			cleaned, err := brief.UserText(c.Text)
			if err != nil {
				return nil, badAnswer("question %d: write an answer (at most %d characters) or choose an option", a.Question, brief.MaxLength)
			}
			choice = cleaned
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

// Replan retries the latest version when its last attempt failed, or was left "planning" by a
// stopped service. A brief with an answer (ready, questions, rejected) is not planned again: the
// marketer's view of it does not change behind their back.
func (s *Service) Replan(ctx context.Context, id int64) (View, error) {
	if !s.claim(id) {
		return View{}, ErrBusy
	}
	defer s.release(id)
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	last, err := s.Briefs.LatestPlan(ctx, id)
	if err != nil {
		return View{}, err
	}
	if last.Status != StatusError && last.Status != StatusPlanning { // planning, unclaimed: orphaned
		return View{}, ErrNotRetryable
	}
	return s.plan(ctx, b, nil)
}

// ErrNothingToUndo: only a rejected answer can be undone.
var ErrNothingToUndo = errors.New("only an answer the AI rejected can be undone")

// Undo takes back the answer whose version the AI rejected: the version before it comes back as a
// new version, with the questions it had (copied, no AI call). The rejected version stays in the
// history.
func (s *Service) Undo(ctx context.Context, id, planID int64) (View, error) {
	if !s.claim(id) {
		return View{}, ErrBusy
	}
	defer s.release(id)
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	last, err := s.Briefs.LatestPlan(ctx, id)
	if err != nil {
		return View{}, err
	}
	if last.ID != planID || last.BriefVersion != b.Version {
		return View{}, ErrStale
	}
	if last.Status != StatusReject || b.Version < 2 {
		return View{}, ErrNothingToUndo
	}
	vs, err := s.Briefs.Versions(ctx, id)
	if err != nil {
		return View{}, err
	}
	before := vs[len(vs)-2]
	questions, err := s.Briefs.PlanFor(ctx, id, before.Version)
	if err != nil || questions.Status != StatusClarify {
		return View{}, ErrNothingToUndo
	}
	now := s.Clock()
	again := questions
	again.Model, again.RawOutput, again.DurationMS, again.CreatedAt = "undo", "", 0, now.UTC()
	b, err = s.Briefs.AddVersion(ctx, id, b.Version, before.Text, brief.FromUndo, now, again)
	if errors.Is(err, brief.ErrStaleVersion) {
		return View{}, ErrStale
	}
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, b)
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
	return View{Brief: b, Versions: vs, Plan: p}, nil
}

// plan runs one planning attempt on the brief's latest version and records it. known: rules
// already written and counted for an exact brief text (see knownRules).
func (s *Service) plan(ctx context.Context, b brief.Brief, known map[string]json.RawMessage) (View, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), planTimeout)
	defer cancel()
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
	o, ans := s.decide(ctx, b, now, known)
	return s.record(ctx, b, o, ans, now, start)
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
		DurationMS: int(time.Since(start).Milliseconds()), CreatedAt: time.Now().UTC()}
	next, move := nextStatus(o)
	if _, rejected := o.(Rejected); rejected && b.Version > 1 {
		// An answer was rejected, not the brief: the brief stays open and the answer can be undone.
		next = brief.Clarifying
	}
	b, err = s.Briefs.Record(ctx, b.ID, rec, next, move)
	if err != nil {
		return View{}, err
	}
	s.Log.Info("planned", "brief", b.ID, "version", b.Version, "status", o.Status(), "model", model, "ms", rec.DurationMS)
	return s.view(ctx, b)
}

// nextStatus: a failed attempt leaves the brief where it was.
func nextStatus(o Outcome) (next brief.Status, move bool) {
	switch o.(type) {
	case Ready:
		return brief.AudienceReady, true
	case Clarify:
		return brief.Clarifying, true
	case Rejected:
		return brief.Rejected, true
	}
	return brief.Draft, false
}

// decide: read the brief, then write and check the rule(s). Our own failures (database) become
// Failed immediately; the AI's mistakes are sent back to it once.
func (s *Service) decide(ctx context.Context, b brief.Brief, now time.Time, known map[string]json.RawMessage) (Outcome, planner.Answer[string]) {
	audit := &auditLog{}
	cat, err := s.Catalog.Catalog(ctx)
	if err != nil {
		s.Log.Error("catalog", "err", err)
		return Failed{Error: "The customer data is not reachable right now. Try again."}, audit.answer()
	}
	in := planner.Input{Brief: b.Text, Catalog: cat, TenantName: s.TenantName, Now: now, Location: s.Location,
		FinalRound: b.Version > planner.MaxRounds}

	reading, failed := s.read(ctx, in, audit)
	if failed != nil {
		return failed, audit.answer()
	}
	feedback := reading.GetFeedback().OrEmpty()

	switch r := reading.(type) {
	case planner.RejectReading:
		return Rejected{Reason: r.Reason, Findings: []guard.Finding{}, Feedback: feedback}, audit.answer()
	case planner.ReadyReading:
		a, failed := s.ruleFor(ctx, in, b.Text, audience.WithFunnels, known, audit)
		if failed != nil {
			return failed, audit.answer()
		}
		return Ready{Audience: a, Feedback: feedback}, audit.answer()
	case planner.ClarifyReading:
		qs, failed := s.countOptions(ctx, in, b.Text, r.Questions, audit)
		if failed != nil {
			return failed, audit.answer()
		}
		return Clarify{Questions: qs, Feedback: feedback}, audit.answer()
	}
	return Failed{Error: "The AI gave an answer of an unknown kind."}, audit.answer()
}

// read asks for the reading, retrying once if it is unusable (or asks questions in the final round).
func (s *Service) read(ctx context.Context, in planner.Input, audit *auditLog) (planner.Reading, Outcome) {
	for attempt := 1; attempt <= 2; attempt++ {
		a, err := s.Planner.Read(ctx, in)
		audit.add(a.Model, a.Raw)
		var unusable *planner.UnusableError
		switch {
		case errors.As(err, &unusable):
			in.Problems = []string{unusable.Reason}
		case err != nil:
			return nil, s.unavailable(err)
		case in.FinalRound && a.Value.Status() == planner.Clarify:
			in.Problems = []string{"this is the final round: do not ask questions"}
		default:
			return a.Value, nil
		}
		s.Log.Warn("reading rejected", "attempt", attempt, "problems", in.Problems)
	}
	return nil, Failed{Error: "The AI could not read this brief. Try again or rephrase it."}
}

// errInvalidRule: the AI could not write a valid rule for a text, even after a retry.
var errInvalidRule = errors.New("no valid rule")

// ruleFor writes the rule for one exact brief text (or takes the known one) and evaluates it,
// retrying once with the DSL's problems.
func (s *Service) ruleFor(ctx context.Context, base planner.Input, text string, detail audience.Detail, known map[string]json.RawMessage, audit *auditLog) (audience.Audience, Outcome) {
	if raw, ok := known[text]; ok {
		if a, err := s.Audience.Evaluate(ctx, raw, base.Catalog, base.Now, s.Location, detail); err == nil {
			return a, nil
		}
		// the known rule no longer holds (e.g. the vocabulary changed): write a new one
	}
	a, err := s.writeRule(ctx, base, text, detail, audit)
	switch {
	case errors.Is(err, errInvalidRule):
		return audience.Audience{}, Failed{Error: "The AI could not write a valid audience rule for this brief. Try again or rephrase it."}
	case errors.Is(err, planner.ErrUnavailable):
		return audience.Audience{}, s.unavailable(err)
	case err != nil:
		s.Log.Error("evaluate", "err", err)
		return audience.Audience{}, Failed{Error: "The audience could not be counted right now. Try again."}
	}
	return a, nil
}

// writeRule asks the AI for a rule and evaluates it, with one retry that lists the DSL's problems.
func (s *Service) writeRule(ctx context.Context, base planner.Input, text string, detail audience.Detail, audit *auditLog) (audience.Audience, error) {
	in := base
	in.Brief, in.Problems = text, nil
	for attempt := 1; attempt <= 2; attempt++ {
		a, err := s.Planner.Rule(ctx, in)
		audit.add(a.Model, a.Raw)
		var unusable *planner.UnusableError
		switch {
		case errors.As(err, &unusable):
			in.Problems = []string{unusable.Reason}
		case err != nil:
			return audience.Audience{}, err
		default:
			aud, err := s.Audience.Evaluate(ctx, a.Value, base.Catalog, base.Now, s.Location, detail)
			var invalid *issue.InvalidError
			if errors.As(err, &invalid) {
				in.Problems = problems(invalid)
				break
			}
			return aud, err // a database error is ours, not the AI's: no retry
		}
		s.Log.Warn("rule rejected", "attempt", attempt, "problems", in.Problems)
	}
	return audience.Audience{}, errInvalidRule
}

// maxParallelRules bounds the AI calls made at once for clarification options.
const maxParallelRules = 3

// countOptions writes each option's rule from the brief as it would read with that option chosen,
// a few at a time, and counts it. An option the AI cannot write a valid rule for is dropped; a
// question left with no options, or an unreachable AI, fails the attempt.
func (s *Service) countOptions(ctx context.Context, in planner.Input, text string, qs []planner.Question, audit *auditLog) ([]QuestionView, Outcome) {
	views := make([]QuestionView, len(qs))
	found := make([][]*OptionView, len(qs))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(maxParallelRules)
	for qi, q := range qs {
		views[qi] = QuestionView{Topic: q.Topic, Question: q.Question}
		found[qi] = make([]*OptionView, len(q.Options))
		for oi, o := range q.Options {
			g.Go(func() error {
				chosen := brief.WithAnswers(text, []brief.Answer{{Question: q.Question, Choice: o.BriefAddition}})
				a, err := s.writeRule(gctx, in, chosen, audience.CountsOnly, audit)
				if errors.Is(err, errInvalidRule) {
					s.Log.Warn("option dropped", "question", qi, "option", oi)
					return nil
				}
				if err != nil {
					return err
				}
				found[qi][oi] = &OptionView{Label: o.Label, BriefAddition: o.BriefAddition, Counts: a.Counts,
					Conditions: a.Conditions, Channels: a.Channels, Rule: a.Rule}
				return nil
			})
		}
	}
	if err := g.Wait(); err != nil {
		if errors.Is(err, planner.ErrUnavailable) {
			return nil, s.unavailable(err)
		}
		s.Log.Error("options", "err", err)
		return nil, Failed{Error: "The audience could not be counted right now. Try again."}
	}
	for qi := range views {
		for _, o := range found[qi] {
			if o != nil {
				views[qi].Options = append(views[qi].Options, *o)
			}
		}
		if len(views[qi].Options) == 0 {
			return nil, Failed{Error: "The AI could not write valid audiences for the options of a question. Try again or rephrase the brief."}
		}
	}
	return views, nil
}

func (s *Service) unavailable(err error) Outcome {
	s.Log.Error("planner", "err", err)
	if errors.Is(err, planner.ErrNotRecorded) {
		return Failed{Error: "Demo mode (no ANTHROPIC_API_KEY): only recorded briefs, such as the examples on the start screen, can be planned. Add a key to .env to plan any brief."}
	}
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

// auditLog collects every raw AI answer of one attempt (calls may run in parallel).
type auditLog struct {
	mu    sync.Mutex
	model string
	raw   strings.Builder
}

func (l *auditLog) add(model, raw string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if model != "" {
		l.model = model
	}
	if raw != "" {
		l.raw.WriteString(raw)
		l.raw.WriteString("\n")
	}
}

func (l *auditLog) answer() planner.Answer[string] {
	l.mu.Lock()
	defer l.mu.Unlock()
	return planner.Answer[string]{Model: l.model, Raw: l.raw.String()}
}
