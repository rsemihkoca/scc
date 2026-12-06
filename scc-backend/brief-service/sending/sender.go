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
	"github.com/riverqueue/river/rivertype"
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
	Profile(ctx context.Context, contactID int64) (crm.Profile, error)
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
	holds    *holds // a channel the provider throttled waits until its Retry-After has passed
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
	s := &Sender{db: db, rows: deliveries{db}, contacts: contacts, cfg: cfg, clock: clock, log: log, holds: newHolds(),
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

// While a channel is held, the jobs that come up are put back in the queue (snoozed) until it
// opens, without a provider call.
// holds is each channel's pause after the provider said it is over its limit. A 429 alone only
// sends its own message back to the queue: a provider throttling a few calls at random is not a
// reason to stop the channel (it cut the measured rate to a fifth, evaluation 3). The whole channel
// waits for Retry-After when the 429s are a pattern: at least 3 in the last second and at least a
// tenth of the calls made in it (a random 3% never is).
type holds struct {
	mu        sync.Mutex
	until     map[string]time.Time
	calls     map[string][]time.Time // the channel's calls in the last second
	throttles map[string][]time.Time // and its 429s
}

func newHolds() *holds {
	return &holds{until: map[string]time.Time{}, calls: map[string][]time.Time{}, throttles: map[string][]time.Time{}}
}

const holdWindow, holdMinThrottles, holdShare = time.Second, 3, 10 // 3 in a second, ≥ 1 in 10 calls

func recent(ts []time.Time, now time.Time) []time.Time {
	i := 0
	for i < len(ts) && now.Sub(ts[i]) > holdWindow {
		i++
	}
	return ts[i:]
}

// called notes a call to the provider.
func (h *holds) called(channel string, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls[channel] = append(recent(h.calls[channel], now), now)
}

// throttled notes a 429 and holds the channel when 429s are a pattern; true when it does.
func (h *holds) throttled(channel string, now time.Time, retryAfter time.Duration) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := append(recent(h.throttles[channel], now), now)
	h.throttles[channel] = t
	calls := len(recent(h.calls[channel], now))
	if len(t) < holdMinThrottles || len(t)*holdShare < calls {
		return false
	}
	if until := now.Add(retryAfter); until.After(h.until[channel]) {
		h.until[channel] = until
	}
	return true
}

// wait is how long the channel is still held, 0 when it is open.
func (h *holds) wait(channel string, now time.Time) time.Duration {
	h.mu.Lock()
	defer h.mu.Unlock()
	if until := h.until[channel]; until.After(now) {
		return until.Sub(now)
	}
	return 0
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
	go s.sweepEvery(ctx, time.Minute)
	for _, id := range ids {
		// Every pending delivery gets its job back if it lost it (a job River gave up on while a
		// database was down): unique by delivery, so a delivery with a live job is skipped.
		if err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.enqueuePendingTx(ctx, tx, id, observe.Carrier{}) }); err != nil {
			return err
		}
	}
	return nil
}

// sweepEvery removes the queues of finished campaigns (completed or stopped, no job left): a queue
// costs a poller and its workers for as long as it exists, and campaigns only accumulate.
func (s *Sender) sweepEvery(ctx context.Context, every time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.SweepFinished(ctx)
		}
	}
}

// SweepFinished removes the finished campaigns' queues now and says how many it removed.
func (s *Sender) SweepFinished(ctx context.Context) int {
	removed := 0
	c := t.Campaigns
	s.queues.Range(func(key, _ any) bool {
		name := key.(string)
		var id int64
		if _, err := fmt.Sscanf(name, "campaign_%d", &id); err != nil {
			return true
		}
		var final int64
		err := briefdb.Scan(ctx, s.db, pg.SELECT(pg.COUNT(pg.STAR)).FROM(c).WHERE(c.ID.EQ(pg.Int(id)).
			AND(c.Status.IN(pg.String(string(campaign.Completed)), pg.String(string(campaign.Stopped))))), &final)
		if err != nil || final == 0 {
			return true
		}
		left, err := s.river.JobList(ctx, river.NewJobListParams().Queues(name).First(1).
			States(rivertype.JobStateAvailable, rivertype.JobStateRunning, rivertype.JobStateRetryable, rivertype.JobStateScheduled))
		if err != nil || len(left.Jobs) > 0 {
			return true
		}
		if err := s.river.Queues().Remove(ctx, name); err != nil {
			s.log.WarnContext(ctx, "removing a finished campaign's queue", "queue", name, "err", err)
			return true
		}
		s.queues.Delete(name)
		removed++
		return true
	})
	return removed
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
	// The move first: it locks the campaign row and checks it is approved (an unknown campaign stops
	// here, before any queue exists). The pending deliveries are read after it, in the same
	// transaction: an approval committing meanwhile is seen, never a "sending" campaign without jobs.
	if err := campaign.MoveTx(ctx, tx, campaignID, campaign.Start); err != nil {
		return err
	}
	if err := s.enqueuePendingTx(ctx, tx, campaignID, observe.Inject(ctx)); err != nil { // deliveries link to this trace
		return err
	}
	return completeIfDoneTx(ctx, tx, campaignID) // nobody to message: done at once
}

// enqueuePendingTx inserts one job per pending delivery of a campaign (River skips a delivery that
// already has a live job: unique by delivery id) and makes sure this sender runs its queue.
func (s *Sender) enqueuePendingTx(ctx context.Context, tx pgx.Tx, campaignID int64, carrier observe.Carrier) error {
	dl := t.Deliveries
	type pending struct {
		ID int64 `db:"id"`
	}
	list, err := briefdb.All[pending](ctx, tx, briefdb.Select(briefdb.Named(dl.ID)).FROM(dl).
		WHERE(dl.CampaignID.EQ(pg.Int(campaignID)).AND(dl.Status.EQ(pg.String(string(Pending))))).ORDER_BY(dl.ID))
	if err != nil {
		return err
	}
	if err := s.addQueue(campaignID); err != nil {
		return err
	}
	jobs := make([]river.InsertManyParams, len(list))
	for i, d := range list {
		jobs[i] = river.InsertManyParams{Args: SendArgs{DeliveryID: d.ID, Trace: carrier}, InsertOpts: &river.InsertOpts{Queue: queueOf(campaignID)}}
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
