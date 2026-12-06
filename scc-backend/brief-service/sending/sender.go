// Package sending messages a campaign's frozen recipients (D17) through the SMS/email provider.
//
// Every delivery row is one River job (D27): River queues, retries, snoozes and rescues; what River
// cannot guarantee is ours and lives here:
//   - never twice: UNIQUE(campaign, contact, channel) on the rows, the delivery id as the provider's
//     idempotency key, the row marked sent and the job completed in one transaction, and a job whose
//     row is already final does nothing;
//   - at most RatePerSecond messages per channel, for all campaigns together (one limiter per channel,
//     one sender process);
//   - consent and address read again right before each send (D23), fail closed.
//
// One River queue per campaign: pausing a campaign pauses its queue (River stops fetching its jobs),
// so a paused campaign costs nothing while it waits.
package sending

import (
	"context"
	"errors"
	"fmt"
	pg "github.com/go-jet/jet/v2/postgres"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"log/slog"
	"net/http"
	"scc/brief-service/briefdb"
	t "scc/brief-service/briefdb/table"
	"scc/brief-service/observe"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"golang.org/x/time/rate"

	"scc/brief-service/campaign"
	"scc/brief-service/crm"
)

// Config is how the sender behaves; Default is what the service uses.
type Config struct {
	SMSProviderURL     string
	EmailProviderURL   string
	RatePerSecond      int           // per channel, all campaigns together (case: 100)
	RequestTimeout     time.Duration // one provider call; past it the answer counts as lost
	MaxAttempts        int           // provider errors and timeouts before a delivery fails
	Backoff            time.Duration // first retry delay; doubles per attempt
	MaxBackoff         time.Duration
	MaxSnoozes         int           // 429s before a delivery fails
	PausePoll          time.Duration // a job of a paused campaign that was already fetched waits this long
	WorkersPerCampaign int
	JobTimeout         time.Duration
	RescueAfter        time.Duration // a job "running" this long (its worker died) is run again
}

var Default = Config{RatePerSecond: 100, RequestTimeout: 5 * time.Second, MaxAttempts: 8, Backoff: time.Second,
	MaxBackoff: time.Minute, MaxSnoozes: 20, PausePoll: time.Second, WorkersPerCampaign: 20,
	JobTimeout: 30 * time.Second, RescueAfter: 2 * time.Minute}

// Contacts reads a contact's name, address and consent right before a send (crm.Contacts).
type Contacts interface {
	Reach(ctx context.Context, contactID int64, channel string) (crm.Reachable, error)
	People(ctx context.Context, ids []int64) (map[int64]crm.Person, error)
	Search(ctx context.Context, q string, limit int) ([]int64, error)
}

// Sender runs the sending of every campaign.
type Sender struct {
	db       *pgxpool.Pool
	rows     deliveries
	river    *river.Client[pgx.Tx]
	contacts Contacts
	provider Providers
	limiters map[string]*rate.Limiter
	cfg      Config
	clock    func() time.Time
	log      *slog.Logger
	queues   sync.Map // queue name -> added to this client
}

// Migrate creates or updates River's tables. It needs the database owner (the app role cannot change
// the schema); main runs it once at startup.
func Migrate(ctx context.Context, owner *pgxpool.Pool) error {
	m, err := rivermigrate.New(riverpgxv5.New(owner), nil)
	if err != nil {
		return err
	}
	_, err = m.Migrate(ctx, rivermigrate.DirectionUp, nil)
	return err
}

// New builds a sender on the brief database. Start runs it.
func New(db *pgxpool.Pool, contacts Contacts, cfg Config, clock func() time.Time, log *slog.Logger) (*Sender, error) {
	s := &Sender{db: db, rows: deliveries{db}, contacts: contacts, cfg: cfg, clock: clock, log: log,
		provider: Providers{SMS: cfg.SMSProviderURL, Email: cfg.EmailProviderURL,
			HTTP: &http.Client{Timeout: cfg.RequestTimeout, Transport: otelhttp.NewTransport(http.DefaultTransport)}}, // traceparent to the provider
		limiters: map[string]*rate.Limiter{"sms": pace(cfg.RatePerSecond), "email": pace(cfg.RatePerSecond)}}
	workers := river.NewWorkers()
	if err := river.AddWorkerSafely(workers, &worker{s: s}); err != nil {
		return nil, err
	}
	client, err := river.NewClient(riverpgxv5.New(db), &river.Config{
		Queues:               map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 1}}, // campaigns get their own
		Workers:              workers,
		MaxAttempts:          cfg.MaxAttempts,
		JobTimeout:           cfg.JobTimeout,
		RescueStuckJobsAfter: cfg.RescueAfter,
		// Finished jobs stay for inspection (River UI, debugging), then River's cleaner deletes them;
		// every provider call is kept for good in delivery_attempts.
		CompletedJobRetentionPeriod: 30 * 24 * time.Hour,
		CancelledJobRetentionPeriod: 30 * 24 * time.Hour,
		DiscardedJobRetentionPeriod: 90 * 24 * time.Hour,
		FetchCooldown:               20 * time.Millisecond,
		FetchPollInterval:           200 * time.Millisecond,
		Logger:                      log,
	})
	if err != nil {
		return nil, err
	}
	s.river = client
	return s, nil
}

// pace is one channel's limiter: evenly spaced sends, no burst, 5% under the cap. The cap is what the
// provider counts, after the network: sends exactly at the cap arrive bunched by a few
// milliseconds and a one-second window then holds 101 (the rate test measured it).
func pace(perSecond int) *rate.Limiter {
	return rate.NewLimiter(rate.Limit(float64(perSecond)*0.95), 1)
}

func queueOf(campaignID int64) string { return fmt.Sprintf("campaign_%d", campaignID) }

// addQueue adds a campaign's queue to this client once.
func (s *Sender) addQueue(campaignID int64) error {
	name := queueOf(campaignID)
	if _, done := s.queues.LoadOrStore(name, true); done {
		return nil
	}
	err := s.river.Queues().Add(name, river.QueueConfig{MaxWorkers: s.cfg.WorkersPerCampaign})
	if err != nil {
		s.queues.Delete(name) // the next call tries again
	}
	return err
}

// Start runs the sender, with the queues of every campaign still sending or paused: a restarted
// sender continues where it left off (paused queues stay paused: River keeps that in the database).
func (s *Sender) Start(ctx context.Context) error {
	if err := s.river.Start(ctx); err != nil {
		return err
	}
	c := t.Campaigns
	sql, args := pg.SELECT(c.ID).FROM(c).WHERE(c.Status.IN(pg.String(string(campaign.Sending)), pg.String(string(campaign.Paused)))).Sql()
	rows, _ := s.db.Query(ctx, sql, args...)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	for _, id := range ids {
		// Every pending delivery gets its job back if it lost it (a job River gave up on while a
		// database was down): unique by delivery, so a delivery with a live job is skipped.
		if err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.enqueuePendingTx(ctx, tx, id, observe.Carrier{}) }); err != nil {
			return err
		}
	}
	return nil
}

// Stop lets running sends finish, then stops.
func (s *Sender) Stop(ctx context.Context) error { return s.river.Stop(ctx) }

// Kill stops at once, cancelling running sends (they are retried by the next sender).
func (s *Sender) Kill(ctx context.Context) error { return s.river.StopAndCancel(ctx) }

// EnqueueTx is the approval hook (campaign.Service.OnApproved): in the approval's transaction, one
// job per frozen delivery, then the campaign starts sending. A rollback leaves no job behind.
func (s *Sender) EnqueueTx(ctx context.Context, tx pgx.Tx, campaignID int64) (err error) {
	ctx, span := observe.Start(ctx, observe.OpEnqueue, attribute.Int64("campaign_id", campaignID))
	defer func() { observe.End(span, err) }()
	if err := s.enqueuePendingTx(ctx, tx, campaignID, observe.Inject(ctx)); err != nil { // deliveries link to this trace
		return err
	}
	if err := campaign.MoveTx(ctx, tx, campaignID, campaign.Start); err != nil {
		return err
	}
	return completeIfDoneTx(ctx, tx, campaignID) // nobody to message: done at once
}

// enqueuePendingTx inserts one job per pending delivery of a campaign (River skips a delivery that
// already has a live job: unique by delivery id) and makes sure this sender runs its queue.
func (s *Sender) enqueuePendingTx(ctx context.Context, tx pgx.Tx, campaignID int64, carrier observe.Carrier) error {
	dl := t.Deliveries
	type pending struct {
		ID      int64 `db:"id"`
		Retries int   `db:"retries"`
	}
	list, err := briefdb.All[pending](ctx, tx, briefdb.Select(briefdb.Named(dl.ID, dl.Retries)).FROM(dl).
		WHERE(dl.CampaignID.EQ(pg.Int(campaignID)).AND(dl.Status.EQ(pg.String(string(Pending))))).ORDER_BY(dl.ID))
	if err != nil {
		return err
	}
	if err := s.addQueue(campaignID); err != nil {
		return err
	}
	jobs := make([]river.InsertManyParams, len(list))
	for i, d := range list {
		// unique by (delivery, retry): a delivery with a live job is skipped; a retried one gets a new job
		jobs[i] = river.InsertManyParams{Args: SendArgs{DeliveryID: d.ID, Retry: d.Retries, Trace: carrier}, InsertOpts: &river.InsertOpts{Queue: queueOf(campaignID)}}
	}
	if len(jobs) == 0 {
		return nil
	}
	_, err = s.river.InsertManyTx(ctx, tx, jobs)
	return err
}

// Launch starts an approved campaign's sending: one job per frozen delivery (approval only freezes;
// the marketer starts the send from the sending page).
func (s *Sender) Launch(ctx context.Context, campaignID int64) (Progress, error) {
	if err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.EnqueueTx(ctx, tx, campaignID) }); err != nil {
		return Progress{}, err
	}
	return s.Progress(ctx, campaignID)
}

// Retry sends failed deliveries again: the given ones, or every failed one when none is given. Each
// goes back to pending with a new job (its retry counted); a completed campaign is sending again.
// Never twice: a delivery the provider had accepted after all answers with its first result
// (the delivery id is the provider's idempotency key).
func (s *Sender) Retry(ctx context.Context, campaignID int64, deliveryIDs []int64) (Progress, error) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		c := t.Campaigns
		var status string
		if err := briefdb.Scan(ctx, tx, pg.SELECT(c.Status).FROM(c).WHERE(c.ID.EQ(pg.Int(campaignID))).FOR(pg.UPDATE()), &status); err != nil {
			return err
		}
		switch campaign.Status(status) {
		case campaign.Completed:
			if err := campaign.MoveTx(ctx, tx, campaignID, campaign.Reopen); err != nil {
				return err
			}
		case campaign.Sending, campaign.Paused:
		default:
			return fmt.Errorf("%w: a %s campaign has nothing to retry", campaign.ErrBadTransition, status)
		}
		dl := t.Deliveries
		which := dl.CampaignID.EQ(pg.Int(campaignID)).AND(dl.Status.EQ(pg.String(string(Failed))))
		if len(deliveryIDs) > 0 {
			which = which.AND(briefdb.AnyID(dl.ID, deliveryIDs))
		}
		if _, err := briefdb.Exec(ctx, tx, dl.UPDATE(dl.Status, dl.Detail, dl.Retries, dl.UpdatedAt).
			SET(pg.String(string(Pending)), pg.String(""), dl.Retries.ADD(pg.Int(1)), pg.TimestampzT(s.clock().UTC())).WHERE(which)); err != nil {
			return err
		}
		return s.enqueuePendingTx(ctx, tx, campaignID, observe.Inject(ctx))
	})
	if err != nil {
		return Progress{}, err
	}
	return s.Progress(ctx, campaignID)
}

// Pause: no new send starts; sends already running finish.
func (s *Sender) Pause(ctx context.Context, campaignID int64) (Progress, error) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { // the status and the queue change together
		if err := campaign.MoveTx(ctx, tx, campaignID, campaign.Pause); err != nil {
			return err
		}
		return s.river.QueuePauseTx(ctx, tx, queueOf(campaignID), nil)
	})
	if err != nil {
		return Progress{}, err
	}
	return s.Progress(ctx, campaignID)
}

// Resume: sending continues where it stopped.
func (s *Sender) Resume(ctx context.Context, campaignID int64) (Progress, error) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { // the status and the queue change together
		if err := campaign.MoveTx(ctx, tx, campaignID, campaign.Resume); err != nil {
			return err
		}
		if err := s.enqueuePendingTx(ctx, tx, campaignID, observe.Carrier{}); err != nil { // a lost job comes back
			return err
		}
		if err := s.river.QueueResumeTx(ctx, tx, queueOf(campaignID), nil); err != nil {
			return err
		}
		return completeIfDoneTx(ctx, tx, campaignID) // everything may have finished while it was paused
	})
	if err != nil {
		return Progress{}, err
	}
	return s.Progress(ctx, campaignID)
}

// StopCampaign stops for good: every pending delivery is cancelled. Its jobs still run once, find
// their row final and do nothing.
func (s *Sender) StopCampaign(ctx context.Context, campaignID int64) (Progress, error) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := campaign.MoveTx(ctx, tx, campaignID, campaign.Stop); err != nil {
			return err
		}
		dl := t.Deliveries
		if _, err := briefdb.Exec(ctx, tx, dl.UPDATE(dl.Status, dl.Detail, dl.UpdatedAt).
			SET(pg.String(string(Cancelled)), pg.String("the campaign was stopped"), pg.TimestampzT(s.clock().UTC())).
			WHERE(dl.CampaignID.EQ(pg.Int(campaignID)).AND(dl.Status.EQ(pg.String(string(Pending)))))); err != nil {
			return err
		}
		return s.river.QueueResumeTx(ctx, tx, queueOf(campaignID), nil) // its jobs drain as no-ops
	})
	if err != nil {
		return Progress{}, err
	}
	return s.Progress(ctx, campaignID)
}

// Progress counts a campaign's deliveries per channel and status.
func (s *Sender) Progress(ctx context.Context, campaignID int64) (Progress, error) {
	return s.rows.progress(ctx, campaignID)
}

// errStopped: the campaign was stopped while this job waited.
var errStopped = errors.New("the campaign was stopped")
