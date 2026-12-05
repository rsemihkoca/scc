// Package planning is the use case: brief -> guard -> AI plan -> checked, counted result. It owns
// the order of these steps and nothing else; each step lives in its own package.
package planning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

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
}

// View is a brief with its versions and its latest plan.
type View struct {
	Brief    brief.Brief       `json:"brief"`
	Versions []brief.Version   `json:"versions"`
	Plan     *brief.PlanRecord `json:"plan"`
}

var ErrNoQuestions = errors.New("the brief has no open questions")

// BadAnswerError: an answer does not match the open questions.
type BadAnswerError struct{ Msg string }

func (e *BadAnswerError) Error() string { return e.Msg }

func badAnswer(format string, a ...any) error { return &BadAnswerError{Msg: fmt.Sprintf(format, a...)} }

// Create stores a new brief and plans it.
func (s *Service) Create(ctx context.Context, text string) (View, error) {
	b, err := s.Briefs.Create(ctx, text, s.Clock())
	if err != nil {
		return View{}, err
	}
	return s.plan(ctx, b)
}

// AnswerInput is the marketer's answer to question Question: an option, or their own words.
type AnswerInput struct {
	Question int    `json:"question"`
	Option   *int   `json:"option"`
	Text     string `json:"text"`
}

// Answer turns the answers into the brief's next version and plans it again.
func (s *Service) Answer(ctx context.Context, id int64, answers []AnswerInput) (View, error) {
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	last, err := s.Briefs.LatestPlan(ctx, id)
	if err != nil {
		return View{}, err
	}
	var res Result
	if last == nil || json.Unmarshal(last.Result, &res) != nil || res.Status != StatusClarify {
		return View{}, ErrNoQuestions
	}
	if len(answers) == 0 {
		return View{}, badAnswer("answer at least one question")
	}
	var merged []brief.Answer
	for _, a := range answers {
		if a.Question < 0 || a.Question >= len(res.Questions) {
			return View{}, badAnswer("no question %d", a.Question)
		}
		q := res.Questions[a.Question]
		choice := a.Text
		if a.Option != nil {
			if *a.Option < 0 || *a.Option >= len(q.Options) {
				return View{}, badAnswer("question %d has no option %d", a.Question, *a.Option)
			}
			choice = q.Options[*a.Option].BriefAddition
		}
		if choice == "" {
			return View{}, badAnswer("question %d: choose an option or write an answer", a.Question)
		}
		merged = append(merged, brief.Answer{Question: q.Question, Choice: choice})
	}
	b, err = s.Briefs.AddVersion(ctx, id, brief.WithAnswers(b.Text, merged), brief.FromClarification, s.Clock())
	if err != nil {
		return View{}, err
	}
	return s.plan(ctx, b)
}

// Replan plans the latest version again (e.g. after the AI was unreachable).
func (s *Service) Replan(ctx context.Context, id int64) (View, error) {
	b, err := s.Briefs.Get(ctx, id)
	if err != nil {
		return View{}, err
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
	return View{Brief: b, Versions: vs, Plan: p}, err
}

// plan runs one planning attempt on the brief's latest version and records it.
func (s *Service) plan(ctx context.Context, b brief.Brief) (View, error) {
	start, now := time.Now(), s.Clock()
	rec := brief.PlanRecord{BriefVersion: b.Version, Round: b.Version, ReferenceAt: now, PromptVersion: planner.PromptVersion}

	res, out := s.decide(ctx, b, now)
	res.Feedback = res.Feedback.OrEmpty()
	rec.Status, rec.Model, rec.RawOutput = res.Status, out.Model, out.Raw
	if rec.Model == "" {
		rec.Model = "none"
	}
	rec.Result, _ = json.Marshal(res)
	rec.DurationMS = int(time.Since(start).Milliseconds())
	rec.CreatedAt = time.Now().UTC()
	if _, err := s.Briefs.AddPlan(ctx, b.ID, rec); err != nil {
		return View{}, err
	}
	if next, ok := map[string]brief.Status{StatusReady: brief.AudienceReady, StatusClarify: brief.Clarifying, StatusReject: brief.Rejected}[res.Status]; ok {
		if err := s.Briefs.SetStatus(ctx, b.ID, next); err != nil {
			return View{}, err
		}
		b.Status = next
	}
	s.Log.Info("planned", "brief", b.ID, "version", b.Version, "status", res.Status, "ms", rec.DurationMS)
	return s.view(ctx, b)
}

// decide: guard first (deterministic), then the planner, with one retry that lists the problems.
func (s *Service) decide(ctx context.Context, b brief.Brief, now time.Time) (Result, planner.Output) {
	if findings := guard.Scan(b.Text); len(findings) > 0 {
		return Result{
			Status:       StatusReject,
			RejectReason: "The brief contains instructions to the system or asks to change data. Only audiences can be selected; please rewrite the brief without them.",
			Findings:     findings,
		}, planner.Output{Model: "guard", Raw: "{}"}
	}
	cat, err := s.Catalog.Catalog(ctx)
	if err != nil {
		s.Log.Error("catalog", "err", err)
		return Result{Status: StatusError, Error: "The customer data is not reachable right now. Try again."}, planner.Output{}
	}
	in := planner.Input{Brief: b.Text, Catalog: cat, TenantName: s.TenantName, Now: now, Location: s.Location,
		FinalRound: b.Version > planner.MaxRounds}

	var out planner.Output
	for attempt := 1; attempt <= 2; attempt++ {
		out, err = s.Planner.Plan(ctx, in)
		var problems []string
		var unusable *planner.UnusableError
		switch {
		case errors.As(err, &unusable):
			problems = []string{unusable.Reason}
		case err != nil:
			s.Log.Error("planner", "brief", b.ID, "err", err)
			return Result{Status: StatusError, Error: "The AI service is not reachable right now. Try again."}, out
		default:
			res, ps := s.check(ctx, out, cat, now, in.FinalRound)
			if len(ps) == 0 {
				return res, out
			}
			problems = ps
		}
		s.Log.Warn("planner output rejected", "brief", b.ID, "attempt", attempt, "problems", problems)
		in.Problems = problems
	}
	return Result{Status: StatusError, Error: "The AI could not produce a valid audience for this brief. Try rephrasing it."}, out
}

// check validates the planner's answer with the DSL and counts every rule in it. Problems are
// written for the planner, so a retry can fix them.
func (s *Service) check(ctx context.Context, out planner.Output, cat catalog.Catalog, now time.Time, final bool) (Result, []string) {
	res := Result{Status: string(out.Status), Feedback: out.Feedback}
	evaluate := func(where string, raw json.RawMessage) (*audience.Audience, []string) {
		a, err := s.Audience.Evaluate(ctx, raw, cat, now, s.Location)
		var invalid *issue.InvalidError
		if errors.As(err, &invalid) {
			ps := make([]string, len(invalid.Issues))
			for i, is := range invalid.Issues {
				ps[i] = fmt.Sprintf("%s: %s %s: %s", where, is.Code, is.Path, is.Message)
			}
			return nil, ps
		}
		if err != nil {
			return nil, []string{where + ": " + err.Error()}
		}
		return &a, nil
	}

	switch out.Status {
	case planner.Ready:
		a, ps := evaluate("rule", out.Rule)
		res.Audience = a
		return res, ps
	case planner.Clarify:
		if final {
			return res, []string{"this is the final round: do not ask questions"}
		}
		var problems []string
		for qi, q := range out.Questions {
			qv := QuestionView{Topic: q.Topic, Question: q.Question}
			for oi, o := range q.Options {
				a, ps := evaluate(fmt.Sprintf("question %d option %d", qi+1, oi+1), o.Rule)
				problems = append(problems, ps...)
				if a != nil {
					qv.Options = append(qv.Options, OptionView{Label: o.Label, BriefAddition: o.BriefAddition, Counts: a.Counts})
				}
			}
			res.Questions = append(res.Questions, qv)
		}
		return res, problems
	case planner.Reject:
		res.RejectReason = *out.RejectReason
		return res, nil
	}
	return res, []string{fmt.Sprintf("unknown status %q", out.Status)}
}
