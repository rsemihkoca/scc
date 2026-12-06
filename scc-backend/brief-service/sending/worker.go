package sending

import (
	"context"
	"errors"
	"fmt"
	"go.opentelemetry.io/otel/attribute"
	"net/mail"
	"regexp"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"scc/brief-service/campaign"
	"scc/brief-service/crm"
	"scc/brief-service/observe"
)

// SendArgs is one River job: one delivery row. Unique by delivery: the same delivery is never
// queued twice while its job exists (the row's status is the lasting guarantee).
type SendArgs struct {
	DeliveryID int64           `json:"delivery_id" river:"unique"`
	Trace      observe.Carrier `json:"trace"` // the approval's trace, continued by the delivery (not part of uniqueness)
}

func (SendArgs) Kind() string { return "send" }

func (SendArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

type worker struct {
	river.WorkerDefaults[SendArgs]
	s *Sender
}

// NextRetry: Backoff, doubling per attempt, at most MaxBackoff.
func (w *worker) NextRetry(job *river.Job[SendArgs]) time.Time {
	d := w.s.cfg.Backoff << min(job.Attempt-1, 20)
	return w.s.clock().Add(min(d, w.s.cfg.MaxBackoff))
}

// Work sends one delivery. Every way it can end is written here (D14):
//   - row already final              → nothing (a retried or duplicate job: never twice)
//   - campaign paused                → wait (snooze), not counted as an attempt
//   - campaign stopped               → cancelled
//   - no consent now (D23)           → skipped_no_consent, never sent
//   - no usable address              → skipped_invalid_address
//   - provider accepted              → sent, in one transaction with the job's completion
//   - provider says 429              → wait Retry-After (snooze); after MaxSnoozes: failed
//   - provider refused (4xx)         → failed
//   - provider error, timeout, down  → retried with backoff; after MaxAttempts: failed
func (w *worker) Work(ctx context.Context, job *river.Job[SendArgs]) (err error) {
	ctx = observe.Continue(ctx, job.Args.Trace)
	ctx, span := observe.Start(ctx, observe.OpDeliver, attribute.Int64("delivery_id", job.Args.DeliveryID), attribute.Int("attempt", job.Attempt))
	defer func() { observe.End(span, err) }()
	d, err := w.s.rows.load(ctx, job.Args.DeliveryID)
	if errors.Is(err, errNoDelivery) {
		return river.JobCancel(err)
	}
	if err != nil {
		return err
	}
	if d.Status != Pending {
		return nil
	}
	switch d.Campaign {
	case campaign.Paused:
		return river.JobSnooze(w.s.cfg.PausePoll)
	case campaign.Stopped:
		return w.finish(ctx, job, d, Cancelled, "", errStopped.Error())
	case campaign.Sending:
	default:
		return fmt.Errorf("campaign %d is %s, not sending", d.CampaignID, d.Campaign)
	}

	who, err := w.s.contacts.Reach(ctx, d.ContactID, d.Channel)
	switch {
	case errors.Is(err, crm.ErrUnknownContact):
		return w.finish(ctx, job, d, SkippedNoConsent, "", "the contact is no longer in the CRM")
	case err != nil:
		return err
	case !who.Consent:
		return w.finish(ctx, job, d, SkippedNoConsent, "", "no "+d.Channel+" consent at send time")
	case !validAddress(d.Channel, who.Address):
		return w.finish(ctx, job, d, SkippedInvalidAddress, "", fmt.Sprintf("%q is not a usable %s address", who.Address, d.Channel))
	}

	if err := w.s.limiters[d.Channel].Wait(ctx); err != nil {
		return err
	}
	sent := time.Now()
	o := w.s.provider.Send(ctx, d.Channel, strconv.FormatInt(d.ID, 10), render(d, who))
	span.SetAttributes(attribute.Int64("campaign_id", d.CampaignID), attribute.String("channel", d.Channel))
	w.s.rows.attempt(ctx, d.ID, d.Channel, job.Attempt, o, time.Since(sent), w.s.clock())
	switch o := o.(type) {
	case Accepted:
		return w.finish(ctx, job, d, Sent, o.ID, "")
	case Throttled:
		n, err := w.s.rows.snooze(ctx, d.ID)
		if err != nil {
			return err
		}
		if n > w.s.cfg.MaxSnoozes {
			return w.finish(ctx, job, d, Failed, "", fmt.Sprintf("the provider throttled it %d times", n))
		}
		return river.JobSnooze(o.RetryAfter)
	case Rejected:
		return w.finish(ctx, job, d, Failed, "", "the provider refused it: "+o.Detail)
	case Unreachable:
		if job.Attempt >= job.MaxAttempts {
			return w.finish(ctx, job, d, Failed, "", fmt.Sprintf("the provider failed %d times: %v", job.Attempt, o.Err))
		}
		return o.Err
	}
	return fmt.Errorf("unknown provider outcome")
}

// finish writes the final status and completes the job in the same transaction (D27).
func (w *worker) finish(ctx context.Context, job *river.Job[SendArgs], d delivery, s Status, providerID, detail string) error {
	err := pgx.BeginFunc(ctx, w.s.db, func(tx pgx.Tx) error {
		if err := finishTx(ctx, tx, d, s, providerID, detail, w.s.clock()); err != nil {
			return err
		}
		_, err := river.JobCompleteTx[*riverpgxv5.Driver](ctx, tx, job)
		return err
	})
	if err == nil {
		observe.Deliveries.WithLabelValues(d.Channel, string(s)).Inc()
	}
	return err
}

// render is the message as this person receives it: the name filled in, shortened when the SMS or
// subject would not fit otherwise (D28, the rule the marketer accepted at approval).
func render(d delivery, who crm.Reachable) Outgoing {
	if d.Channel == "sms" {
		text, _, _ := campaign.Personalize(d.Message.SMS, campaign.ToGSM(who.FirstName), 160) // one SMS, standard characters
		return Outgoing{To: who.Address, Text: text}
	}
	subject, _, _ := campaign.Personalize(d.Message.EmailSubject, who.FirstName, 80)
	return Outgoing{To: who.Address, Subject: subject, Text: campaign.Fill(d.Message.EmailBody, who.FirstName)}
}

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// validAddress: an E.164 phone for SMS, a plain email address for email.
func validAddress(channel, to string) bool {
	if channel == "sms" {
		return e164.MatchString(to)
	}
	a, err := mail.ParseAddress(to)
	return err == nil && a.Address == to
}
