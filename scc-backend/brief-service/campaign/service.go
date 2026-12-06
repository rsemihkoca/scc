package campaign

import (
	"context"
	"errors"
	"fmt"
	"go.opentelemetry.io/otel/attribute"
	"log/slog"
	"scc/brief-service/observe"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/brief-service/audience"
	"scc/brief-service/brief"
	"scc/brief-service/budget"
	"scc/brief-service/crm"
	"scc/brief-service/planner"
	"scc/brief-service/planning"
	"scc/dsl/catalog"
	"scc/dsl/compile"
	"scc/dsl/pipeline"
	"scc/dsl/rule"
)

// CRM is what the campaign reads from the customer's data: the catalog and who matches a rule
// (ids and consents only), and first names through the sender role.
type CRM interface {
	Catalog(ctx context.Context) (catalog.Catalog, error)
	Recipients(ctx context.Context, q audience.Query) ([]crm.Consented, error)
}

type Names interface {
	FirstNames(ctx context.Context, ids []int64) (map[int64]string, error)
}

// Service is the campaign use cases. All dependencies are explicit (main wires them).
type Service struct {
	writing  sync.Map // campaign id → its messages are being written (one at a time)
	Store    *Store
	Briefs   *brief.Store
	Audience audience.Service
	CRM      CRM
	Names    Names
	Planner  planner.Planner
	Budget   func(ctx context.Context) error // nil: no budget (tests, replay)
	// OnApproved runs in the approval's transaction after the recipients are frozen: sending
	// enqueues every delivery there and starts (D27). nil: the campaign stays approved.
	OnApproved func(ctx context.Context, tx pgx.Tx, campaignID int64) error
	TenantName string
	Location   *time.Location
	Clock      func() time.Time
	Log        *slog.Logger
}

// genTimeout bounds one generation. It is detached from the request: a closed tab does not lose
// the messages; they are stored and the next read shows them.
const genTimeout = 2 * time.Minute

// Details is a campaign with its message versions; Problems are the latest version's.
type Details struct {
	Campaign Campaign   `json:"campaign"`
	Versions []Revision `json:"versions"`
	Problems []Problem  `json:"problems"`
	Specs    []Spec     `json:"specs"`
}

// Create returns the brief's campaign, creating it from the brief's ready audience (D19).
func (s *Service) Create(ctx context.Context, briefID int64) (Details, error) {
	ready, plan, err := s.readyAudience(ctx, briefID)
	if err != nil {
		return Details{}, err
	}
	c, err := s.Store.Create(ctx, briefID, plan.ID, ready.Audience.Rule, ready.Audience.Hash, s.Clock())
	if err != nil {
		return Details{}, err
	}
	return s.view(ctx, c)
}

// readyAudience is the brief's latest plan, which must be a ready audience.
func (s *Service) readyAudience(ctx context.Context, briefID int64) (planning.Ready, brief.PlanRecord, error) {
	plan, err := s.Briefs.LatestPlan(ctx, briefID)
	if err != nil {
		return planning.Ready{}, brief.PlanRecord{}, err
	}
	o, err := planning.UnmarshalOutcome(plan.Result)
	if err != nil {
		return planning.Ready{}, brief.PlanRecord{}, err
	}
	ready, ok := o.(planning.Ready)
	if !ok {
		return planning.Ready{}, brief.PlanRecord{}, ErrNotReady
	}
	return ready, plan, nil
}

// Get returns a campaign.
func (s *Service) Get(ctx context.Context, id int64) (Details, error) {
	c, err := s.Store.Get(ctx, id)
	if err != nil {
		return Details{}, err
	}
	return s.view(ctx, c)
}

// ForBrief returns a brief's campaign.
func (s *Service) ForBrief(ctx context.Context, briefID int64) (Details, error) {
	c, err := s.Store.ForBrief(ctx, briefID)
	if err != nil {
		return Details{}, err
	}
	return s.view(ctx, c)
}

func (s *Service) view(ctx context.Context, c Campaign) (Details, error) {
	vs, err := s.Store.Versions(ctx, c.ID)
	if err != nil {
		return Details{}, err
	}
	problems := []Problem{}
	if len(vs) > 0 {
		problems = Check(vs[len(vs)-1].Message)
	}
	return Details{Campaign: c, Versions: vs, Problems: problems, Specs: Specs}, nil
}

// Stream is how a generation reports while it runs: the text as the model writes it, and a reset
// when the first draft is sent back to the model with its problems.
type Stream struct {
	Text  func(delta string)
	Retry func(problems []string)
}

// Generate has the AI write the messages, streaming them, checks them (D14: code decides), sends
// them back once if a placeholder is unknown or a text is too long, and stores the result as the
// next version.
func (s *Service) Generate(ctx context.Context, id int64, out Stream) (d Details, err error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), genTimeout)
	defer cancel()
	ctx, span := observe.Start(ctx, observe.OpGenerate, attribute.Int64("campaign_id", id))
	defer func() { observe.End(span, err) }()
	c, err := s.Store.Get(ctx, id)
	if err != nil {
		return Details{}, err
	}
	if c.Status != Draft {
		return Details{}, fmt.Errorf("%w: an approved campaign's messages are frozen", ErrBadTransition)
	}
	// One writing per campaign at a time: a refresh or a second tab does not pay for a second one.
	if _, busy := s.writing.LoadOrStore(id, true); busy {
		return Details{}, ErrWriting
	}
	defer s.writing.Delete(id)
	ready, _, err := s.readyAudience(ctx, c.BriefID)
	if err != nil {
		return Details{}, err
	}
	b, err := s.Briefs.Get(ctx, c.BriefID)
	if err != nil {
		return Details{}, err
	}
	cat, err := s.CRM.Catalog(ctx)
	if err != nil {
		return Details{}, err
	}
	if s.Budget != nil {
		if err := s.Budget(ctx); err != nil {
			return Details{}, err
		}
	}
	in := planner.Input{Brief: b.Text, Catalog: cat, TenantName: s.TenantName, Now: s.Clock(), Location: s.Location,
		Audience: audienceWords(ready.Audience), Notes: ready.Feedback.Content, Problems: []string{}}
	var answer planner.Answer[planner.Message]
	for attempt := 1; attempt <= 2; attempt++ {
		answer, err = s.Planner.Message(ctx, in, out.Text)
		if err != nil {
			var unusable *planner.UnusableError
			if !errors.As(err, &unusable) || attempt == 2 {
				return Details{}, err
			}
			in.Problems = []string{unusable.Reason}
		} else if in.Problems = fixable(forChannels(Check(fromPlanner(answer.Value).Normalized()), ready.Audience.Channels)); len(in.Problems) == 0 || attempt == 2 {
			break
		}
		s.Log.Warn("message sent back", "campaign", id, "problems", in.Problems)
		out.Retry(in.Problems)
	}
	v := Revision{Source: FromAI, Message: fromPlanner(answer.Value).Normalized(), Model: answer.Model, CreatedAt: s.Clock()}
	if _, err := s.Store.AddVersion(ctx, id, c.MessageVersion, v, answer.Raw); err != nil {
		return Details{}, err
	}
	return s.Get(ctx, id)
}

// fixable: the problems worth one more try by the AI, as sentences for it.
func fixable(ps []Problem) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.Message)
	}
	return out
}

func fromPlanner(m planner.Message) Message {
	return Message{SMS: m.SMS, EmailSubject: m.EmailSubject, EmailBody: m.EmailBody}
}

func audienceWords(a audience.Audience) []string {
	words := slices.Clone(a.Conditions)
	if len(words) == 0 {
		words = []string{"every contact"}
	}
	ch := "SMS and email"
	if len(a.Channels) == 1 {
		ch = strings.ToUpper(string(a.Channels[0])) + " only"
	}
	return append(words, "channels: "+ch)
}

// Edit stores the marketer's version of the messages. Too-long texts are allowed and become
// warnings to accept at approval (D28); an empty text or an unknown placeholder is refused.
func (s *Service) Edit(ctx context.Context, id int64, expected int, m Message) (Details, error) {
	m = m.Normalized()
	for _, p := range Check(m) {
		if p.Kind != "too_long" { // too long can be saved and edited further; it blocks approval
			return Details{}, &InvalidError{Problems: Check(m)}
		}
	}
	v := Revision{Source: FromHuman, Message: m, Model: "human", CreatedAt: s.Clock()}
	if _, err := s.Store.AddVersion(ctx, id, expected, v, ""); err != nil {
		return Details{}, err
	}
	return s.Get(ctx, id)
}

// InvalidError: the messages cannot be saved as they are.
type InvalidError struct{ Problems []Problem }

func (e *InvalidError) Error() string {
	msgs := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		msgs[i] = p.Message
	}
	return strings.Join(msgs, "; ")
}

// Warning is something the marketer must explicitly accept before approval (D22, D28).
type Warning struct {
	ID   string `json:"id" doc:"stable for the same situation; sent back in acknowledged"`
	Text string `json:"text"`
}

// Review is what approval would freeze, counted now (D19), and what must be accepted first.
type Review struct {
	MessageVersion  int       `json:"message_version"`
	Planned         int64     `json:"planned" doc:"matching people when the audience was planned"`
	Matching        int64     `json:"matching" doc:"matching people now"`
	SMSRecipients   int       `json:"sms_recipients"`
	EmailRecipients int       `json:"email_recipients"`
	ShortenedNames  int       `json:"shortened_names" doc:"SMS recipients whose name is shortened to fit one SMS (D28)"`
	Warnings        []Warning `json:"warnings"`

	recipients []Recipient
}

// Review counts the audience again and lists what approval needs accepted.
func (s *Service) Review(ctx context.Context, id int64) (Review, error) {
	c, err := s.Store.Get(ctx, id)
	if err != nil {
		return Review{}, err
	}
	if c.MessageVersion == 0 {
		return Review{}, ErrNoMessage
	}
	vs, err := s.Store.Versions(ctx, id)
	if err != nil {
		return Review{}, err
	}
	msg := vs[len(vs)-1].Message
	ready, _, err := s.readyAudience(ctx, c.BriefID)
	if err != nil {
		return Review{}, err
	}
	// One SMS, one email, nothing unknown: edit first (D28). Only the channels the audience uses:
	// an email-only campaign is not held back by its unsent SMS (evaluation 4).
	if ps := forChannels(Check(msg), ready.Audience.Channels); len(ps) > 0 {
		return Review{}, &InvalidError{Problems: ps}
	}
	cat, err := s.CRM.Catalog(ctx)
	if err != nil {
		return Review{}, err
	}
	res, err := pipeline.Run(c.Rule, pipeline.Env{Now: s.Clock(), Location: s.Location, Catalog: cat})
	if err != nil {
		return Review{}, err
	}
	matches, err := s.CRM.Recipients(ctx, compile.Recipients(res.Rule, s.Clock(), s.Location))
	if err != nil {
		return Review{}, err
	}
	r := Review{MessageVersion: c.MessageVersion, Planned: ready.Audience.Counts.Total, Matching: int64(len(matches)),
		Warnings: []Warning{}}
	targets := func(ch rule.Channel) bool {
		return len(res.Rule.Channels) == 0 || slices.Contains(res.Rule.Channels, ch)
	}
	smsIDs := []int64{}
	for _, m := range matches {
		if m.SMS && targets(rule.SMS) {
			r.recipients = append(r.recipients, Recipient{m.ID, string(rule.SMS)})
			smsIDs = append(smsIDs, m.ID)
		}
		if m.Email && targets(rule.Email) {
			r.recipients = append(r.recipients, Recipient{m.ID, string(rule.Email)})
			r.EmailRecipients++
		}
	}
	r.SMSRecipients = len(smsIDs)

	warn := func(id, format string, a ...any) {
		r.Warnings = append(r.Warnings, Warning{id, fmt.Sprintf(format, a...)})
	}
	if len(res.Rule.Conditions) == 0 {
		warn("everyone", "No filter: goes to everyone with consent.")
	}
	for _, u := range ready.Feedback.Unmapped {
		warn("unmapped:"+u.Phrase, "Not applied: “%s”, so the audience is wider than the brief.", u.Phrase)
	}
	if ready.Audience.Minors > 0 {
		warn("minors", "%d recipients are under 18.", ready.Audience.Minors)
	}
	if r.Matching != r.Planned {
		warn(fmt.Sprintf("changed:%d", r.Matching), "Audience changed since planning: %d → %d.", r.Planned, r.Matching)
	}
	if len(smsIDs) > 0 {
		names, err := s.Names.FirstNames(ctx, smsIDs)
		if err != nil {
			return Review{}, err
		}
		for _, cid := range smsIDs {
			if _, shortened := Personalize(msg.SMS, SMSName(names[cid]), SMSSpec); shortened {
				r.ShortenedNames++
			}
		}
		// Shortened names are counted, not a warning to accept: shortening is the rule for every SMS
		// (D28) and changes nothing the marketer must decide (owner, 6 Dec; D00).
	}
	return r, nil
}

// Approve freezes the latest message version and the recipients counted now (D17, D19), only if
// the marketer accepted every warning of this review.
func (s *Service) Approve(ctx context.Context, id int64, version int, acknowledged []string) (d Details, err error) {
	ctx, span := observe.Start(ctx, observe.OpApprove, attribute.Int64("campaign_id", id), attribute.Int("version", version))
	defer func() { observe.End(span, err) }()
	// The same approval again (a double click, a retried request) is an answer, not an error.
	if a, err := s.Store.ApprovalOf(ctx, id); err == nil && a.MessageVersion == version {
		return s.Get(ctx, id)
	}
	r, err := s.Review(ctx, id)
	if err != nil {
		return Details{}, err
	}
	if version != r.MessageVersion {
		return Details{}, ErrStaleVersion
	}
	for _, w := range r.Warnings {
		if !slices.Contains(acknowledged, w.ID) {
			return Details{}, fmt.Errorf("%w: %s", ErrUnacknowledged, w.Text)
		}
	}
	texts := make([]string, len(r.Warnings))
	for i, w := range r.Warnings {
		texts[i] = w.Text
	}
	// The approval funnel on its trace: matching now → recipients per channel.
	span.SetAttributes(attribute.Int64("matching", r.Matching), attribute.Int("sms_recipients", r.SMSRecipients),
		attribute.Int("email_recipients", r.EmailRecipients), attribute.StringSlice("acknowledged", texts))
	a := Approval{MessageVersion: version, Acknowledged: texts, SMSRecipients: r.SMSRecipients,
		EmailRecipients: r.EmailRecipients, ApprovedAt: s.Clock(), TraceID: observe.TraceID(ctx)}
	if err := s.Store.Approve(ctx, id, a, r.recipients, s.OnApproved); err != nil {
		// Two approvals at once: the other one won. Same version: it is done, answer as done.
		if prev, perr := s.Store.ApprovalOf(ctx, id); errors.Is(err, ErrBadTransition) && perr == nil && prev.MessageVersion == version {
			return s.Get(ctx, id)
		}
		return Details{}, err
	}
	s.Log.Info("approved", "campaign", id, "version", version, "sms", r.SMSRecipients, "email", r.EmailRecipients)
	return s.Get(ctx, id)
}

// IsBudget reports whether err is the AI budget being used up (D25).
func IsBudget(err error) bool {
	var over *budget.ExceededError
	return errors.As(err, &over)
}

// forChannels keeps the problems of the texts the audience's channels send (no channels: both).
func forChannels(ps []Problem, channels []rule.Channel) []Problem {
	if len(channels) == 0 {
		return ps
	}
	uses := map[string]bool{}
	for _, c := range channels {
		uses[string(c)] = true
	}
	out := []Problem{}
	for _, p := range ps {
		if (p.Field == "sms" && uses["sms"]) || (p.Field != "sms" && uses["email"]) {
			out = append(out, p)
		}
	}
	return out
}
