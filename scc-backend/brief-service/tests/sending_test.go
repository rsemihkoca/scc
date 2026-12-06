package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/stretchr/testify/require"

	"scc/brief-service/campaign"
	"scc/brief-service/crm"
	"scc/brief-service/sending"
	"scc/brief-service/tests/testdb"
)

// Sending (D27), scenario by scenario, against real PostgreSQL (a fresh brief database with River's
// tables, a fresh CRM database) and the mock provider (TEST_PROVIDER_URL), reset per test. The
// provider counts what it delivered per idempotency key and per second: "never twice" and
// "≤100/s per channel" are measured where they matter, at the provider.

// ---- environment -------------------------------------------------------------------------

type providerConfig struct {
	FailRate     float64       `json:"fail_rate"`
	ThrottleRate float64       `json:"throttle_rate"`
	TimeoutRate  float64       `json:"timeout_rate"`
	RateLimit    int           `json:"rate_limit"`
	RetryAfter   time.Duration `json:"retry_after"`
	MaxLatency   time.Duration `json:"max_latency"`
	TimeoutDelay time.Duration `json:"timeout_delay"`
	Seed         uint64        `json:"seed"`
}

// reliable: no faults, no provider-side rate limit (so the sender's own pacing is what is measured).
var reliable = providerConfig{MaxLatency: 5 * time.Millisecond, TimeoutDelay: time.Second, RetryAfter: time.Second, Seed: 1}

type providerStats struct {
	DeliveredPerKey map[string]int `json:"delivered_per_key"`
	MaxPerKey       int            `json:"max_per_key"`
	PeakPerSecond   map[string]int `json:"peak_per_second"`
	Totals          struct {
		Requests, Accepted, Duplicates, Throttled, Failed, Rejected int
		TimedOut                                                    int `json:"timed_out"`
	} `json:"totals"`
}

type sendEnv struct {
	t         *testing.T
	brief     *pgxpool.Pool
	crm       *pgxpool.Pool
	providers []string // the SMS provider's and the email provider's base URLs
	cfg       sending.Config
	senders   []*sending.Sender
}

func newSendEnv(t *testing.T, p providerConfig, tune func(*sending.Config)) *sendEnv {
	t.Helper()
	sms, email := os.Getenv("TEST_SMS_PROVIDER_URL"), os.Getenv("TEST_EMAIL_PROVIDER_URL")
	if sms == "" || email == "" {
		t.Fatal("TEST_SMS_PROVIDER_URL and TEST_EMAIL_PROVIDER_URL are not set: run the tests with `make test`")
	}
	ctx := context.Background()
	e := &sendEnv{t: t, brief: testdb.Fresh(t, "brief/schema.sql"), crm: testdb.Fresh(t, "crm/init/01-schema.sql"), providers: []string{sms, email}}
	require.NoError(t, sending.Migrate(ctx, e.brief))
	testdb.Exec(t, e.crm, `INSERT INTO crm.tenant VALUES ('loreal', 'L''Oréal', 'cosmetics', 'TRY')`)
	body, _ := json.Marshal(p)
	for _, url := range e.providers {
		res, err := http.Post(url+"/reset", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		res.Body.Close()
		require.Equal(t, 200, res.StatusCode)
		t.Cleanup(func() { // the providers are shared with the running stack: give them their defaults back
			if r, err := http.Post(url+"/reset", "application/json", bytes.NewReader([]byte(`{}`))); err == nil {
				r.Body.Close()
			}
		})
	}

	e.cfg = sending.Config{SMSProviderURL: sms, EmailProviderURL: email, RatePerSecond: 1000, RequestTimeout: 300 * time.Millisecond, MaxAttempts: 6,
		Backoff: 50 * time.Millisecond, MaxBackoff: 200 * time.Millisecond, MaxSnoozes: 20, PausePoll: 200 * time.Millisecond,
		WorkersPerCampaign: 20, JobTimeout: 2 * time.Second, RescueAfter: 3 * time.Second,
		HoldSchedule: []time.Duration{time.Second, time.Second, time.Second}, HoldQuiet: 2 * time.Second}
	if tune != nil {
		tune(&e.cfg)
	}
	return e
}

// start runs a sender (a new process, as far as the database knows).
func (e *sendEnv) start() *sending.Sender {
	e.t.Helper()
	s, err := sending.New(e.brief, crm.NewContacts(e.crm), e.cfg, time.Now, slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NoError(e.t, err)
	require.NoError(e.t, s.Start(context.Background()))
	e.t.Cleanup(func() { s.Kill(context.Background()) })
	e.senders = append(e.senders, s)
	return s
}

// contact is one CRM contact for a test.
type contact struct {
	phone, email string
	sms, mail    bool // consent granted
}

func good(i int) contact {
	return contact{phone: fmt.Sprintf("+90530%07d", i), email: fmt.Sprintf("c%d@example.com", i), sms: true, mail: true}
}

var nextContact = 1

// campaign stores contacts and an approved campaign whose recipients are frozen, then starts it
// through the sender's hook (EnqueueTx) in one transaction, like the real approval.
func (e *sendEnv) campaign(s *sending.Sender, channels []string, people ...contact) int64 {
	e.t.Helper()
	id := e.approved(channels, people...)
	ctx := context.Background()
	require.NoError(e.t, pgx.BeginFunc(ctx, e.brief, func(tx pgx.Tx) error { return s.EnqueueTx(ctx, tx, id) }))
	return id
}

// approved stores contacts and an approved campaign with its frozen recipients, not started.
func (e *sendEnv) approved(channels []string, people ...contact) int64 {
	e.t.Helper()
	ctx := context.Background()
	campaignID := e.approvedCampaign()
	for _, p := range people {
		id := nextContact
		nextContact++
		_, err := e.crm.Exec(ctx, `INSERT INTO crm.contacts (id, first_name, last_name, email, phone, language, country, city, address, birth_date, gender, signup_at)
			VALUES ($1, $2, 'L', $3, $4, 'tr', 'TR', 'İstanbul', 'x', '1990-01-01', 'female', now())`, id, fmt.Sprintf("Ayşe%d", id), p.email, p.phone)
		require.NoError(e.t, err)
		for _, c := range []struct {
			channel string
			granted bool
		}{{"sms", p.sms}, {"email", p.mail}} {
			status := map[bool]string{true: "granted", false: "denied"}[c.granted]
			_, err := e.crm.Exec(ctx, `INSERT INTO crm.consents VALUES ($1, $2, $3, now())`, id, c.channel, status)
			require.NoError(e.t, err)
		}
		for _, ch := range channels {
			_, err := e.brief.Exec(ctx, `INSERT INTO deliveries (campaign_id, contact_id, channel, status, created_at) VALUES ($1, $2, $3, 'pending', now())`, campaignID, id, ch)
			require.NoError(e.t, err)
		}
	}
	return campaignID
}

// sameAudience is a second approved campaign, of another brief, with the same message and the
// same recipients as campaign src: what two marketers do when they write the same campaign.
func (e *sendEnv) sameAudience(src int64) int64 {
	e.t.Helper()
	id := e.approvedCampaign()
	testdb.Exec(e.t, e.brief, fmt.Sprintf(`INSERT INTO deliveries (campaign_id, contact_id, channel, status, created_at)
		SELECT %d, contact_id, channel, 'pending', now() FROM deliveries WHERE campaign_id = %d`, id, src))
	return id
}

// approvedCampaign stores a brief, its plan and an approved campaign with the test message.
func (e *sendEnv) approvedCampaign() int64 {
	e.t.Helper()
	ctx := context.Background()
	var briefID, planID, campaignID int64
	require.NoError(e.t, e.brief.QueryRow(ctx, `INSERT INTO briefs (text, version, status, created_at) VALUES ('t', 1, 'audience_ready', now()) RETURNING id`).Scan(&briefID))
	require.NoError(e.t, e.brief.QueryRow(ctx, `INSERT INTO plans (brief_id, brief_version, reference_at, status, model, prompt_version, raw_output, result, duration_ms, created_at)
		VALUES ($1, 1, now(), 'ready', 'test', 'test', '', '{}', 0, now()) RETURNING id`, briefID).Scan(&planID))
	require.NoError(e.t, e.brief.QueryRow(ctx, `INSERT INTO campaigns (brief_id, plan_id, rule, rule_hash, status, message_version, created_at)
		VALUES ($1, $2, '{}', 'h', 'approved', 1, now()) RETURNING id`, briefID, planID).Scan(&campaignID))
	testdb.Exec(e.t, e.brief, fmt.Sprintf(`
		INSERT INTO message_versions (campaign_id, version, source, sms, email_subject, email_body, model, raw_output, created_at)
		VALUES (%d, 1, 'human', 'Merhaba {{first_name}}, sepetin seni bekliyor.', '{{first_name}}, sepetin', 'Merhaba {{first_name}}', 'human', '', now());
		INSERT INTO approvals VALUES (%d, 1, '[]', 0, 0, now());`, campaignID, campaignID))
	return campaignID
}

func people(n int) []contact {
	out := make([]contact, n)
	for i := range out {
		out[i] = good(nextContact + i + 100000) // unique phones across a test run
	}
	return out
}

// waitFinal waits until the campaign is completed or stopped.
func (e *sendEnv) waitFinal(s *sending.Sender, id int64, within time.Duration) sending.Progress {
	e.t.Helper()
	deadline := time.Now().Add(within)
	for {
		p, err := s.Progress(context.Background(), id)
		require.NoError(e.t, err)
		if p.Status == campaign.Completed || p.Status == campaign.Stopped {
			return p
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("campaign %d still %s after %s: %+v", id, p.Status, within, p)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// stats is what the two providers saw, together (keys are delivery ids: unique across channels).
func (e *sendEnv) stats() providerStats {
	e.t.Helper()
	all := providerStats{DeliveredPerKey: map[string]int{}, PeakPerSecond: map[string]int{}}
	for _, url := range e.providers {
		res, err := http.Get(url + "/stats")
		require.NoError(e.t, err)
		var s providerStats
		require.NoError(e.t, json.NewDecoder(res.Body).Decode(&s))
		res.Body.Close()
		maps.Copy(all.DeliveredPerKey, s.DeliveredPerKey)
		maps.Copy(all.PeakPerSecond, s.PeakPerSecond)
		all.MaxPerKey = max(all.MaxPerKey, s.MaxPerKey)
		all.Totals.Requests += s.Totals.Requests
		all.Totals.Accepted += s.Totals.Accepted
		all.Totals.Duplicates += s.Totals.Duplicates
		all.Totals.Throttled += s.Totals.Throttled
		all.Totals.Failed += s.Totals.Failed
		all.Totals.Rejected += s.Totals.Rejected
		all.Totals.TimedOut += s.Totals.TimedOut
	}
	return all
}

// deliveryIDs of a campaign, by status.
func (e *sendEnv) deliveryIDs(campaignID int64, status sending.Status) []int64 {
	e.t.Helper()
	rows, _ := e.brief.Query(context.Background(), `SELECT id FROM deliveries WHERE campaign_id = $1 AND status = $2 ORDER BY id`, campaignID, status)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	require.NoError(e.t, err)
	return ids
}

func key(campaignID, deliveryID int64) string { return sending.IdempotencyKey(campaignID, deliveryID) }

// ---- scenarios ------------------------------------------------------------------------------

func TestEveryRecipientGetsTheMessageOnce(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	id := e.campaign(s, []string{"sms", "email"}, people(40)...)
	p := e.waitFinal(s, id, 10*time.Second)
	require.Equal(t, campaign.Completed, p.Status)
	require.Equal(t, 40, p.SMS.Sent)
	require.Equal(t, 40, p.Email.Sent)
	st := e.stats()
	require.Equal(t, 1, st.MaxPerKey)
	require.Equal(t, 80, st.Totals.Accepted)
	var withID int
	require.NoError(t, e.brief.QueryRow(context.Background(), `SELECT COUNT(*) FROM deliveries WHERE campaign_id = $1 AND provider_id <> ''`, id).Scan(&withID))
	require.Equal(t, 80, withID, "every sent row keeps the provider's message id")
}

// Provider errors and answers lost after the provider accepted (the caller timed out) are retried
// with the same idempotency key: everything is delivered, nothing twice.
func TestRetriesAndLostAnswersNeverSendTwice(t *testing.T) {
	cfg := reliable
	cfg.FailRate, cfg.TimeoutRate = 0.3, 0.2
	// Half the calls fail: with 6 attempts about one delivery in 64 would rightly end failed. 12
	// attempts make "everything is delivered" the expected outcome (faults are chosen from the key).
	e := newSendEnv(t, cfg, func(c *sending.Config) { c.MaxAttempts = 12 })
	s := e.start()
	id := e.campaign(s, []string{"sms", "email"}, people(40)...)
	p := e.waitFinal(s, id, 20*time.Second)
	require.Equal(t, 40, p.SMS.Sent)
	require.Equal(t, 40, p.Email.Sent)
	st := e.stats()
	require.Equal(t, 1, st.MaxPerKey, "never twice")
	require.Equal(t, 80, st.Totals.Accepted)
	require.Positive(t, st.Totals.Failed, "the provider did fail")
	require.Positive(t, st.Totals.TimedOut, "answers were lost after delivery")
	require.Positive(t, st.Totals.Duplicates, "a retry after a lost answer reused the key and got the first result")
}

// A job for a delivery that is already final does nothing; a second job for the same delivery is
// not even queued while the first one exists (River's unique jobs).
func TestDuplicateJobsNeverSendTwice(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	id := e.campaign(s, []string{"sms"}, people(10)...)
	e.waitFinal(s, id, 10*time.Second)

	insertOnly, err := river.NewClient(riverpgxv5.New(e.brief), &river.Config{})
	require.NoError(t, err)
	ctx := context.Background()
	sent := e.deliveryIDs(id, sending.Sent)
	again, err := insertOnly.Insert(ctx, sending.SendArgs{DeliveryID: sent[0]}, &river.InsertOpts{Queue: fmt.Sprintf("campaign_%d", id)})
	require.NoError(t, err)
	require.True(t, again.UniqueSkippedAsDuplicate, "the delivery's job already exists")

	// Forced duplicates (uniqueness switched off) run, and do nothing.
	forced := make([]river.InsertManyParams, len(sent))
	for i, d := range sent {
		forced[i] = river.InsertManyParams{Args: sending.SendArgs{DeliveryID: d},
			InsertOpts: &river.InsertOpts{Queue: fmt.Sprintf("campaign_%d", id), UniqueOpts: river.UniqueOpts{}}}
	}
	_, err = insertOnly.InsertMany(ctx, forced)
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		var left int
		e.brief.QueryRow(ctx, `SELECT COUNT(*) FROM river_job WHERE state NOT IN ('completed', 'cancelled', 'discarded')`).Scan(&left)
		return left == 0
	}, 5*time.Second, 50*time.Millisecond)
	st := e.stats()
	require.Equal(t, 10, st.Totals.Requests, "the duplicate jobs never called the provider")
	require.Equal(t, 1, st.MaxPerKey)
}

// 429: the sender waits what Retry-After says (River snooze, no attempt spent), then delivers.
func TestThrottledSendsWaitForRetryAfter(t *testing.T) {
	cfg := reliable
	cfg.ThrottleRate, cfg.RetryAfter = 0.4, time.Second
	// 40% throttled is a saturated channel (D44): enough waits here that it never pauses by itself.
	e := newSendEnv(t, cfg, func(c *sending.Config) { c.HoldSchedule = slices.Repeat([]time.Duration{time.Second}, 20) })
	s := e.start()
	began := time.Now()
	id := e.campaign(s, []string{"sms"}, people(20)...)
	p := e.waitFinal(s, id, 15*time.Second)
	require.Equal(t, 20, p.SMS.Sent)
	st := e.stats()
	require.Positive(t, st.Totals.Throttled)
	require.Equal(t, 1, st.MaxPerKey)
	require.GreaterOrEqual(t, time.Since(began), time.Second, "throttled sends waited Retry-After")
}

func TestEndlessThrottlingFailsAfterTheCap(t *testing.T) {
	cfg := reliable
	cfg.ThrottleRate, cfg.RetryAfter = 1, time.Second
	e := newSendEnv(t, cfg, func(c *sending.Config) { c.MaxSnoozes = 2 })
	s := e.start()
	id := e.campaign(s, []string{"sms"}, people(5)...)
	p := e.waitFinal(s, id, 15*time.Second)
	require.Equal(t, campaign.Completed, p.Status, "a failed delivery is final too")
	require.Equal(t, 5, p.SMS.Failed)
	require.Zero(t, e.stats().Totals.Accepted)
}

// ≤100 messages per second per channel, for all campaigns together, measured at the provider.
func TestRateStaysWithinTheLimitAcrossCampaigns(t *testing.T) {
	e := newSendEnv(t, reliable, func(c *sending.Config) { c.RatePerSecond = 100 })
	s := e.start()
	began := time.Now() // before the first job is queued: sending starts at once
	a := e.campaign(s, []string{"sms"}, people(150)...)
	b := e.campaign(s, []string{"sms"}, people(150)...)
	e.waitFinal(s, a, 15*time.Second)
	e.waitFinal(s, b, 15*time.Second)
	st := e.stats()
	require.Equal(t, 300, st.Totals.Accepted)
	require.LessOrEqual(t, st.PeakPerSecond["sms"], 100, "per-second peak at the provider")
	require.Greater(t, st.PeakPerSecond["sms"], 50, "and it actually used the rate")
	require.GreaterOrEqual(t, time.Since(began), 2*time.Second, "300 messages at 100/s take ~3 s")
}

// A 429 holds the whole channel for Retry-After: the other sends wait in the queue instead of each
// meeting its own 429 (sending faster than the provider allows does not turn into a storm of 429s).
func TestA429HoldsTheWholeChannel(t *testing.T) {
	cfg := reliable
	cfg.RateLimit, cfg.RetryAfter = 20, time.Second // the provider takes 20 a second
	e := newSendEnv(t, cfg, func(c *sending.Config) {
		c.RatePerSecond = 1000
		c.HoldSchedule = []time.Duration{time.Second, time.Second, time.Second, time.Second, time.Second, time.Second} // never runs out here
	})
	s := e.start()
	id := e.campaign(s, []string{"sms"}, people(60)...)
	p := e.waitFinal(s, id, 20*time.Second)
	require.Equal(t, 60, p.SMS.Sent)
	st := e.stats()
	t.Logf("requests %d, throttled %d", st.Totals.Requests, st.Totals.Throttled)
	require.Equal(t, 1, st.MaxPerKey)
	// Without the hold each of the 40 sends over the provider's rate meets a 429, and again on every
	// retry. With it, only what is already in flight when the first 429 lands can meet one: at most
	// the campaign's workers (20). Measured: 3 to 12.
	// The hold starts at the third 429 (D44), so the bound is what was in flight plus those few.
	require.LessOrEqual(t, st.Totals.Throttled, e.cfg.WorkersPerCampaign+10, "429s bounded by what was in flight, not one per send")
}

// D23: consent withdrawn after approval is checked right before the send: never sent.
func TestConsentWithdrawnAfterApprovalIsNeverSent(t *testing.T) {
	e := newSendEnv(t, reliable, func(c *sending.Config) { c.RatePerSecond = 1000 })
	ctx := context.Background()
	// Approve while the sender is not running, withdraw consent, then start: the gap is the TOCTOU.
	s, err := sending.New(e.brief, crm.NewContacts(e.crm), e.cfg, time.Now, slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NoError(t, err)
	id := e.campaign(s, []string{"sms", "email"}, people(20)...)
	_, err = e.crm.Exec(ctx, `UPDATE crm.consents SET status = 'denied' WHERE channel = 'sms' AND contact_id IN
		(SELECT contact_id FROM crm.consents WHERE channel = 'sms' ORDER BY contact_id LIMIT 5)`)
	require.NoError(t, err)
	require.NoError(t, s.Start(ctx))
	t.Cleanup(func() { s.Kill(ctx) })
	p := e.waitFinal(s, id, 10*time.Second)
	require.Equal(t, 5, p.SMS.SkippedNoConsent)
	require.Equal(t, 15, p.SMS.Sent)
	require.Equal(t, 20, p.Email.Sent, "the email consent was kept")
	st := e.stats()
	for _, d := range e.deliveryIDs(id, sending.SkippedNoConsent) {
		require.Zero(t, st.DeliveredPerKey[key(id, d)], "delivery %d reached the provider", d)
	}
}

func TestUnusableAddressesAreSkipped(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	bad := []contact{
		{phone: "05301234567", email: "not-an-address", sms: true, mail: true},
		{phone: "+90 530 123", email: "Ayşe <a@example.com>", sms: true, mail: true},
	}
	id := e.campaign(s, []string{"sms", "email"}, append(bad, people(3)...)...)
	p := e.waitFinal(s, id, 10*time.Second)
	require.Equal(t, 2, p.SMS.SkippedInvalidAddress)
	require.Equal(t, 2, p.Email.SkippedInvalidAddress)
	require.Equal(t, 3, p.SMS.Sent)
	require.Equal(t, 6, e.stats().Totals.Accepted)
}

// A 4xx the provider returns (here: an address our check accepts, the provider does not) is final.
// An address the provider would refuse ("a@localhost": no dot in the domain) is caught before the
// call: skipped as a bad address, never sent, never a failure.
func TestAnAddressTheProviderWouldRefuseIsSkipped(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	id := e.campaign(s, []string{"email"}, contact{phone: "+905301111111", email: "a@localhost", sms: true, mail: true})
	p := e.waitFinal(s, id, 10*time.Second)
	require.Equal(t, 1, p.Email.SkippedInvalidAddress)
	require.Equal(t, 0, e.stats().Totals.Requests, "never sent")
}

func TestProviderDownPausesSendingInsteadOfFailingEveryone(t *testing.T) {
	cfg := reliable
	cfg.FailRate = 1 // an outage: every call answers 500
	e := newSendEnv(t, cfg, func(c *sending.Config) {
		c.MaxAttempts = 3
		c.HoldSchedule, c.HoldQuiet = []time.Duration{100 * time.Millisecond, 100 * time.Millisecond}, 10*time.Second
	})
	s := e.start()
	id := e.campaign(s, []string{"sms"}, people(20)...)
	var p sending.Progress
	require.Eventually(t, func() bool {
		var err error
		p, err = s.Progress(context.Background(), id)
		require.NoError(t, err)
		return p.Status == campaign.Paused
	}, 20*time.Second, 100*time.Millisecond, "paused by itself")
	require.Contains(t, p.PausedBecause, "failing")
	require.Less(t, p.SMS.Failed, 20, "the outage does not fail everyone: the rest waits for the marketer")
}

// A provider that fails a few calls at random is retried per message (no hold): a message that
// fails every attempt ends failed.
func TestAMessageThatFailsEveryAttemptEndsFailed(t *testing.T) {
	cfg := reliable
	cfg.FailRate = 1
	e := newSendEnv(t, cfg, func(c *sending.Config) { c.MaxAttempts = 3 })
	s := e.start()
	id := e.campaign(s, []string{"sms"}, people(1)...)
	p := e.waitFinal(s, id, 10*time.Second)
	require.Equal(t, 1, p.SMS.Failed)
}

// Pause: no new send within a moment; resume: the rest goes out, each once.
func TestPauseStopsNewSendsAndResumeContinues(t *testing.T) {
	e := newSendEnv(t, reliable, func(c *sending.Config) { c.RatePerSecond = 100 })
	s := e.start()
	ctx := context.Background()
	id := e.campaign(s, []string{"sms"}, people(300)...)
	time.Sleep(time.Second)
	p, err := s.Pause(ctx, id)
	require.NoError(t, err)
	require.Equal(t, campaign.Paused, p.Status)
	time.Sleep(500 * time.Millisecond) // sends already past their checks finish
	settled := e.stats().Totals.Accepted
	time.Sleep(time.Second)
	require.Equal(t, settled, e.stats().Totals.Accepted, "nothing goes out while paused")
	require.Less(t, settled, 300)

	_, err = s.Resume(ctx, id)
	require.NoError(t, err)
	p = e.waitFinal(s, id, 15*time.Second)
	require.Equal(t, campaign.Completed, p.Status)
	require.Equal(t, 300, p.SMS.Sent)
	require.Equal(t, 1, e.stats().MaxPerKey)
}

// Stop: the rest is cancelled for good; nothing more goes out.
func TestStopCancelsTheRest(t *testing.T) {
	e := newSendEnv(t, reliable, func(c *sending.Config) { c.RatePerSecond = 100 })
	s := e.start()
	ctx := context.Background()
	id := e.campaign(s, []string{"sms"}, people(300)...)
	time.Sleep(time.Second)
	_, err := s.StopCampaign(ctx, id)
	require.NoError(t, err)
	time.Sleep(700 * time.Millisecond)
	p, err := s.Progress(ctx, id)
	require.NoError(t, err)
	require.Equal(t, campaign.Stopped, p.Status)
	require.Positive(t, p.SMS.Cancelled)
	require.Zero(t, p.SMS.Pending)
	require.Equal(t, 300, p.SMS.Sent+p.SMS.Cancelled)
	accepted := e.stats().Totals.Accepted
	require.Equal(t, p.SMS.Sent, accepted, "the provider delivered exactly what is marked sent")
	time.Sleep(500 * time.Millisecond)
	require.Equal(t, accepted, e.stats().Totals.Accepted, "nothing after the stop")
	_, err = s.Resume(ctx, id)
	require.ErrorIs(t, err, campaign.ErrBadTransition, "a stopped campaign stays stopped")
}

// The sender dies mid-batch; a new one continues where it left off, nobody gets it twice.
func TestARestartedSenderContinuesWhereItLeftOff(t *testing.T) {
	e := newSendEnv(t, reliable, func(c *sending.Config) { c.RatePerSecond = 100 })
	first := e.start()
	ctx := context.Background()
	id := e.campaign(first, []string{"sms"}, people(200)...)
	time.Sleep(700 * time.Millisecond)
	require.NoError(t, first.Kill(ctx))
	before := e.stats().Totals.Accepted
	require.Less(t, before, 200)

	second := e.start()
	p := e.waitFinal(second, id, 20*time.Second)
	require.Equal(t, 200, p.SMS.Sent)
	st := e.stats()
	require.Equal(t, 200, st.Totals.Accepted)
	require.Equal(t, 1, st.MaxPerKey)
}

// A delivery whose job River gave up on (our database or the CRM was down through every attempt)
// is not left pending for good: a starting sender gives every pending delivery its job back, and
// a delivery that still has one is not queued twice.
func TestLostJobsComeBackWhenTheSenderStarts(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	ctx := context.Background()
	id := e.campaign(s, []string{"sms"}, people(30)...)
	require.NoError(t, s.Kill(ctx))
	// Lose the jobs of the deliveries not sent yet, as River does when it discards them.
	testdb.Exec(t, e.brief, fmt.Sprintf(`DELETE FROM river_job WHERE (args->>'delivery_id')::bigint IN
		(SELECT id FROM deliveries WHERE campaign_id = %d AND status = 'pending')`, id))

	again := e.start()
	p := e.waitFinal(again, id, 20*time.Second)
	require.Equal(t, 30, p.SMS.Sent)
	require.Equal(t, 1, e.stats().MaxPerKey)
}

// The approval's transaction: a rollback leaves no job and no started campaign.
func TestARolledBackApprovalQueuesNothing(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	ctx := context.Background()
	id := e.campaign(s, []string{"sms"}) // nobody: completed at once
	p, err := s.Progress(ctx, id)
	require.NoError(t, err)
	require.Equal(t, campaign.Completed, p.Status, "a campaign without recipients is done at once")

	other := e.approved([]string{"sms"}, people(5)...)
	tx, err := e.brief.Begin(ctx)
	require.NoError(t, err)
	require.NoError(t, s.EnqueueTx(ctx, tx, other))
	require.NoError(t, tx.Rollback(ctx))
	var jobs int
	require.NoError(t, e.brief.QueryRow(ctx, `SELECT COUNT(*) FROM river_job WHERE queue = $1`, fmt.Sprintf("campaign_%d", other)).Scan(&jobs))
	require.Zero(t, jobs)
	p, err = s.Progress(ctx, other)
	require.NoError(t, err)
	require.Equal(t, campaign.Approved, p.Status)
	require.Equal(t, 5, p.SMS.Pending)
	require.Zero(t, e.stats().Totals.Requests)
}

// The lifecycle table refuses moves from the wrong status.
func TestCampaignMovesFollowTheTable(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	ctx := context.Background()
	id := e.approved([]string{"sms"}, people(1)...)
	_, err := s.Pause(ctx, id)
	require.ErrorIs(t, err, campaign.ErrBadTransition, "an approved campaign that has not started cannot be paused")
	_, err = s.Resume(ctx, id)
	require.ErrorIs(t, err, campaign.ErrBadTransition)
	for e, m := range campaign.Moves {
		require.NotContains(t, m.From, campaign.Completed, "%s: completed is final", e)
		require.NotContains(t, m.From, campaign.Stopped, "%s: stopped is final", e)
	}
}

// A finished campaign's queue is removed (it would keep a poller and its workers forever); one still
// sending keeps it.
func TestAFinishedCampaignsQueueIsRemoved(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	id := e.campaign(s, []string{"sms"}, people(5)...)
	e.waitFinal(s, id, 10*time.Second)
	require.Eventually(t, func() bool { return s.SweepFinished(context.Background()) == 1 }, 5*time.Second, 100*time.Millisecond)
	require.Zero(t, s.SweepFinished(context.Background()), "removed once")
}

// Consent withdrawn after a call whose answer was lost: nothing more is posted (a repeated call
// would be a send if the first never arrived); the row says it may have gone out before (D43).
func TestConsentWithdrawnAfterALostAnswerPostsNothingMore(t *testing.T) {
	cfg := reliable
	cfg.TimeoutRate = 1 // the first answer is lost after the provider accepted
	e := newSendEnv(t, cfg, func(c *sending.Config) { c.MaxAttempts = 3 })
	ctx := context.Background()
	s := e.start()
	id := e.approved([]string{"sms"}, people(1)...)
	require.NoError(t, pgx.BeginFunc(ctx, e.brief, func(tx pgx.Tx) error { return s.EnqueueTx(ctx, tx, id) }))
	require.Eventually(t, func() bool { return e.stats().Totals.Requests >= 1 }, 5*time.Second, 20*time.Millisecond)
	_, err := e.crm.Exec(ctx, `UPDATE crm.consents SET status = 'denied'`)
	require.NoError(t, err)
	p := e.waitFinal(s, id, 15*time.Second)
	require.Equal(t, 1, p.SMS.SkippedNoConsent)
	require.Equal(t, 1, e.stats().Totals.Requests, "no call after the withdrawal")
	var detail string
	require.NoError(t, e.brief.QueryRow(ctx, `SELECT detail FROM deliveries WHERE campaign_id = $1`, id).Scan(&detail))
	require.Contains(t, detail, "may have been delivered")
}

// A provider that throttles a few calls at random does not stop the channel: only those messages
// wait (the hold had cut the rate to ~20/s, evaluation 3). 200 SMS at 95/s with 5% random 429s
// take about as long as without them.
func TestRandom429sDoNotStopTheChannel(t *testing.T) {
	cfg := reliable
	cfg.ThrottleRate = 0.05
	e := newSendEnv(t, cfg, func(c *sending.Config) { c.RatePerSecond = 100 })
	s := e.start()
	began := time.Now()
	id := e.campaign(s, []string{"sms"}, people(200)...)
	p := e.waitFinal(s, id, 20*time.Second)
	require.Equal(t, 200, p.SMS.Sent)
	require.Positive(t, e.stats().Totals.Throttled, "the provider did throttle")
	require.Less(t, time.Since(began), 8*time.Second, "200 at 95/s is ~2.1 s plus the retried ones; a hold per random 429 would take ~10 s or more")
}

// A channel that stays saturated (429s as a pattern) waits, again and again per HoldSchedule; still
// saturated after the last wait, sending pauses by itself and says why, until the marketer resumes.
func TestASaturatedChannelPausesSendingAfterTheLastWait(t *testing.T) {
	cfg := reliable
	cfg.RateLimit = 1 // the provider takes one a second: saturated whatever we do
	e := newSendEnv(t, cfg, func(c *sending.Config) {
		c.RatePerSecond = 1000
		c.HoldSchedule, c.HoldQuiet = []time.Duration{100 * time.Millisecond, 100 * time.Millisecond}, 10*time.Second
	})
	s := e.start()
	id := e.campaign(s, []string{"sms"}, people(200)...)
	var p sending.Progress
	require.Eventually(t, func() bool {
		var err error
		p, err = s.Progress(context.Background(), id)
		require.NoError(t, err)
		return p.Status == campaign.Paused
	}, 20*time.Second, 100*time.Millisecond, "paused by itself")
	require.Contains(t, p.PausedBecause, "kept refusing")
	require.Positive(t, p.SMS.Pending, "the rest waits for the marketer")

	p, err := s.Resume(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, campaign.Sending, p.Status)
	require.Empty(t, p.PausedBecause)
}

// Two marketers, two campaigns, the same message to the same people, sent at the same time: every
// person gets it once per channel (the case: the same message never twice); the other campaign's
// row says why it was skipped.
func TestTheSameMessageFromTwoCampaignsGoesOnce(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	ctx := context.Background()
	a := e.approved([]string{"sms", "email"}, people(30)...)
	b := e.sameAudience(a)
	require.NoError(t, pgx.BeginFunc(ctx, e.brief, func(tx pgx.Tx) error {
		if err := s.EnqueueTx(ctx, tx, a); err != nil {
			return err
		}
		return s.EnqueueTx(ctx, tx, b)
	}))
	pa, pb := e.waitFinal(s, a, 15*time.Second), e.waitFinal(s, b, 15*time.Second)
	require.Equal(t, 30, pa.SMS.Sent+pb.SMS.Sent, "each person once on SMS")
	require.Equal(t, 30, pa.Email.Sent+pb.Email.Sent, "and once by email")
	require.Equal(t, 30, pa.SMS.SkippedDuplicate+pb.SMS.SkippedDuplicate)
	require.Equal(t, 60, e.stats().Totals.Accepted, "the provider got 60 messages, not 120")
}

// A provider error (5xx) is an answer: the message was not taken. Consent withdrawn before the retry
// wins: the delivery is skipped, never sent (evaluation 4 found the retry sending).
func TestConsentWithdrawnAfterAProviderErrorIsSkipped(t *testing.T) {
	cfg := reliable
	cfg.FailRate = 1 // every call answers 500
	e := newSendEnv(t, cfg, func(c *sending.Config) { c.MaxAttempts, c.Backoff = 5, 300*time.Millisecond })
	s := e.start()
	ctx := context.Background()
	id := e.campaign(s, []string{"sms"}, people(1)...)
	require.Eventually(t, func() bool { return e.stats().Totals.Failed >= 1 }, 5*time.Second, 20*time.Millisecond)
	_, err := e.crm.Exec(ctx, `UPDATE crm.consents SET status = 'denied'`)
	require.NoError(t, err)
	p := e.waitFinal(s, id, 15*time.Second)
	require.Equal(t, 1, p.SMS.SkippedNoConsent)
	require.Zero(t, e.stats().Totals.Accepted)
}

// A stopped campaign gives back the claims of messages it never sent: another campaign with the
// same message then reaches those people (evaluation 4 found them skipped as "already got it").
func TestAStoppedCampaignReleasesWhatItDidNotSend(t *testing.T) {
	cfg := reliable
	cfg.FailRate = 1 // the provider answers 500 to everything: claims taken, nothing sent
	e := newSendEnv(t, cfg, func(c *sending.Config) { c.Backoff, c.MaxBackoff = 10*time.Second, 10*time.Second })
	s := e.start()
	ctx := context.Background()
	a := e.approved([]string{"sms"}, people(5)...)
	b := e.sameAudience(a)
	require.NoError(t, pgx.BeginFunc(ctx, e.brief, func(tx pgx.Tx) error { return s.EnqueueTx(ctx, tx, a) }))
	claims := func() (n int) {
		require.NoError(t, e.brief.QueryRow(ctx, `SELECT count(*) FROM message_claims`).Scan(&n))
		return n
	}
	require.Eventually(t, func() bool { return claims() == 5 }, 5*time.Second, 20*time.Millisecond)
	_, err := s.StopCampaign(ctx, a)
	require.NoError(t, err)
	require.Zero(t, claims(), "claims of cancelled, never-sent deliveries are released")

	ok, _ := json.Marshal(reliable) // the provider is back
	for _, url := range e.providers {
		res, err := http.Post(url+"/reset", "application/json", bytes.NewReader(ok))
		require.NoError(t, err)
		res.Body.Close()
	}
	require.NoError(t, pgx.BeginFunc(ctx, e.brief, func(tx pgx.Tx) error { return s.EnqueueTx(ctx, tx, b) }))
	// The 500s a moment ago held the channel (an outage, D44): the other campaign sends after it.
	p := e.waitFinal(s, b, 20*time.Second)
	require.Equal(t, 5, p.SMS.Sent, "the other campaign reaches them")
}

// Scheduled sending (bonus, D46): an approved campaign starts by itself at its time; a cancelled
// schedule starts nothing; a time in the past is refused.
func TestAScheduledCampaignStartsAtItsTime(t *testing.T) {
	e := newSendEnv(t, reliable, nil)
	s := e.start()
	ctx := context.Background()
	id := e.approved([]string{"sms"}, people(3)...)
	_, err := s.Schedule(ctx, id, time.Now().Add(-time.Minute))
	require.ErrorIs(t, err, sending.ErrBadSchedule)

	p, err := s.Schedule(ctx, id, time.Now().Add(time.Second))
	require.NoError(t, err)
	require.Equal(t, campaign.Approved, p.Status)
	require.NotEmpty(t, p.StartsAt)
	p = e.waitFinal(s, id, 15*time.Second)
	require.Equal(t, 3, p.SMS.Sent)
	require.Empty(t, p.StartsAt)

	other := e.approved([]string{"sms"}, people(2)...)
	_, err = s.Schedule(ctx, other, time.Now().Add(500*time.Millisecond))
	require.NoError(t, err)
	p, err = s.Unschedule(ctx, other)
	require.NoError(t, err)
	require.Empty(t, p.StartsAt)
	time.Sleep(1500 * time.Millisecond)
	p, err = s.Progress(ctx, other)
	require.NoError(t, err)
	require.Equal(t, campaign.Approved, p.Status, "a cancelled schedule starts nothing")
}
