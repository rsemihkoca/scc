package sending

import (
	"context"
	"errors"
	"log/slog"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/brief-service/briefdb"
	t "scc/brief-service/briefdb/table"
	"scc/brief-service/campaign"
	"scc/brief-service/observe"
)

// Status is where one delivery (one contact on one channel) is. The only list of them.
type Status string

const (
	Pending               Status = "pending"
	Sent                  Status = "sent"
	Failed                Status = "failed"                  // the provider refused it, or kept failing
	SkippedNoConsent      Status = "skipped_no_consent"      // consent withdrawn after approval (D23)
	SkippedInvalidAddress Status = "skipped_invalid_address" // no usable phone / email
	SkippedDuplicate      Status = "skipped_duplicate"       // the same message already went to this person (another campaign)
	Cancelled             Status = "cancelled"               // the campaign was stopped first
)

// delivery is what one send needs from the brief database.
type delivery struct {
	ID         int64
	CampaignID int64
	BriefUID   string // the public id of the brief the campaign was made from: logs and spans carry it
	ContactID  int64
	Channel    string
	Status     Status
	Snoozes    int
	Campaign   campaign.Status
	Message    campaign.Message // the approved version
}

var errNoDelivery = errors.New("delivery not found")

// deliveries is the delivery rows, in the brief database.
type deliveries struct {
	db *pgxpool.Pool
}

func (d deliveries) load(ctx context.Context, id int64) (delivery, error) {
	var x delivery
	dl, c, a, m, b := t.Deliveries, t.Campaigns, t.Approvals, t.MessageVersions, t.Briefs
	stmt := pg.SELECT(dl.ID, dl.CampaignID, b.UID, dl.ContactID, dl.Channel, dl.Status, dl.Snoozes, c.Status, m.Sms, m.EmailSubject, m.EmailBody).
		FROM(dl.
			INNER_JOIN(c, c.ID.EQ(dl.CampaignID)).
			INNER_JOIN(b, b.ID.EQ(c.BriefID)).
			INNER_JOIN(a, a.CampaignID.EQ(c.ID)).
			INNER_JOIN(m, m.CampaignID.EQ(c.ID).AND(m.Version.EQ(a.MessageVersion)))).
		WHERE(dl.ID.EQ(pg.Int(id)))
	err := briefdb.Scan(ctx, d.db, stmt, &x.ID, &x.CampaignID, &x.BriefUID, &x.ContactID, &x.Channel, &x.Status, &x.Snoozes, &x.Campaign,
		&x.Message.SMS, &x.Message.EmailSubject, &x.Message.EmailBody)
	if errors.Is(err, pgx.ErrNoRows) {
		return delivery{}, errNoDelivery
	}
	return x, err
}

// mayHaveReached tells whether an earlier attempt of this delivery may have reached the person: the
// provider accepted it, or its answer was lost (unreachable: the call may have gone through). A
// provider error (5xx) is an answer: not taken, so consent read now decides (evaluation 4).
func (d deliveries) mayHaveReached(ctx context.Context, id int64) (bool, error) {
	a := t.DeliveryAttempts
	var n int64
	err := briefdb.Scan(ctx, d.db, pg.SELECT(pg.COUNT(pg.STAR)).FROM(a).
		WHERE(a.DeliveryID.EQ(pg.Int(id)).AND(a.Outcome.IN(pg.String("accepted"), pg.String("unreachable")))), &n)
	return n > 0, err
}

// finishTx gives a pending delivery its final status (only once: a delivery already final is left
// as it is) and completes the campaign if it was its last pending one.
//
// One exception to "only once": a message the provider accepted is recorded as sent even if the
// campaign was stopped while it was on its way (its row was cancelled meanwhile). The row says
// what really happened: it went out.
func finishTx(ctx context.Context, tx pgx.Tx, d delivery, status Status, providerID, detail string, now time.Time) error {
	if err := lockCampaignTx(ctx, tx, d.CampaignID); err != nil {
		return err
	}
	from := []Status{Pending}
	if status == Sent {
		from = append(from, Cancelled)
	}
	dl := t.Deliveries
	if _, err := briefdb.Exec(ctx, tx, dl.UPDATE(dl.Status, dl.ProviderID, dl.Detail, dl.UpdatedAt).
		SET(pg.String(string(status)), pg.String(providerID), pg.String(detail), pg.TimestampzT(now.UTC())).
		WHERE(dl.ID.EQ(pg.Int(d.ID)).AND(dl.Status.IN(statusList(from)...)))); err != nil {
		return err
	}
	if status != Sent { // not sent: its claim goes, unless an earlier call may have reached the person
		mc, a := t.MessageClaims, t.DeliveryAttempts
		reached := pg.SELECT(a.ID).FROM(a).WHERE(a.DeliveryID.EQ(pg.Int(d.ID)).AND(a.Outcome.IN(pg.String("accepted"), pg.String("unreachable"))))
		if _, err := briefdb.Exec(ctx, tx, mc.DELETE().WHERE(mc.DeliveryID.EQ(pg.Int(d.ID)).AND(pg.NOT(pg.EXISTS(reached))))); err != nil {
			return err
		}
	}
	return completeIfDoneTx(ctx, tx, d.CampaignID)
}

// claim takes (person, channel, message text) for this delivery before its send. It answers the
// delivery that holds it: this one (the send goes on; a retry finds its own claim) or another
// campaign's, which already sent or is sending the very same message to this person.
func (d deliveries) claim(ctx context.Context, x delivery, contentHash string) (int64, error) {
	mc := t.MessageClaims
	if _, err := briefdb.Exec(ctx, d.db, mc.INSERT(mc.ContactID, mc.Channel, mc.ContentHash, mc.DeliveryID).
		VALUES(x.ContactID, x.Channel, contentHash, x.ID).ON_CONFLICT(mc.ContactID, mc.Channel, mc.ContentHash).DO_NOTHING()); err != nil {
		return 0, err
	}
	var owner int64
	err := briefdb.Scan(ctx, d.db, pg.SELECT(mc.DeliveryID).FROM(mc).WHERE(mc.ContactID.EQ(pg.Int(x.ContactID)).
		AND(mc.Channel.EQ(pg.String(x.Channel))).AND(mc.ContentHash.EQ(pg.String(contentHash)))), &owner)
	return owner, err
}

// lockCampaignTx serialises the end of a campaign's deliveries: without it, the last two finishing
// at the same moment each still see the other pending, and the campaign never completes.
func lockCampaignTx(ctx context.Context, tx pgx.Tx, campaignID int64) error {
	_, err := briefdb.Exec(ctx, tx, pg.SELECT(t.Campaigns.ID).FROM(t.Campaigns).WHERE(t.Campaigns.ID.EQ(pg.Int(campaignID))).FOR(pg.UPDATE()))
	return err
}

// completeIfDoneTx moves a sending campaign to completed when no delivery is pending. The caller
// holds the campaign's row lock (lockCampaignTx) or is the only writer.
func completeIfDoneTx(ctx context.Context, tx pgx.Tx, campaignID int64) error {
	m, c, dl := campaign.Moves[campaign.Complete], t.Campaigns, t.Deliveries
	from := make([]pg.Expression, len(m.From))
	for i, st := range m.From {
		from[i] = pg.String(string(st))
	}
	pending := pg.SELECT(dl.ID).FROM(dl).WHERE(dl.CampaignID.EQ(pg.Int(campaignID)).AND(dl.Status.EQ(pg.String(string(Pending)))))
	_, err := briefdb.Exec(ctx, tx, c.UPDATE(c.Status).SET(pg.String(string(m.To))).
		WHERE(c.ID.EQ(pg.Int(campaignID)).AND(c.Status.IN(from...)).AND(pg.NOT(pg.EXISTS(pending)))))
	return err
}

// snooze counts one more "retry later" from the provider and returns the count.
func (d deliveries) snooze(ctx context.Context, id int64) (int, error) {
	var n int
	dl := t.Deliveries
	err := briefdb.Scan(ctx, d.db, dl.UPDATE(dl.Snoozes, dl.UpdatedAt).SET(dl.Snoozes.ADD(pg.Int(1)), pg.NOW()).
		WHERE(dl.ID.EQ(pg.Int(id))).RETURNING(dl.Snoozes), &n)
	return n, err
}

func statusList(ss []Status) []pg.Expression {
	out := make([]pg.Expression, len(ss))
	for i, st := range ss {
		out[i] = pg.String(string(st))
	}
	return out
}

// ChannelCounts is how many deliveries of one channel are in each status.
type ChannelCounts struct {
	Pending               int `json:"pending"`
	Sent                  int `json:"sent"`
	Failed                int `json:"failed"`
	SkippedNoConsent      int `json:"skipped_no_consent"`
	SkippedInvalidAddress int `json:"skipped_invalid_address"`
	SkippedDuplicate      int `json:"skipped_duplicate"`
	Cancelled             int `json:"cancelled"`
}

func (c *ChannelCounts) add(s Status, n int) {
	switch s {
	case Pending:
		c.Pending += n
	case Sent:
		c.Sent += n
	case Failed:
		c.Failed += n
	case SkippedNoConsent:
		c.SkippedNoConsent += n
	case SkippedInvalidAddress:
		c.SkippedInvalidAddress += n
	case SkippedDuplicate:
		c.SkippedDuplicate += n
	case Cancelled:
		c.Cancelled += n
	}
}

// Progress is a campaign's sending, counted now.
type Progress struct {
	CampaignID int64           `json:"campaign_id"`
	Status     campaign.Status `json:"status" enum:"draft,approved,sending,paused,completed,stopped"`
	SMS        ChannelCounts   `json:"sms"`
	Email      ChannelCounts   `json:"email"`
	Holds      []ChannelHold   `json:"holds" doc:"channels the provider is holding now (over its limit); empty when none"`
	StartsAt   string          `json:"starts_at" doc:"when a scheduled start will happen (RFC 3339); empty when none"`
	// Why sending paused by itself (the provider stayed saturated after every wait); empty otherwise.
	PausedBecause string `json:"paused_because"`
}

// ChannelHold: the provider said this channel is over its limit; nothing is sent to it until then.
type ChannelHold struct {
	Channel string    `json:"channel" enum:"sms,email"`
	Until   time.Time `json:"until"`
	Wait    int       `json:"wait" doc:"which wait of the schedule this is (1-based)"`
	Of      int       `json:"of" doc:"how many waits before sending pauses by itself"`
}

func (d deliveries) progress(ctx context.Context, campaignID int64) (Progress, error) {
	p := Progress{CampaignID: campaignID}
	if err := briefdb.Scan(ctx, d.db, pg.SELECT(t.Campaigns.Status).FROM(t.Campaigns).WHERE(t.Campaigns.ID.EQ(pg.Int(campaignID))), &p.Status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Progress{}, campaign.ErrNotFound
		}
		return Progress{}, err
	}
	dl := t.Deliveries
	sql, args := pg.SELECT(dl.Channel, dl.Status, pg.COUNT(pg.STAR)).FROM(dl).
		WHERE(dl.CampaignID.EQ(pg.Int(campaignID))).GROUP_BY(dl.Channel, dl.Status).Sql()
	rows, err := d.db.Query(ctx, sql, args...)
	if err != nil {
		return Progress{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var channel string
		var status Status
		var n int
		if err := rows.Scan(&channel, &status, &n); err != nil {
			return Progress{}, err
		}
		if channel == "sms" {
			p.SMS.add(status, n)
		} else {
			p.Email.add(status, n)
		}
	}
	return p, rows.Err()
}

// attempt keeps one provider call for good (delivery_attempts; River's job rows are deleted after
// their retention). A failure to write it is logged: the send goes on (its result is in the row).
func (d deliveries) attempt(ctx context.Context, id int64, channel string, n int, o Outcome, took time.Duration, now time.Time) {
	kind, detail := "provider_error", ""
	switch o := o.(type) {
	case Accepted:
		kind, detail = "accepted", o.ID
	case Throttled:
		kind, detail = "throttled", "retry after "+o.RetryAfter.String()
	case Rejected:
		kind, detail = "rejected", o.Detail
	case Unreachable:
		detail = o.Err.Error()
		if o.Lost {
			kind = "unreachable" // the answer was lost: it may have been delivered
		}
	}
	observe.ProviderCalls.WithLabelValues(channel, kind).Observe(took.Seconds())
	a := t.DeliveryAttempts
	if _, err := briefdb.Exec(ctx, d.db, a.INSERT(a.DeliveryID, a.Attempt, a.Outcome, a.Detail, a.DurationMs, a.At, a.TraceID).
		VALUES(id, n, kind, detail, took.Milliseconds(), now.UTC(), observe.TraceID(ctx))); err != nil {
		slog.WarnContext(ctx, "writing a provider call to the audit failed", "delivery_id", id, "outcome", kind, "err", err)
	}
}

// isPending tells whether a delivery has not ended yet.
func (d deliveries) isPending(ctx context.Context, id int64) (bool, error) {
	dl := t.Deliveries
	var n int64
	err := briefdb.Scan(ctx, d.db, pg.SELECT(pg.COUNT(pg.STAR)).FROM(dl).WHERE(dl.ID.EQ(pg.Int(id)).AND(dl.Status.EQ(pg.String(string(Pending))))), &n)
	return n > 0, err
}
