package sending

import (
	"context"
	"errors"
	"fmt"
	"go.opentelemetry.io/otel/attribute"
	"net/mail"
	"regexp"
	"strings"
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
//   - provider says 429              → the channel holds for Retry-After (every send to it is put back
//     in the queue until then); this one after MaxSnoozes: failed
//   - provider refused (4xx)         → failed
//   - provider error, timeout, down  → retried with backoff; after MaxAttempts: failed
//   - our own database or the CRM down → wait (snooze), not counted as an attempt: the delivery
//     is not given up because of us, and the sender re-enqueues a lost job on start and resume
func (w *worker) Work(ctx context.Context, job *river.Job[SendArgs]) (err error) {
	ctx, span := observe.StartLinked(ctx, observe.OpDeliver, job.Args.Trace, // its own trace, linked to the approval's
		attribute.Int64("delivery_id", job.Args.DeliveryID), attribute.Int("attempt", job.Attempt))
	defer func() { observe.End(span, err) }()
	d, err := w.s.rows.load(ctx, job.Args.DeliveryID)
	if errors.Is(err, errNoDelivery) {
		return river.JobCancel(err)
	}
	if err != nil {
		return w.wait(ctx, err)
	}
	ctx = observe.WithBrief(ctx, d.BriefUID)
	span.SetAttributes(attribute.Int64("campaign_id", d.CampaignID), attribute.String("channel", d.Channel))
	if d.Status != Pending {
		return nil
	}

	// The waits come first (a held channel, the per-channel pace), and only then is everything that
	// decides the send read: the campaign's state, the consent, the person. A pause or a withdrawn
	// consent that happens while this job waits is seen (evaluation 3).
	if held := max(w.s.holds.wait(d.Channel, time.Now()), w.s.outages.wait(d.Channel, time.Now())); held > 0 {
		return river.JobSnooze(held) // the channel is throttled: back in the queue until it opens, no call made
	}
	if err := w.s.limiters[d.Channel].Wait(ctx); err != nil {
		return w.wait(ctx, err)
	}
	if d, err = w.s.rows.load(ctx, d.ID); err != nil {
		return w.wait(ctx, err)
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
		return w.wait(ctx, err)
	case !who.Consent:
		// No consent now: nothing is posted, ever (a repeated call is a send if the first one never
		// arrived). When an earlier call's answer was lost, the row says it may have gone out before
		// the withdrawal: the truth is not known here (D43).
		reached, err := w.s.rows.mayHaveReached(ctx, d.ID)
		if err != nil {
			return w.wait(ctx, err)
		}
		detail := "no " + d.Channel + " consent at send time"
		if reached {
			detail += "; an earlier call's answer was lost, so it may have been delivered before consent was withdrawn"
		}
		return w.finish(ctx, job, d, SkippedNoConsent, "", detail)
	case !validAddress(d.Channel, who.Address):
		// The address itself stays in the CRM (no personal data in the brief database, D24).
		return w.finish(ctx, job, d, SkippedInvalidAddress, "", map[string]string{
			"sms": "the phone number is not a valid E.164 number", "email": "the email address is not valid"}[d.Channel])
	}

	// The same message never goes to the same person twice, whichever campaign sends it (the case).
	owner, err := w.s.rows.claim(ctx, d, campaign.ContentHash(d.Channel, d.Message))
	if err != nil {
		return w.wait(ctx, err)
	}
	if owner != d.ID {
		// The other campaign's delivery may still be on its way (or fail and give the claim back):
		// wait for it to end before calling this one a duplicate.
		pending, err := w.s.rows.isPending(ctx, owner)
		if err != nil {
			return w.wait(ctx, err)
		}
		if pending {
			return river.JobSnooze(w.s.cfg.PausePoll * 5)
		}
		return w.finish(ctx, job, d, SkippedDuplicate, "", fmt.Sprintf("this person already got the very same message (delivery %d, another campaign)", owner))
	}

	person := campaign.Person{FirstName: who.FirstName, Now: w.s.clock()}
	if d.Channel == "email" && campaign.UsesProfile(d.Message.EmailBody) { // the body's other variables: the person's profile, read now
		p, err := w.s.contacts.Profile(ctx, d.ContactID)
		if err != nil {
			return w.wait(ctx, err)
		}
		person = campaign.Person{FirstName: p.FirstName, LastName: p.LastName, City: p.City, Country: p.Country, BirthDate: p.BirthDate,
			SignupAt: p.SignupAt, LastPurchaseProduct: p.LastPurchaseProduct, LastPurchaseCategory: p.LastPurchaseCategory,
			LastPurchaseAt: p.LastPurchaseAt, LastCartProduct: p.LastCartProduct, Purchases: p.Purchases, SpentMinor: p.SpentMinor, Now: w.s.clock()}
	}
	started := time.Now()
	w.s.holds.called(d.Channel, started)
	w.s.outages.called(d.Channel, started)
	o := w.s.provider.Send(ctx, d.Channel, IdempotencyKey(d.CampaignID, d.ID), render(d, person, who.Address))
	w.s.rows.attempt(context.WithoutCancel(ctx), d.ID, d.Channel, job.Attempt, o, time.Since(started), w.s.clock())
	switch o := o.(type) {
	case Accepted:
		return w.finish(ctx, job, d, Sent, o.ID, "")
	case Throttled:
		// The whole channel waits when 429s are a pattern; after the last wait, sending pauses (D44).
		if w.s.holds.throttled(d.Channel, time.Now(), o.RetryAfter, w.s.cfg.HoldSchedule, w.s.cfg.HoldQuiet) == exhausted {
			go w.s.pauseSaturated(context.WithoutCancel(ctx), d.Channel, "refusing messages (429)")
		}
		n, err := w.s.rows.snooze(ctx, d.ID)
		if err != nil {
			return w.wait(ctx, err)
		}
		if n > w.s.cfg.MaxSnoozes {
			return w.finish(ctx, job, d, Failed, "", fmt.Sprintf("the provider throttled it %d times", n))
		}
		return river.JobSnooze(o.RetryAfter)
	case Rejected:
		return w.finish(ctx, job, d, Failed, "", "the provider refused it: "+o.Detail)
	case Unreachable:
		// Provider errors as a pattern are an outage: the channel waits (1, 5, 10 minutes), then
		// sending pauses, as for 429s (D44); this message waits without spending an attempt.
		if !o.Lost {
			switch w.s.outages.throttled(d.Channel, time.Now(), w.s.cfg.Backoff, w.s.cfg.HoldSchedule, w.s.cfg.HoldQuiet) {
			case held:
				return river.JobSnooze(max(w.s.outages.wait(d.Channel, time.Now()), w.s.cfg.Backoff))
			case exhausted:
				go w.s.pauseSaturated(context.WithoutCancel(ctx), d.Channel, "failing (5xx errors)")
				return river.JobSnooze(w.s.cfg.PausePoll)
			}
		}
		if job.Attempt >= job.MaxAttempts {
			return w.finish(ctx, job, d, Failed, "", fmt.Sprintf("the provider failed %d times: %v", job.Attempt, o.Err))
		}
		return o.Err
	}
	return fmt.Errorf("unknown provider outcome")
}

// wait: something on our side failed (a database, the CRM, a cancelled context). The job tries
// again after a pause without spending one of the delivery's attempts.
func (w *worker) wait(ctx context.Context, err error) error {
	w.s.log.WarnContext(ctx, "delivery waits: our side failed", "err", err)
	return river.JobSnooze(w.s.cfg.Backoff)
}

// finish writes the final status and completes the job in the same transaction (D27). If that
// fails the job waits and runs again; the row is still pending, so nothing is lost or sent twice
// (the provider answers a repeated key with the first result).
func (w *worker) finish(ctx context.Context, job *river.Job[SendArgs], d delivery, status Status, providerID, detail string) error {
	err := pgx.BeginFunc(ctx, w.s.db, func(tx pgx.Tx) error {
		if err := finishTx(ctx, tx, d, status, providerID, detail, w.s.clock()); err != nil {
			return err
		}
		_, err := river.JobCompleteTx[*riverpgxv5.Driver](ctx, tx, job)
		return err
	})
	if err != nil {
		return w.wait(ctx, err)
	}
	observe.Deliveries.WithLabelValues(d.Channel, string(status)).Inc()
	return nil
}

// render is the message as this person receives it: the name filled in, shortened when the SMS or
// subject would not fit otherwise (D28, the rule the marketer accepted at approval).
func render(d delivery, p campaign.Person, to string) Outgoing {
	if d.Channel == "sms" {
		text, _ := campaign.Personalize(d.Message.SMS, campaign.SMSName(p.FirstName), campaign.SMSSpec) // one SMS, standard characters
		return Outgoing{To: to, Text: text}
	}
	subject, _ := campaign.Personalize(d.Message.EmailSubject, p.FirstName, campaign.SubjectSpec)
	return Outgoing{To: to, Subject: subject, Text: campaign.EmailBody(d.Message.EmailBody, p, d.ID)}
}

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// validAddress: an E.164 phone for SMS, a plain email address for email.
func validAddress(channel, to string) bool {
	if channel == "sms" {
		return e164.MatchString(to)
	}
	a, err := mail.ParseAddress(to)
	_, domain, _ := strings.Cut(to, "@")
	return err == nil && a.Address == to && strings.Contains(domain, ".") // as the provider checks it: no "x@example"
}

// IdempotencyKey names one delivery for the provider: the service, the campaign and the delivery.
// The provider's key space is shared with whoever else sends through the same account, so a bare
// row number could collide with another sender's; this one cannot (evaluation 2).
func IdempotencyKey(campaignID, deliveryID int64) string {
	return fmt.Sprintf("scc:c%d:d%d", campaignID, deliveryID)
}
