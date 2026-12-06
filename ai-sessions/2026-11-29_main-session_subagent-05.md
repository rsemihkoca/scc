# 2026-11-29_main-session_subagent-05

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 08:35

Research, as of December 2026, whether riverqueue/river (Go, Postgres job queue; riverqueue.com, github.com/riverqueue/river, River UI) can take over the SENDING responsibilities of a project, and compare briefly with alternatives. Use official docs and source; cite URLs; mark unverified claims. Do not edit any files.

Project: Go 1.27 + pgx/v5 + Postgres 18, single machine, docker compose. After a human approves a campaign, recipients (contact, channel) are frozen; messages go to a mock SMS/email provider that returns errors, random delays and 429 with Retry-After. Requirements: async queue; at most 100 messages/second PER CHANNEL (sms, email) across all campaigns; retries with backoff, honouring Retry-After; the same person never gets the same message twice; consent re-checked right before each send; campaign pause / resume / stop; continue where it left off after a crash; live dashboard of sent/failed/pending per campaign and a Prometheus metrics endpoint.

Answer concretely, for River OSS (and say what needs River Pro, with price/licence if known):
1. Transactional enqueue (InsertManyTx / InsertTx) in the same transaction as the approval — is it a full outbox replacement? Bulk insert performance for ~10k jobs.
2. Unique jobs (by args / by period / by state) — how to guarantee one job per (campaign, contact, channel); behaviour with retries and after completion.
3. Retries: default policy, custom ClientRetryPolicy, MaxAttempts, JobSnooze(duration) for Retry-After (does snooze consume an attempt?), JobCancel, discarding.
4. Rate limiting: any built-in global/partitioned rate or concurrency limit in OSS vs Pro (e.g. "concurrency limits", "global concurrency", partitioned by args)? Best way to enforce 100/s per channel with OSS (queue per channel + x/time/rate in the worker?).
5. Pause/resume: queue pause/resume API (Client.QueuePause / QueueResume), adding queues at runtime; how to pause ONE campaign (queue per campaign? job args check + snooze? cancelling?) and stop (cancel all its jobs).
6. Crash recovery: rescuer for stuck running jobs, at-least-once semantics, how idempotency must be handled.
7. Observability: River UI (what it shows, how to run in compose, licence), OpenTelemetry/metrics middleware (riverotel?), job list queries for a custom dashboard.
8. Testing: rivertest helpers, running workers in tests against a real Postgres.
9. Maturity: version (1.x?), activity, licence (MPL-2.0?).
10. Code size estimate: what we would NOT write with River vs a hand-written deliveries table + FOR UPDATE SKIP LOCKED worker.
11. Alternatives briefly (one line each, why not): Temporal, Restate, Asynq (Redis), gue/neoq/pgq, Watermill, NATS JetStream.
12. Recommendation with a short Go sketch: enqueue on approval, worker with consent check + limiter + provider call with idempotency key + snooze on 429, pause/stop.
Keep it under ~1000 words plus the sketch.


> tool: Bash — Clone River repo and check version/licence

> result: 1f19003d1b65e32206f18bd73b222d61b1773972 Sat Nov 14 18:56:50 2026 +0200
> ruby/v0.16.1
> java/v0.4.1
> js/v0.3.2
> cmd/river/v0.51.2
> riverdriver/riverdatabasesql/v0.51.2
> ok fetched
> v0.51.2
> v0.51.1
> v0.51.0
> v0.50.0
> v0.49.0
> Mozilla Public License Version 2.0
> ==================================
> from such Contributor, and You become compliant prior to 30 days after
> [371 more lines].github/
> cmd/
> conformance/
> docs/
> internal/
> java/
> js/
> riverdbtest/
> riverdriver/
> riverlog/
> rivermigrate/
> rivershared/
> rivertest/
> rivertype/
> ruby/
> rust/
> .gitignore  169B
> .golangci.yaml  5.2K
> AGENTS.md  9.7K
> CHANGELOG.md  111.8K
> LICEN … [2473 more characters]


> tool: Bash — Inspect changelog and UniqueOpts

> result: 1f19003 2026-11-14 Bump sqlite3 from 2.10.1 to 2.10.2 in /ruby/driver/riverqueue-sequel (#1601)
> edc210f 2026-11-12 [js] Use latest Node.js in CI (#1598)
> 808b084 2026-11-11 [ruby] Bump Nokogiri and rack-test (#1595)
> # Changelog
> 
> All notable changes to this project will be documented in this file.
> 
> The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
> and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
> 
> ## [Unreleased]
> 
> ## [0.51.2] - 2026-11-09
> 
> ### Fixed
> 
> - Accept `sqlite:path` and `sqlite::memory:` in the CLI alongside the existing … [5391 more characters]


> tool: Bash — Read ByState and retry policy

> result: 	// ByState indicates that uniqueness should be enforced across any of the
> 	// states in the given set. Unlike other unique options, ByState gets a
> 	// default when it's not set for user convenience. The default is equivalent
> 	// to:
> 	//
> 	// 	ByState: []rivertype.JobState{rivertype.JobStateAvailable, rivertype.JobStateCompleted, rivertype.JobStatePending, rivertype.JobStateRunning, rivertype.JobStateRetryable, rivertype.JobStateScheduled}
> 	//
> 	// Or more succinctly:
> 	//
> 	// 	ByState: rivertype.UniqueOptsByStateDefault()
> 	//
> 	// With this setting, any jobs of the same kind that have been comple … [4453 more characters]


> tool: Bash — Find snooze/cancel APIs and client queue methods

> result: (eval):1: no matches found: rivercommon/*.go
> client.go:1532:func (c *Client[TTx]) JobCancel(ctx context.Context, jobID int64) (*rivertype.JobRow, error) {
> client.go:1591:func (c *Client[TTx]) JobCancelTx(ctx context.Context, tx TTx, jobID int64) (*rivertype.JobRow, error) {
> client.go:1608:func (c *Client[TTx]) JobDelete(ctx context.Context, id int64) (*rivertype.JobRow, error) {
> client.go:1618:func (c *Client[TTx]) JobDeleteTx(ctx context.Context, tx TTx, id int64) (*rivertype.JobRow, error) {
> client.go:1665:func (c *Client[TTx]) JobRetry(ctx context.Context, id int64) (*rivertype.JobRow, erro … [2471 more characters]


> tool: Bash — Check rescuer, retention, QueueConfig

> result: 2:client.go:121:	CancelledJobRetentionPeriod time.Duration
> 4:client.go:129:	CompletedJobRetentionPeriod time.Duration
> 6:client.go:137:	DiscardedJobRetentionPeriod time.Duration
> 9:client.go:237:	JobTimeout time.Duration
> 14:client.go:397:	RescueStuckJobsAfter time.Duration
> 20:client.go:544:		CancelledJobRetentionPeriod: cmp.Or(c.CancelledJobRetentionPeriod, riversharedmaintenance.CancelledJobRetentionPeriodDefault),
> 21:client.go:545:		CompletedJobRetentionPeriod: cmp.Or(c.CompletedJobRetentionPeriod, riversharedmaintenance.CompletedJobRetentionPeriodDefault),
> 22:client.go:546:		DiscardedJobReten … [3203 more characters]


> tool: Bash — Locate error helpers and defaults

> result: (eval):1: no matches found: --include=*.go
> (eval):1: no matches found: --include=*.go
> 3078-	fetchCtx       context.Context                                                    //nolint:containedctx
> 3079-	producerAdd    func(queueName string, queueConfig QueueConfig) (*producer, error) // add producer to associated client
> 3080-	producerRemove func(ctx context.Context, queueName string) error                  // remove producer from associated client
> 3081-
> 3082-	// Mutex that's acquired when client is starting and stopping and when a
> 3083-	// queue is being added so that we can be sure that a clie … [557 more characters]


> tool: Bash — Locate helpers and defaults (fixed)

> result: ./error.go:21:func JobCancel(err error) error {
> ./error.go:43:func JobSnooze(duration time.Duration) error {
> ./rivertype/execution_error.go:17:func JobCancel(err error) error {
> ./internal/rivercommon/river_common.go:16:	MaxAttemptsDefault = 25
> ./internal/rivercommon/river_common.go:17:	PriorityDefault    = 1
> ./internal/maintenance/queue_cleaner.go:27:	QueueRetentionPeriodDefault = 24 * time.Hour
> ./internal/maintenance/sqlite_notification_cleaner.go:25:	SQLiteNotificationCleanerRetentionPeriodDefault = 5 * time.Minute
> ./client.go:54:	MaxAttemptsDefault       = rivercommon.MaxAttemptsDefault
> ./c … [548 more characters]


> tool: Bash — Read error helpers, JobCancel, QueuePause docs

> result: package river
> 
> import (
> 	"fmt"
> 	"time"
> 
> 	"github.com/riverqueue/river/rivertype"
> )
> 
> // ErrJobCancelledRemotely is a sentinel error indicating that the job was cancelled remotely.
> var ErrJobCancelledRemotely = rivertype.ErrJobCancelledRemotely
> 
> // JobCancelError is the error type returned by JobCancel. It should not be
> // initialized directly, but is returned from the [JobCancel] function and can
> // be used for test assertions.
> type JobCancelError = rivertype.JobCancelError
> 
> // JobCancel wraps err and can be returned from a Worker's Work method to cancel
> // the job at the end of execution. Rega … [4743 more characters]


> tool: Bash — Check bulk ops, concurrency and list filters

> result: 4 matches in 1 files:
> 
> client.go:1708:func (c *Client[TTx]) JobUpdate(ctx context.Context, id int64, params *JobUpd...
> client.go:1719:func (c *Client[TTx]) JobUpdateTx(ctx context.Context, tx TTx, id int64, para...
> client.go:2493:func (c *Client[TTx]) JobDeleteMany(ctx context.Context, params *JobDeleteMan...
> client.go:2512:func (c *Client[TTx]) JobDeleteManyTx(ctx context.Context, tx TTx, params *Jo...


> tool: Bash — Search concurrency and Pro mentions

> result: 16 matches in 1 files:
> 
> job_list_params.go:202:func (p *JobListParams) copy() *JobListParams {
> job_list_params.go:224:func (p *JobListParams) timeField() string {
> job_list_params.go:246:func (p *JobListParams) timeFieldNullable(timeField string) bool {
> job_list_params.go:270:func (p *JobListParams) toDBParams() (*dblist.JobListParams, error) {
> job_list_params.go:396:func (p *JobListParams) After(cursor *JobListCursor) *JobListParams {
> job_list_params.go:410:func (p *JobListParams) First(count int) *JobListParams {
> job_list_params.go:424:func (p *JobListParams) IDs(ids ...int64) *JobListParams  … [938 more characters]


> tool: ToolSearch — {"query": "select:WebFetch,WebSearch"}

> result: 


> tool: WebFetch — List River Pro features (esp. concurrency limits global/partitioned, rate limiting, workflows, sequences), pricing per month/year, licence terms.


> tool: WebFetch — Summarize concurrency limits: GlobalLimit, LocalLimit, Partition ByArgs/ByKind, is it concurrency (in-flight) or rate (per second)? Any rate limiting feature mentioned? Code example config.


> tool: WebFetch — River UI: what it shows, how to run (docker image name, env vars DATABASE_URL, port), licence, latest version.


> tool: WebFetch — List packages (otelriver, datadogriver, etc.), what metrics/traces otelriver emits, licence.

> result: ## River Pro features
> 
> - **Concurrency limits:** Globally limit concurrent jobs, with granular partitioning. The demo shows a limit of "2 running" per customer.
> - **Rate limiting:** The page does not mention rate limiting.
> - **Workflows:** Durable workflows in your own database. Tasks run in parallel, retry on their own, and resume after a crash or deploy. Tasks can wait for a person's approval, a webhook, a deadline, or an earlier step. Workflows are visible and can be retried or canceled in River UI.
> - **Sequences:** "Run sequences of jobs in strict order, each running independently in paral … [914 more characters]

> result: **Type:** These are concurrency limits, which cap in-flight jobs, not rate limits per second. The page describes them as controlling how many jobs can run at once. No per-second rate limiting feature is mentioned.
> 
> **Settings:**
> - **GlobalLimit:** Caps running jobs across all clients sharing the queue's database and schema.
> - **LocalLimit:** Caps running jobs within a single client.
> - **Partition ByArgs:** Applies separate limits per value of selected argument fields, such as a customer ID. Nested keys use dotted paths.
> - **Partition ByKind:** Applies separate limits per job kind.
> 
> With partit … [378 more characters]

> result: **River UI** is a web interface for the River background job queue (Go). It lets you view and manage jobs without querying the database or using the command line. The README describes it as letting users work with jobs "without having to resort to querying the database or the command line."
> 
> **Running it with Docker**
> - Image: `ghcr.io/riverqueue/riverui:latest`
> - Port: 8080
> - Required env var: `DATABASE_URL`
> 
> ```
> docker run -p 8080:8080 --env DATABASE_URL ghcr.io/riverqueue/riverui:latest
> ```
> 
> A River database must already exist, so run River migrations first. Optional settings include `RIVER … [255 more characters]

> result: **Packages** (per the README and directory listing):
> - **datadogriver**: Examples of using otelriver with Datadog.
> - **nilerror**: A River hook that detects a nil struct value wrapped in a non-nil interface.
> - **otelriver**: A package for use with OpenTelemetry.
> - **panictoerror**: Middleware that recovers panics from deeper in the stack and returns them as errors.
> - **versionedjob**: Listed in the directory, but the page doesn't describe it.
> 
> **otelriver metrics and traces:** The page doesn't say what otelriver emits. It gives only a one-line description. The `otelriver` directory or the `doc … [128 more characters]


> tool: Bash — Inspect otelriver metrics and release info

> result: 78:		metric, metricData := requireHistogramCount(t, metrics, "river.job_get_available_duration", 1,
> 100:		metric, metricData := requireHistogramCount(t, metrics, "river.job_get_available_duration", 1,
> 120:		metric, metricData := requireInt64HistogramCount(t, metrics, "river.job_get_available_count", 1,
> 148:		require.Equal(t, "river.insert_many", span.Name)
> 160:		requireSumByAttrs(t, metrics, "river.insert_count", 1,
> 164:		requireSumByAttrs(t, metrics, "river.insert_count", 0,
> 167:		requireSum(t, metrics, "river.insert_many_count", 1, expectedAttrs...)
> 169:			metric, _ := requireGaugeNotEmpty(t … [849 more characters]


> tool: Bash — Check otel metrics, rivertest helpers, InsertManyFast docs

> result: common_test.go  1.4K
> example_require_inserted_test.go  2.3K
> example_require_many_inserted_test.go  3.4K
> main_test.go  173B
> resumable.go  2.4K
> resumable_test.go  5.4K
> rivertest.go  23.8K
> rivertest_test.go  36.3K
> work_unit_wrapper.go  2.4K
> worker.go  10.8K
> worker_test.go  22.1K
> 
> 
> func ResumableStepAfter(opts *river.InsertOpts, stepName string) *river.Inser...
> func ResumableStepAtCursor[TCursor any](opts *river.InsertOpts, stepName stri...
> func mergeResumableMetadata(opts *river.InsertOpts, step string, cursors map[...
> func RequireInserted[TDriver riverdriver.Driver[TTx], TTx any, TArgs river.Jo. … [2925 more characters]


> tool: Bash — List otelriver metric names and test helpers

> result: README.md  1.9K
> example_middleware_test.go  711B
> go.mod  1.9K
> go.sum  6.9K
> middleware.go  17.0K
> middleware_test.go  33.6K
> "river.insert_count"
> "river.insert_many_count"
> "river.insert_many_duration_histogram"
> "river.insert_many_duration"
> "river.insert_many"
> "river.job_get_available_count"
> "river.job_get_available_duration"
> "river.work_count"
> "river.work_duration_histogram"
> "river.work_duration"
> "river.work"
> 14 matches in 1 files:
> 
> river/rivertest/worker.go:49:type Worker[T river.JobArgs, TTx any] struct {
> river/rivertest/worker.go:66:func NewWorker[T river.JobArgs, TTx any](tb testing.TB, drive … [677 more characters]


> tool: Bash — Read JobDeleteMany, insert result, go version

> result: }
> 
> // JobDeleteManyResult is the result of a job list operation. It contains a list of
> // jobs and a cursor for fetching the next page of results.
> type JobDeleteManyResult struct {
> 	// Jobs is a slice of job returned as part of the list operation.
> 	Jobs []*rivertype.JobRow
> }
> 
> // JobDeleteMany deletes many jobs at once based on the conditions defined by
> // JobDeleteManyParams. Running jobs are always ignored.
> //
> // Each call deletes at most 100 jobs by default; use JobDeleteManyParams.First
> // to change the batch size. In Postgres, jobs locked by another transaction are
> // skipped, so even an e … [1898 more characters]


> tool: Bash — Check defaults, bench command, JobCompleteTx

> result: ./client.go:46:	FetchCooldownDefault = 100 * time.Millisecond
> ./client.go:49:	FetchPollIntervalDefault = 1 * time.Second
> ./client.go:53:	JobTimeoutDefault        = 1 * time.Minute
> riverbench/
> rivercli/
> go.mod  1.6K
> go.sum  9.5K
> main.go  406B
> // JobCompleteTx marks the job as completed as part of transaction tx. If tx is
> // rolled back, the completion will be as well.
> //
> // The function needs to know the type of the River database driver, which is
> // the same as the one in use by Client, but the other generic parameters can be
> // inferred. An invocation should generally look like:
> //
> //	_, err  … [335 more characters]


> tool: WebFetch — What does it say about InsertMany / InsertManyTx performance, COPY FROM, unique jobs in batch inserts, any numbers?

> result: **Performance:** The page gives no benchmark numbers. It says normal inserts are "quite fast," so batching is usually unnecessary, but it can help when many jobs are inserted at once because it "requires fewer round trips." The page doesn't say how much faster `InsertMany` or `InsertManyTx` are.
> 
> **COPY FROM:** `InsertManyFast` and `InsertManyFastTx` use Postgres `COPY FROM`, but only in the `riverpgxv5` driver. The page lists further benefits, such as reduced logging overhead, aimed at cases where thousands of jobs are inserted at once. Its limitations are that it cannot return inserted data  … [438 more characters]


### Claude · 2026-12-06 08:38

I recommend River OSS for sending, used together with our own `deliveries` table. It covers the async queue, transactional enqueue, retries, Retry-After, pause/resume, crash recovery, an admin UI and OTel metrics. You still write the per-channel 100/s limiter, the "never twice" guarantee and the dashboard counts. River Pro doesn't close those gaps, so you don't need it.

I checked the River source (cloned at the 2026-11-14 HEAD), `riverqueue/rivercontrib`, River UI on GitHub, and the Pro, concurrency-limits and batch-insert doc pages. Points marked **(unverified)** are memory or my own estimates. No project files were edited.

**1. Transactional enqueue**
- `InsertManyTx(ctx, tx, []InsertManyParams)` writes the jobs in the same pgx transaction as the approval. If the approval rolls back, so do the jobs. That makes it a full outbox replacement: no relay process and no dual write (client.go:2013).
- `InsertManyFastTx` uses Postgres `COPY FROM` (pgx driver only). It "cannot cleanly handle unique conflicts without rolling back the entire transaction" (client.go:2206, https://riverqueue.com/docs/batch-job-insertion).
- The docs give no benchmark numbers. 10k jobs should take well under a few seconds either way **(unverified)**.

**2. Unique jobs**
- Tag fields with `river:"unique"` and set `UniqueOpts{ByArgs: true}` (insert_opts.go:102).
- The default `ByState` covers available, pending, running, retryable, scheduled and completed. Retries therefore never create a duplicate. You can add `discarded` and `cancelled`.
- The guarantee ends when the cleaner deletes the finished row. Defaults are 24h for completed and cancelled jobs, 7 days for discarded (`river_shared_maintenance.go:35-37`).
- In a batch, `InsertMany` reports a skipped duplicate as `UniqueSkippedAsDuplicate` rather than failing.
- **Conclusion:** keep `UNIQUE(campaign_id, contact_id, channel)` on your own `deliveries` table as the permanent guarantee. River's uniqueness is a second layer.

**3. Retries**
- Defaults: `MaxAttempts` is 25, backoff is attempt^4 seconds (1s, 16s, 81s…), and after the last attempt the job is discarded (`retry_policy.go`, `rivercommon`).
- You can override with a client-wide `ClientRetryPolicy`, a per-worker `NextRetry(job)`, or `InsertOpts.MaxAttempts` per job.
- `JobSnooze(d)` "will not increment the job's Attempt count" (error.go:43). That fits 429 + Retry-After, but cap the number of snoozes yourself, because snoozing never discards a job.
- `JobCancel(err)` stops the job permanently, for 4xx errors or revoked consent.

**4. Rate limiting**
- OSS has none: only `QueueConfig.MaxWorkers` (per client) and `FetchCooldown`.
- Pro's "concurrency limits" (`GlobalLimit`, `LocalLimit`, partition by args or kind) cap jobs running at once, not jobs per second, and need the `pro` migration line (https://riverqueue.com/docs/pro/concurrency-limits).
- Pro is $125/month for up to 20 developers; Enterprise is custom (https://riverqueue.com/pro). I didn't read the licence terms; it is a commercial subscription **(unverified)**.
- With OSS: one in-process `rate.NewLimiter(100, burst)` per channel, and call `lim.Wait(ctx)` just before the provider call. This is correct for a single machine. More than one process would need a limiter shared through Postgres or Redis.

**5. Pause, resume and stop**
- `QueuePause` and `QueueResume` exist; `"*"` means all queues. Clients get a notification within milliseconds, with a once-a-minute poll as fallback (client.go:2826).
- `Client.Queues().Add(name, cfg)` adds a queue at runtime (client.go:3093).
- **Per-campaign pause:** give each campaign its own queue (`campaign_<id>`). Pause and resume then use the native API, and the channel limiter is shared across queues. On startup, re-add the queues of active campaigns.
- Also have the worker check the campaign status and snooze for about 10s if paused. This is the fallback for races.
- **Stop:** mark the campaign stopped, have the worker return `JobCancel`, and bulk-cancel with `JobList(Queues(q).States(...))` plus `JobCancelTx`.
- There is no `JobCancelMany`. `JobDeleteMany` skips running jobs and deletes at most 100 per call.

**6. Crash recovery**
- Delivery is at-least-once. A job that is running when the process dies stays `running` until the rescuer picks it up after `RescueStuckJobsAfter`. The default is 1h, or `JobTimeout` (default 1m) + 1h (client.go:385-397).
- Set `JobTimeout` to about 30s and `RescueStuckJobsAfter` to about 2m.
- A crash between the provider call and job completion means the job runs again. So check `deliveries.status` first, send `delivery_id` as the provider idempotency key, and use `river.JobCompleteTx` to update the delivery row and complete the job in one transaction.

**7. Observability**
- River UI (MPL-2.0, v0.23.0 released 2026-11-23) shows jobs by state, queues and job details, and has retry, cancel, delete and queue pause/resume.
- In compose: image `ghcr.io/riverqueue/riverui`, `DATABASE_URL`, port 8080, optional basic auth (https://github.com/riverqueue/riverui).
- `rivercontrib/otelriver` (MPL-2.0) is middleware that emits `river.work_count`, `river.work_duration(_histogram)`, `river.insert_count`, `river.insert_many_*` and `river.job_get_available_*`. Export them through the OTel Prometheus exporter.
- Build the sent/failed/pending counts per campaign from your `deliveries` table, or `GROUP BY queue, state` on `river_job`. `JobList` can filter by Queues, States, Kinds, Metadata or a raw `Where` (job_list_params.go).

**8. Testing**
- `rivertest.NewWorker(...).Work()` runs a worker inside a transaction.
- `RequireInserted`, `RequireManyInserted` and `RequireNotInserted` check enqueues.
- `riverdbtest` gives isolated schemas against a real Postgres.
- For end-to-end tests, start a real Client against compose Postgres and wait on `client.Subscribe` events.

**9. Maturity**
- Latest release is v0.51.2 (2026-11-09). It is still 0.x (not 1.0), and breaking changes are listed in `CHANGELOG.md`.
- Licence is MPL-2.0. Last push 2026-12-04, about 6.0k stars, very active.
- The module needs Go 1.26 or later, so Go 1.27 is fine.

**10. Code we would not write**
- The fetch loop with `FOR UPDATE SKIP LOCKED`, LISTEN/NOTIFY wakeups, backoff scheduling, lease or heartbeat and stuck-job rescue, retention cleanup, leader election, graceful shutdown, cancel signalling, queue pause, an admin UI, and OTel instrumentation.
- That is roughly 600–1,000 lines plus a UI, versus a bare 300–500-line hand-rolled worker that lacks most of those **(estimate)**.
- Still ours either way: the `deliveries` table, consent check, limiter, provider client, 429 handling and the dashboard.

**11. Alternatives (why not)**
- **Temporal:** extra cluster (server plus its own DB); heavyweight for a single machine.
- **Restate:** separate server, smaller Go ecosystem; overkill here.
- **Asynq:** needs Redis, so no transactional enqueue with Postgres. It does have queue pause and a UI.
- **gue / neoq / pgq:** Postgres-based, but smaller, less active, and no comparable UI or rescuer **(unverified on current activity)**.
- **Watermill:** a messaging abstraction, not a job queue; retries and the outbox are DIY.
- **NATS JetStream:** another broker, again no transactional enqueue, so an outbox is needed.

**12. Sketch**
```go
type SendArgs struct {
    DeliveryID int64  `json:"delivery_id"`
    CampaignID int64  `json:"campaign_id" river:"unique"`
    ContactID  int64  `json:"contact_id"  river:"unique"`
    Channel    string `json:"channel"     river:"unique"`
}
func (SendArgs) Kind() string { return "send" }
func (SendArgs) InsertOpts() river.InsertOpts {
    return river.InsertOpts{MaxAttempts: 8, UniqueOpts: river.UniqueOpts{ByArgs: true,
        ByState: append(rivertype.UniqueOptsByStateDefault(), rivertype.JobStateDiscarded, rivertype.JobStateCancelled)}}
}

// Approval: one tx (approve, freeze deliveries, enqueue).
func Approve(ctx context.Context, db *pgxpool.Pool, rc *river.Client[pgx.Tx], cid int64) error {
    return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
        ds, err := freezeDeliveries(ctx, tx, cid) // INSERT ... ON CONFLICT DO NOTHING RETURNING
        if err != nil { return err }
        q := fmt.Sprintf("campaign_%d", cid)
        ps := make([]river.InsertManyParams, len(ds))
        for i, d := range ds {
            ps[i] = river.InsertManyParams{Args: SendArgs{d.ID, cid, d.ContactID, d.Channel},
                InsertOpts: &river.InsertOpts{Queue: q}}
        }
        if _, err := rc.InsertManyTx(ctx, tx, ps); err != nil { return err }
        return setStatus(ctx, tx, cid, "running")
    }) // after commit: rc.Queues().Add(q, river.QueueConfig{MaxWorkers: 50}); ignore QueueAlreadyAddedError
}

type SendWorker struct {
    river.WorkerDefaults[SendArgs]
    db  *pgxpool.Pool
    lim map[string]*rate.Limiter // "sms","email": rate.NewLimiter(100, 10)
    p   Provider
}

func (w *SendWorker) Work(ctx context.Context, j *river.Job[SendArgs]) error {
    a := j.Args
    switch st := campaignStatus(ctx, w.db, a.CampaignID); st { // cache ~1s
    case "paused":  return river.JobSnooze(10 * time.Second) // fallback; queue is paused too
    case "stopped": return river.JobCancel(errors.New("campaign stopped"))
    }
    if alreadySent(ctx, w.db, a.DeliveryID) { return nil } // at-least-once guard
    if !hasConsent(ctx, w.db, a.ContactID, a.Channel) {
        markDelivery(ctx, w.db, a.DeliveryID, "skipped_no_consent")
        return river.JobCancel(errors.New("no consent"))
    }
    if err := w.lim[a.Channel].Wait(ctx); err != nil { return err }
    res, err := w.p.Send(ctx, a.Channel, a.ContactID, strconv.FormatInt(a.DeliveryID, 10)) // idempotency key
    switch {
    case res.Status == 429:
        if snoozes(j) > 20 { return errors.New("too many 429s") } // counts toward MaxAttempts
        return river.JobSnooze(res.RetryAfter) // no attempt consumed
    case res.Status >= 400 && res.Status < 500:
        markDelivery(ctx, w.db, a.DeliveryID, "failed")
        return river.JobCancel(fmt.Errorf("permanent %d", res.Status))
    case err != nil:
        return err // backoff attempt^4; discarded after MaxAttempts -> mark failed via error hook
    }
    return pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
        if err := markDeliveryTx(ctx, tx, a.DeliveryID, "sent", res.ProviderID); err != nil { return err }
        _, err := river.JobCompleteTx[*riverpgxv5.Driver](ctx, tx, j)
        return err
    })
}

// Pause / resume / stop
func Pause(ctx context.Context, rc *river.Client[pgx.Tx], cid int64) error {
    return rc.QueuePause(ctx, fmt.Sprintf("campaign_%d", cid), nil)
}
func Stop(ctx context.Context, rc *river.Client[pgx.Tx], db *pgxpool.Pool, cid int64) error {
    setStatusDB(ctx, db, cid, "stopped")
    res, err := rc.JobList(ctx, river.NewJobListParams().Queues(fmt.Sprintf("campaign_%d", cid)).
        States(rivertype.JobStateAvailable, rivertype.JobStateScheduled, rivertype.JobStateRetryable, rivertype.JobStateRunning).First(10000))
    if err != nil { return err }
    for _, jr := range res.Jobs { _, _ = rc.JobCancel(ctx, jr.ID) }
    return nil
}
// Client config: JobTimeout 30s, RescueStuckJobsAfter 2m, Middleware: otelriver.NewMiddleware(nil)
```
`snoozes(j)` is a helper you write, e.g. a counter kept in job metadata. In real code a single `JobList` call should page with `.After(cursor)`.

The cloned sources are in `/private/tmp/claude-503/s/013429697154/scratchpad/src/river` and `/private/tmp/claude-503/s/013429697154/scratchpad/src/rivercontrib`.
