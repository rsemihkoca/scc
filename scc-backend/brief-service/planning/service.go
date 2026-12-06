// Package planning is the use case: brief -> guard -> AI plan -> checked, counted outcome. It owns
// the order of these steps and nothing else; each step lives in its own package.
package planning

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"scc/dsl/pipeline"
	"sync"
	"time"
	"unicode/utf8"

	"scc/brief-service/audience"
	"scc/brief-service/brief"
	"scc/brief-service/guard"
	"scc/brief-service/planner"
	"scc/dsl/catalog"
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
	// Background: create, answer and retry return at once and the attempt runs on (the UI follows
	// its progress). Off in tests, which wait for the outcome.
	Background bool
	// Budget takes one AI request from the budget before an attempt calls the AI (D25); nil: no
	// budget (tests, replayed answers).
	Budget func(ctx context.Context) error

	running sync.Map // brief id -> *auditLog (or a placeholder): one planning attempt per brief at a time
}

// planTimeout bounds one attempt. Attempts are detached from the HTTP request: a refreshed page or
// a closed tab does not cancel them, the result is stored and the next read shows it.
const planTimeout = 2 * time.Minute

// claim marks the brief as being planned; false if an attempt is already running. The attempt that
// starts takes the claim over (plan), so a release only frees a claim that started nothing.
func (s *Service) claim(id int64) (*auditLog, bool) {
	l := &auditLog{progress: AttemptProgress{Step: "reading"}}
	_, busy := s.running.LoadOrStore(id, l)
	return l, !busy
}

func (s *Service) release(id int64, l *auditLog) { s.running.CompareAndDelete(id, l) }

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
	l, _ := s.claim(b.ID) // a new brief: nobody else knows its id yet
	defer s.release(b.ID, l)
	if findings := guard.Scan(b.Text); len(findings) > 0 {
		return s.record(ctx, b, Rejected{Reason: guardReason, Findings: findings, Feedback: planner.Feedback{}.OrEmpty()},
			planner.Answer[string]{Model: "guard", Raw: "{}"}, now, time.Now())
	}
	return s.plan(ctx, b, []knownRule{})
}

// placeholder is the plan a version has while its planning attempt runs.
func (s *Service) placeholder(now time.Time) brief.PlanRecord {
	raw, _ := MarshalOutcome(Planning{Since: now.UTC(), Progress: AttemptProgress{Step: "reading"}})
	return brief.PlanRecord{ReferenceAt: now, Status: StatusPlanning, Model: "none", PromptVersion: planner.PromptVersion,
		RawOutput: "", Result: raw, CreatedAt: now.UTC()}
}

const guardReason = "The brief contains instructions to the system, asks to change data or to bypass consent. " +
	"Only audiences can be selected; write a new brief without that part."

// Answer turns the answers into the brief's next version and plans it again.
func (s *Service) Answer(ctx context.Context, id int64, req AnswerRequest) (View, error) {
	l, ok := s.claim(id)
	if !ok {
		return View{}, ErrBusy
	}
	defer s.release(id, l)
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
func knownRules(qs []QuestionView, answers []AnswerInput, next string) []knownRule {
	if len(answers) != 1 {
		return []knownRule{}
	}
	c, ok := answers[0].Choice.(OptionChoice)
	if !ok {
		return []knownRule{}
	}
	return []knownRule{{text: next, rule: qs[answers[0].Question].Options[c.Index].Rule}}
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

// Replan retries the latest version when its last attempt failed (an attempt interrupted by a
// restart is recorded as failed at startup). A brief with an answer (ready, questions, rejected) is
// not planned again: the marketer's view of it does not change behind their back.
func (s *Service) Replan(ctx context.Context, id int64) (View, error) {
	l, ok := s.claim(id)
	if !ok {
		return View{}, ErrBusy
	}
	defer s.release(id, l)
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	last, err := s.Briefs.LatestPlan(ctx, id)
	if err != nil {
		return View{}, err
	}
	if last.Status != StatusError {
		return View{}, ErrNotRetryable
	}
	again := s.placeholder(s.Clock())
	again.BriefVersion = b.Version
	if b, err = s.Briefs.Record(ctx, id, again); err != nil { // "planning" again
		return View{}, err
	}
	return s.plan(ctx, b, []knownRule{})
}

// ErrNothingToUndo: only a rejected answer can be undone.
var ErrNothingToUndo = errors.New("only an answer the AI rejected can be undone")

// Undo takes back the answer whose version the AI rejected: the version before it comes back as a
// new version, with the questions it had (copied, no AI call). The rejected version stays in the
// history.
func (s *Service) Undo(ctx context.Context, id, planID int64) (View, error) {
	l, ok := s.claim(id)
	if !ok {
		return View{}, ErrBusy
	}
	defer s.release(id, l)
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

// RecoverInterrupted runs once at startup: an attempt left "planning" by a stopped process is
// recorded as failed (the marketer can retry it), so no brief waits for an attempt that is gone.
func (s *Service) RecoverInterrupted(ctx context.Context) error {
	bs, err := s.Briefs.Interrupted(ctx)
	if err != nil {
		return err
	}
	for _, b := range bs {
		now := s.Clock()
		if _, err := s.record(ctx, b, Failed{Error: "Planning this brief was interrupted (the service restarted). Try again."},
			planner.Answer[string]{}, now, now); err != nil {
			return err
		}
	}
	return nil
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
	if p.Status == StatusPlanning { // show where the running attempt is
		if l, ok := s.running.Load(b.ID); ok {
			if o, err := UnmarshalOutcome(p.Result); err == nil {
				planning := o.(Planning)
				planning.Progress = l.(*auditLog).now()
				p.Result, _ = MarshalOutcome(planning)
			}
		}
	}
	if p.Status == StatusReady {
		p.Result = withKinds(p.Result)
	}
	return View{Brief: b, Versions: vs, Plan: p}, nil
}

// withKinds gives a plan stored before conditions had kinds its kinds, from its own rule (the
// stored plan is not changed; a result that cannot be read is returned as it is).
func withKinds(result json.RawMessage) json.RawMessage {
	o, err := UnmarshalOutcome(result)
	r, ok := o.(Ready)
	if err != nil || !ok || len(r.Audience.Kinds) == len(r.Audience.Conditions) {
		return result
	}
	parsed, err := pipeline.Decoded(r.Audience.Rule)
	if err != nil {
		return result
	}
	r.Audience.Kinds = audience.KindsOf(parsed)
	out, err := MarshalOutcome(r)
	if err != nil {
		return result
	}
	return out
}
