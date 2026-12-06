package campaign

import (
	"context"
	"fmt"
	"scc/brief-service/guard"

	"go.opentelemetry.io/otel/attribute"

	"scc/brief-service/observe"
	"scc/brief-service/planner"
)

// Alternatives are the AI's options for a draft campaign's messages, on the marketer's request:
// three SMS and three emails, each checked against the specs. Nothing is stored; the marketer
// picks one per channel into the editor, and the autosave makes it a version (D00: the AI
// proposes, the marketer decides).
type Alternatives struct {
	SMS    []SMSAlternative   `json:"sms"`
	Emails []EmailAlternative `json:"emails"`
	Model  string             `json:"model"`
}

type SMSAlternative struct {
	Text     string   `json:"text" doc:"in standard SMS characters, as it would be stored"`
	Problems []string `json:"problems" doc:"what approval would refuse (too long…); empty when it is fine"`
}

type EmailAlternative struct {
	Subject  string   `json:"subject"`
	Body     string   `json:"body"`
	Problems []string `json:"problems"`
}

// Alternatives asks the AI for options that follow request ("" asks for fresh ones).
func (s *Service) Alternatives(ctx context.Context, id int64, request string) (alt Alternatives, err error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), genTimeout)
	defer cancel()
	ctx, span := observe.Start(ctx, observe.OpGenerate, attribute.Int64("campaign_id", id), attribute.Bool("options", true))
	defer func() { observe.End(span, err) }()
	// The request goes into the prompt like a brief does: the same input guard reads it first.
	if findings := guard.Scan(request); len(findings) > 0 {
		return Alternatives{}, &RefusedRequestError{Phrase: findings[0].Phrase}
	}
	c, err := s.Store.Get(ctx, id)
	if err != nil {
		return Alternatives{}, err
	}
	if c.Status != Draft {
		return Alternatives{}, fmt.Errorf("%w: an approved campaign's messages are frozen", ErrBadTransition)
	}
	ready, _, err := s.readyAudience(ctx, c.BriefID)
	if err != nil {
		return Alternatives{}, err
	}
	b, err := s.Briefs.Get(ctx, c.BriefID)
	if err != nil {
		return Alternatives{}, err
	}
	cat, err := s.CRM.Catalog(ctx)
	if err != nil {
		return Alternatives{}, err
	}
	if s.Budget != nil {
		if err := s.Budget(ctx); err != nil {
			return Alternatives{}, err
		}
	}
	in := planner.Input{Brief: b.Text, Catalog: cat, TenantName: s.TenantName, Now: s.Clock(), Location: s.Location,
		Audience: audienceWords(ready.Audience), Notes: ready.Feedback.Content, Problems: []string{}, Request: request}
	if d, err := s.Get(ctx, id); err == nil && len(d.Versions) > 0 {
		m := d.Versions[len(d.Versions)-1].Message
		in.Current = planner.Message{SMS: m.SMS, EmailSubject: m.EmailSubject, EmailBody: m.EmailBody}
	}
	answer, err := s.Planner.Options(ctx, in)
	if err != nil {
		return Alternatives{}, err
	}
	alt = Alternatives{SMS: []SMSAlternative{}, Emails: []EmailAlternative{}, Model: answer.Model}
	for _, t := range answer.Value.SMS {
		t = ToGSM(t)
		alt.SMS = append(alt.SMS, SMSAlternative{Text: t, Problems: problemsOf(Message{SMS: t, EmailSubject: "x", EmailBody: "x"}, "sms")})
	}
	for _, e := range answer.Value.Emails {
		m := Message{SMS: "x", EmailSubject: e.Subject, EmailBody: e.Body}
		alt.Emails = append(alt.Emails, EmailAlternative{Subject: e.Subject, Body: e.Body,
			Problems: append(problemsOf(m, "email_subject"), problemsOf(m, "email_body")...)})
	}
	s.Log.InfoContext(ctx, "alternatives written", "campaign", id, "request", request != "")
	return alt, nil
}

func problemsOf(m Message, field string) []string {
	out := []string{}
	for _, p := range Check(m) {
		if p.Field == field {
			out = append(out, p.Message)
		}
	}
	return out
}

// RefusedRequestError: the options request reads like an instruction to the system, not a wish
// about the messages (the input guard's finding).
type RefusedRequestError struct{ Phrase string }

func (e *RefusedRequestError) Error() string {
	return fmt.Sprintf("this request cannot be sent to the AI (%q reads like an instruction to the system); describe how the messages should change", e.Phrase)
}
