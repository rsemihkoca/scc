# 2026-11-29_main-session_subagent-15

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 17:22

You are helping a senior engineer evaluate a candidate's solution to a take-home case ("Smart Campaign Composer": marketer writes a brief -> Claude produces an audience rule + SMS/email -> human approves -> async queue sends to mock providers at <=100 msg/s per channel, never the same message twice to the same person, retries designed by the candidate, consent enforced, live status, metrics and health endpoints). I am writing evaluation 4 at commit 1612348. Your part: **backend reliability + architecture of the sending path** (queue, limiter, retries, idempotency, 429 handling, shutdown, consent, concurrency, DB schema, mock providers). Read code, not commit messages; cite path:line for everything.

Hard rules: repository is at ~/Projects/InsiderCase/scc . READ-ONLY: do not modify, create, commit or push anything. NEVER read or print `.env`, never print environment variables. Do not POST to the running service, do not run `make test`, do not run docker commands that change state (no stop/restart/exec that writes); `docker ps` and `docker logs --tail` read-only are OK but do not print env. GETs on http://localhost:5173/api/... and /openapi.json are fine. Use absolute paths. `git diff 3f0ca27..1612348 -- <paths>` is your friend: three commits matter most: 4ab6a35 ("Evaluation 3 fixes"), 33df556 ("429: a saturated channel waits 1, 5, 10 minutes, then sending pauses", D44), 6c23bdd ("The same message never reaches a person twice across campaigns", D45).

Read first:
- ~/Projects/InsiderCase/scc/scc-docs/reviews/evaluations/2026-12-06-3-fable-5.2.md and 2026-12-06-3-gpt-6.2-sol.md (evaluation 3 at 3f0ca27). Your main job: check ITEM BY ITEM whether each backend/sending/architecture TODO and review finding was really fixed at HEAD.
- Code under scc-backend/brief-service/: sending/ (sender.go, worker.go, delivery.go, list.go, all), campaign/service.go + store.go (approval freeze), crm/contacts.go, main.go, config/config.go, api/sending.go, api/routes.go, observe/; scc-backend/mock-providers/ (provider.go etc.); scc-db/brief/schema.sql; docker-compose.yml, docker-compose.prod.yml; tests/sending_test.go, tests/concurrency_test.go; DECISIONS.md D23, D27, D30, D40, D41, D44, D45 (and anything new), README "Not done"/"Known limits".

Evaluation-3 items to verify specifically (fixed / partly / not fixed, with evidence):
1. One 429 holds the whole channel for Retry-After -> measured ~20 msg/s vs 95/s limiter. What does D44 / commit 33df556 actually do now? Walk the exact logic: what triggers a hold, how long, what "1, 5, 10 minutes then pause" means in code, whether the mock's random throttle rate (docker-compose env for mock providers) changed, and what steady-state throughput you would expect now. Is there a measured number in DECISIONS?
2. Outage > ~2 min => deliveries permanently `failed`, campaign still `completed`, no requeue. Now? (attempt count, backoff cap, final campaign status naming when there are failures, any "retry failed" path.)
3. Graceful shutdown: signal context passed to River Start, no soft-stop timeout (main.go).
4. Limiter, hold, planning lock per-process (multi-replica).
5. Provider accepted, our write failed, consent withdrawn before retry -> row says skipped_no_consent (worker.go).
6. Queues never removed; POST /start on any id creates a permanent producer before validation (sender.go ~225); unknown campaign returns 409 not 404.
7. All recipients in memory/one transaction on approve, start, resume and boot.
8. Default pool sizes shared by workers and polling; progress counts whole campaign per poll.
9. Idempotency key `scc:c<id>:d<id>` restarts after DB reset.
10. Attempt insert drops its error (sending/delivery.go ~212); other ignored errors.
11. Service holds the DB owner URL at runtime (config/config.go) undoing brief_app least privilege.
12. D27 stale text (jobs queued in approval's transaction; River UI not in stack).
13. Per-finish campaign row lock.
14. Wall-clock assertions in tests against providers shared with the running stack.
15. "Reachable" counts invalid addresses; minors warning uses planning-time count.

NEW: scrutinize D45 (same message never reaches a person twice across campaigns): how is "same message" defined (hash of what? rendered text or template? per channel?), where is it enforced (unique index? check-then-insert race between two campaigns sending concurrently?), what status does the skipped delivery get, is it tested, does it change the frozen-recipient counts shown to the marketer, can it wrongly suppress a legitimate re-send (e.g. a marketer deliberately repeating a reminder)? And scrutinize D44: can a paused-by-saturation campaign be left stuck; what happens to River jobs while waiting (snooze? retries consumed?); interaction with pause/resume/stop; is it tested without waiting real minutes?

Also look for any other bugs/risks (races, transactions, unbounded memory, missing indexes in schema.sql for the hot queries, River config such as MaxWorkers/queues/rescue, timeouts on the HTTP client to providers, metrics/health endpoints' honesty e.g. does /readyz check both DBs).

Report back (Markdown, concise but complete): (a) table of the 15 items: status + path:line evidence; (b) D44 and D45 analysis; (c) new findings with severity (High/Medium/Low), path:line, why it matters at Insider's scale (millions of messages/day); (d) strengths to credit; (e) suggested scores: backend reliability out of 20 (evaluation 3 gave 16) and a view on architecture (out of 20; eval 3 gave 17), with short justification; (f) 3 interview questions with what a strong answer contains; (g) what you could not verify. Do not write any files; your final message is the report.


> tool: Bash — Show history, diff stats and file sizes

> result: Exit code 1
> 1612348 README: the eval's current result (29/30 with plan-v8, the open case ...
> 6c23bdd The same message never reaches a person twice across campaigns (the c...
> 33df556 429: a saturated channel waits 1, 5, 10 minutes, then sending pauses ...
> 4ab6a35 Evaluation 3 fixes (Fable 79, GPT 84 saved)
> b500d2f Evaluation 3 (Fable 5.2, deep review at 3f0ca27): 79/100; recordings ...
> 0377320 Fixes from three parallel reviews (security, UI, scale/case-fit)
> 3f0ca27 Keyless path complete: every example brief recorded end to end with t...
> b70a4a9 Replay keys include what options were asked for an … [3703 more characters]


> tool: Bash — List backend layout and file sizes

> result: okbrief-service/
> dsl/
> mock-providers/
> api/
> audience/
> brief/
> briefdb/
> budget/
> campaign/
> config/
> crm/
> dossier/
> guard/
> observe/
> planner/
> planning/
> sending/
> tests/
> eval/
> testdb/
> email/
> provider/
> sms/
> tests/
> .dockerignore  115B
> go.work  145B
> go.work.sum  6.3K
> Dockerfile  1.4K
> go.mod  3.4K
> go.sum  21.6K
> main.go  7.9K
> observe.go  4.6K
> trace.go  9.7K
> delivery.go  10.6K
> list.go  4.0K
> provider.go  3.0K
> sender.go  19.9K
> worker.go  9.7K
> acceptance_test.go  4.7K
> api_test.go  6.6K
> brief_test.go  5.3K
> campaign_test.go  10.7K
> concurrency_test.go  5.2K
> db_test.go  309B
> examples_test.go  3.7K
> injection_test.go  … [589 more characters]


> tool: Bash — Read evaluation 3 (Fable)

> result: [redacted: another project]


> tool: Bash — Extract backend findings from GPT evaluation 3

> result: 6:**Verdict: advance to the technical interview.** This is now a credible end-to-end submission, with a substantially better keyless reviewer path. I would not sign off on three stronger claims: that the marketer always approves what they saw, that consent is checked immediately before dispatch, or that a message can never be delivered twice. Before the deadline, finish the required handoff, fix the approval/version mismatch and the launch race, and verify the keyless flow from empty volumes. Those changes matter more than another feature.
> 8:**Verification.** I read both case documents, the ac … [28620 more characters]


> tool: Bash — Read sender.go

> result:   1 │ // Package sending messages a campaign's frozen recipients (D17) through the SMS/email provider.
>   2 │ //
>   3 │ // Every delivery row is one River job (D27): River queues, retries, snoozes and rescues; what River
>   4 │ // cannot guarantee is ours and lives here:
>   5 │ //   - never twice: UNIQUE(campaign, contact, channel) on the rows, the delivery id as the provider's
>   6 │ //     idempotency key, the row marked sent and the job completed in one transaction, and a job whose
>   7 │ //     row is already final does nothing;
>   8 │ //   - at most RatePerSecond messages per channel, for all ca … [22777 more characters]


> tool: Bash — Read worker.go and delivery.go

> result:   1 │ package sending
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"errors"
>   6 │ 	"fmt"
>   7 │ 	"go.opentelemetry.io/otel/attribute"
>   8 │ 	"net/mail"
>   9 │ 	"regexp"
>  10 │ 	"strings"
>  11 │ 	"time"
>  12 │ 
>  13 │ 	"github.com/jackc/pgx/v5"
>  14 │ 	"github.com/riverqueue/river"
>  15 │ 	"github.com/riverqueue/river/riverdriver/riverpgxv5"
>  16 │ 
>  17 │ 	"scc/brief-service/campaign"
>  18 │ 	"scc/brief-service/crm"
>  19 │ 	"scc/brief-service/observe"
>  20 │ )
>  21 │ 
>  22 │ // SendArgs is one River job: one delivery row. Unique by delivery: the same delivery is never
>  23 │ // queued twice while its job exi … [23046 more characters]


> tool: Bash — Read main, config, provider client, sending API

> result:   1 │ // The brief service: the marketer's briefs, their clarification and their audience.
>   2 │ // This file is the composition root: it reads config and wires every part by hand (no container).
>   3 │ package main
>   4 │ 
>   5 │ import (
>   6 │ 	"context"
>   7 │ 	"errors"
>   8 │ 	pg "github.com/go-jet/jet/v2/postgres"
>   9 │ 	"golang.org/x/time/rate"
>  10 │ 	"log/slog"
>  11 │ 	"net/http"
>  12 │ 	"os"
>  13 │ 	"os/signal"
>  14 │ 	"scc/brief-service/briefdb"
>  15 │ 	t "scc/brief-service/briefdb/table"
>  16 │ 	"scc/brief-service/dossier"
>  17 │ 	"scc/brief-service/observe"
>  18 │ 	"syscall"
>  19 │ 	"time"
>  20 │  … [20698 more characters]


> tool: Bash — Read schema tail and compose provider settings

> result:  60 │   created_at      timestamptz NOT NULL
>  61 │ );
>  62 │ 
>  63 │ -- Every version of a campaign's messages: written by the AI or edited by the marketer. Never updated.
>  64 │ CREATE TABLE message_versions (
>  65 │   campaign_id   bigint NOT NULL REFERENCES campaigns (id),
>  66 │   version       int NOT NULL,
>  67 │   source        text NOT NULL CHECK (source IN ('ai', 'human')),
>  68 │   sms           text NOT NULL,
>  69 │   email_subject text NOT NULL,
>  70 │   email_body    text NOT NULL,
>  71 │   model         text NOT NULL,     -- "human" for an edit
>  72 │   raw_output    text NOT NULL,     -- t … [9483 more characters]


> tool: Bash — Read mock provider and ContentHash

> result:   # The mock providers: an SMS provider and an email provider, separate services as in real life.
>   # Errors, delays and 429s on purpose (D27, D30). Nobody is messaged.
>   mock-sms-provider:
>     build: { context: ./scc-backend/mock-providers, target: dev, args: { SERVICE: sms } }
>     environment: &provider-faults
>       TRACE_ENDPOINT: lgtm:4318
>       FAIL_RATE: "0.05"
>       THROTTLE_RATE: "0.03"
>       TIMEOUT_RATE: "0.01"
>       RATE_LIMIT: "100"
>     volumes:
>        6 mock-providers/sms/main.go
>      156 mock-providers/tests/provider_test.go
>      256 mock-providers/provider/provider.go
>       73 m … [11645 more characters]


> tool: Bash — Read approval freeze, store moves, CRM contacts

> result: 		return Review{}, ErrNoMessage
> 	}
> 	vs, err := s.Store.Versions(ctx, id)
> 	if err != nil {
> 		return Review{}, err
> 	}
> 	msg := vs[len(vs)-1].Message
> 	if ps := Check(msg); len(ps) > 0 { // one SMS, one email, nothing unknown: edit first (D28)
> 		return Review{}, &InvalidError{Problems: ps}
> 	}
> 	ready, _, err := s.readyAudience(ctx, c.BriefID)
> 	if err != nil {
> 		return Review{}, err
> 	}
> 	cat, err := s.CRM.Catalog(ctx)
> 	if err != nil {
> 		return Review{}, err
> 	}
> 	res, err := pipeline.Run(c.Rule, pipeline.Env{Now: s.Clock(), Location: s.Location, Catalog: cat})
> 	if err != nil {
> 		return Review{}, err
> 	}
>  … [14870 more characters]


> tool: Bash — Read decisions D27, D30, D44+, README limits

> result: 160:## D23 · [owner] gönderim anında yeniden kontrol edilir (TOCTOU)
> 186:## D27 · Gönderim kuyruğu: River (OSS)
> 216:## D30 · Gönderimin tasarımı
> 272:## D40 · Onay dondurur, gönderimi pazarlamacı başlatır
> 278:## D41 · Gönderim sayfası saniyede bir sorgular (SSE değil)
> 282:## D42 · Login yokken tarayıcı üzerinden saldırılar
> 288:## D43 · İzin, gönderimden hemen önce; bir istisnayla
> 291:## D44 · 429: mesaj bekler; kanal tıkanınca 1, 5, 10 dakika bekler; sonra gönderim kendiliğinden durur
> 299:## D45 · İki pazarlamacı: aynı kişilere ayrı kampanyalar, aynı brief'te birlikte çalışma
> ## D27 · Gönderim kuy … [22170 more characters]


> tool: Bash — Outline sending and concurrency tests

> result: 60 matches in 1 files:
> 
> tests/sending_test.go:69:func newSendEnv(t *testing.T, p providerConfig, tune func(*sending.Config)) *...
> tests/sending_test.go:95:HoldSchedule: []time.Duration{time.Second, time.Second, time.Second}, HoldQui...
> tests/sending_test.go:103:func (e *sendEnv) start() *sending.Sender {
> tests/sending_test.go:108:e.t.Cleanup(func() { s.Kill(context.Background()) })
> tests/sending_test.go:119:func good(i int) contact {
> tests/sending_test.go:127:func (e *sendEnv) campaign(s *sending.Sender, channels []string, people ...co...
> tests/sending_test.go:136:func (e *sendEnv) approved(ch … [2875 more characters]


> tool: Bash — Read sending tests body

> result: 	RateLimit    int           `json:"rate_limit"`
> 	RetryAfter   time.Duration `json:"retry_after"`
> 	MaxLatency   time.Duration `json:"max_latency"`
> 	TimeoutDelay time.Duration `json:"timeout_delay"`
> 	Seed         uint64        `json:"seed"`
> }
> 
> // reliable: no faults, no provider-side rate limit (so the sender's own pacing is what is measured).
> var reliable = providerConfig{MaxLatency: 5 * time.Millisecond, TimeoutDelay: time.Second, RetryAfter: time.Second, Seed: 1}
> 
> type providerStats struct {
> 	DeliveredPerKey map[string]int `json:"delivered_per_key"`
> 	MaxPerKey       int            `json:"max_ … [18840 more characters]


> tool: Bash — Read routes, error mapping, lifecycle, metrics, list

> result: 6 matches in 1 files:
> 
> go.mod:5:go 1.27.4
> go.mod:15:github.com/riverqueue/river v0.51.2
> go.mod:16:github.com/riverqueue/river/riverdriver/riverpgxv5 v0.51.2
> go.mod:55:github.com/riverqueue/river/riverdriver v0.51.2 // indirect
> go.mod:56:github.com/riverqueue/river/rivershared v0.51.2 // indirect
> go.mod:57:github.com/riverqueue/river/rivertype v0.51.2 // indirect
> func init() { huma.DefaultArrayNullable = false } // a list is never null (owner's rule)
> 
> // NewHandler returns the service's HTTP handler. The OpenAPI document is at /openapi.json and the
> // reference page at /docs.
> func NewHandler(d  … [9904 more characters]


> tool: Bash — Diff CRM/schema changes and probe live read-only endpoints

> result: --- Changes ---
> --- Changes ---
> progress unknown: 404
> {"status":"ready"}
> 
> readyz 200
> scc-brief-service-1	Up About an hour (healthy)
> scc-mock-email-provider-1	Up 5 hours
> scc-mock-sms-provider-1	Up 5 hours
> scc-lgtm-1	Up 5 hours (healthy)
> scc-sending-brief-service-1	Up 8 hours
> scc-client-1	Up 7 hours
> scc-sending-brief-db-1	Up 8 hours (healthy)
> scc-sending-crm-db-1	Up 8 hours (healthy)
> scc-sending-mock-provider-1	Up 8 hours
> scc-brief-db-1	Up 19 hours (healthy)
> scc-crm-db-1	Up 21 hours (healthy)


> tool: Bash — Show raw diffs and list briefs via API

> result: --- a/scc-backend/brief-service/campaign/store.go
> +++ b/scc-backend/brief-service/campaign/store.go
> +		var exists int64
> +		if err := briefdb.Scan(ctx, tx, pg.SELECT(pg.COUNT(pg.STAR)).FROM(c).WHERE(c.ID.EQ(pg.Int(id))), &exists); err != nil {
> +			return err
> +		}
> +		if exists == 0 {
> +			return ErrNotFound // 404, not "status change not allowed"
> +		}
> --- a/scc-backend/brief-service/crm/crm.go
> +++ b/scc-backend/brief-service/crm/crm.go
> +	"regexp"
> -		return pgx.CollectRows(rows, pgx.RowTo[string])
> +		all, err := pgx.CollectRows(rows, pgx.RowTo[string])
> +		return vocabulary(all), err
> +
> +// The cata … [2528 more characters]


> tool: Bash — Read progress of recent campaigns

> result: 24 {"campaign_id":24,"status":"completed","sms":{"pending":0,"sent":446,"failed":0,"skipped_no_consent":0,"skipped_invalid_address":2,"skipped_duplicate":0,"cancelled":0},"email":{"pending":0,"sent":501,"failed":0,"skipped_no_consent":0,"skipped_invalid_address":4,"skipped_duplicate":0,"cancelled":0},"holds":[],"paused_because":""}
>  200
> 25 {"campaign_id":25,"status":"stopped","sms":{"pending":0,"sent":0,"failed":0,"skipped_no_consent":0,"skipped_invalid_address":0,"skipped_duplicate":0,"cancelled":0},"email":{"pending":0,"sent":237,"failed":0,"skipped_no_consent":0,"skipped_invalid_address":4, … [3874 more characters]


> tool: Bash — Compute live throughput from delivery timestamps (read-only GETs)

> result: 24 sms sent 446 first 2026-12-06T16:00:46.222613+00:00 span_s 22.9 avg/s 19.5 90% in 16.0 s -> 25.0 /s peak/s 79 attempts hist {0: 2, 1: 407, 2: 37, 3: 2}
> 24 email sent 501 first 2026-12-06T16:00:46.245256+00:00 span_s 23.1 avg/s 21.7 90% in 18.8 s -> 23.8 /s peak/s 68 attempts hist {0: 4, 1: 468, 2: 31, 3: 2}
> 31 sms sent 446 first 2026-12-06T16:17:18.875243+00:00 span_s 24.7 avg/s 18.0 90% in 19.1 s -> 21.0 /s peak/s 84 attempts hist {0: 2, 1: 403, 2: 39, 3: 4}
> 31 email sent 501 first 2026-12-06T16:17:18.878764+00:00 span_s 24.5 avg/s 20.4 90% in 18.0 s -> 24.9 /s peak/s 88 attempts hist {0:  … [331 more characters]


> tool: Bash — Check compose diff, commit times, measured numbers, UI labels, pool settings

> result: --- a/docker-compose.prod.yml
> +++ b/docker-compose.prod.yml
> -    environment: !reset {}
> +    environment: !override
> +      SCC_HOST: ${SCC_HOST:-localhost} # the public host name when deployed; nginx serves no other
> +      NGINX_ENVSUBST_FILTER: ^SCC_ # only this variable is substituted ($uri, $host stay nginx's)
> --- a/docker-compose.yml
> +++ b/docker-compose.yml
> +    stop_grace_period: 30s # HTTP and the sends in flight finish (SHUTDOWN_TIMEOUT each) before a kill
> +      AI_FILL_RECORDINGS: ${AI_FILL_RECORDINGS:-} # the owner's tool for the demo's recordings (README)
> 1612348 2026-12-06T19:40:4 … [2907 more characters]


### Claude · 2026-12-06 17:27

# Evaluation 4 sub-review: sending path, reliability and architecture (HEAD `1612348`)

Code-read of the whole sending path plus read-only GETs against the running stack, which serves HEAD code (progress responses carry `skipped_duplicate` and `paused_because`). Nothing was modified, no POSTs, no tests run. Paths are under `~/Projects/InsiderCase/scc/`; `bs/` = `scc-backend/brief-service/`.

**Headline:** the throughput collapse is fixed (about 20/s before, 52–56/s whole-campaign and 77–86/s for the first 90% now). Shutdown and the launch race are fixed too. Two of the fixes introduced new correctness holes: D43 can send to someone who withdrew consent, and D45 can permanently suppress a message nobody received.

## (a) The 15 evaluation-3 items

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | One 429 holds the channel (~20/s) | **Fixed** | A lone 429 only snoozes its own job (`bs/sending/worker.go:150-162`); the channel holds only on a pattern (`bs/sending/sender.go:155,182-205`). Mock rates unchanged (`docker-compose.yml:109-112`, `THROTTLE_RATE` 0.03). No new measured number in DECISIONS (`DECISIONS.md:293` cites only the old ~20/s). |
| 2 | Outage over ~2 min gives permanent `failed`, campaign `completed` | **Not fixed, now documented** | Still 8 attempts, 1 s doubling, 60 s cap, about 123 s (`bs/sending/sender.go:62-64`, `worker.go:41-44,165-169`). `Complete` still goes to `completed` (`bs/campaign/campaign.go:61`), and a test asserts it (`bs/tests/sending_test.go:347`). No requeue path; README owns it (`README.md:110-111`). No breaker on 5xx: the hold reacts to 429 only. |
| 3 | Graceful shutdown | **Fixed** | River gets `context.WithoutCancel` (`bs/main.go:172-174`); soft `Stop` within `SHUTDOWN_TIMEOUT` (10 s), then `Kill` (`main.go:177-184`); HTTP drains first (`main.go:193-205`); `stop_grace_period: 30s` (`docker-compose.yml:63`). Not run. |
| 4 | Limiter, hold, planning lock per process | **Not fixed, owned** | `README.md:118-121`, `DECISIONS.md:297`. More in-process state was added: `holds`, `autoPaused`, `queues` (`sender.go:81-87`). Planning lock not re-read. |
| 5 | Accepted, write failed, consent withdrawn gives `skipped_no_consent` | **Record fixed; new consent hole** | `worker.go:107-117`, `delivery.go:72-78`, D43, test at `sending_test.go:574-594`. See N1. |
| 6 | Queues never removed; `/start` creates a producer before validation; 409 not 404 | **Fixed** | Sweep every minute (`sender.go:283-328`, test `sending_test.go:561-569`); `MoveTx` runs before `addQueue` (`sender.go:344-347,365`); 404 from `bs/campaign/store.go` (`MoveTx`, `exists == 0`) mapped at `bs/api/handlers.go:121-122`. Live: `GET /api/campaigns/999998/progress` returns 404. |
| 7 | All recipients in memory and one transaction | **Not fixed, owned** | Review materialises all matches (`bs/campaign/service.go:292-311`); one `CopyFrom` (`store.go`, `Approve`); all jobs built in one slice (`sender.go:360-376`), also on resume (`:410`) and boot (`:273-279`). `README.md:122-124`. |
| 8 | Default pool sizes; progress counts whole campaign | **Partly** | Indexes added (`scc-db/brief/schema.sql:106-110`). Pools are still default `pgxpool.New` (`main.go:69-83`), shared by 20 workers per campaign, River and polling. Progress is still a full `GROUP BY` per poll (`delivery.go:221-222`). |
| 9 | Idempotency key restarts after DB reset | **Not fixed** | `scc:c%d:d%d` (`worker.go:225-227`). |
| 10 | Attempt insert drops its error | **Fixed; others remain** | Logged at `delivery.go:260-263`. The pending gauge still reads 0 on a DB error (`main.go:166`). |
| 11 | Owner URL held at runtime | **Not fixed** | `BRIEF_OWNER_DATABASE_URL` still required (`bs/config/config.go:19`), used only for River's migration and then closed (`main.go:155,210-217`). The comment at `config.go:12` wrongly calls the app URL the owner. |
| 12 | D27 stale text | **Fixed; new stale comments** | `DECISIONS.md:190,192`. Stale: `worker.go:53-54`, `sender.go:82`, `sender.go:336-337`, test comment `sending_test.go:366-367`, D30 "teslimat id'si" as the key. |
| 13 | Per-finish campaign row lock | **Not fixed** | `delivery.go:87,127-130`; the claim `DELETE` now also runs inside the lock (`delivery.go:100-106`). |
| 14 | Wall-clock assertions on shared providers | **Not fixed, slightly worse** | `sending_test.go:336,364`; a new upper bound `< 5s` at `:613`; shared `/reset` at `:78-88`. |
| 15 | "Reachable" counts invalid addresses; minors uses planning-time count | **Not fixed** | The `crm.go` diff is vocabulary filtering only; `ready.Audience.Minors` in `bs/campaign/service.go` (Review). Live: 6 of 953 skipped for bad addresses in campaigns 24, 31 and 34. |

Two evaluation-3 (GPT) High findings are also fixed:
- **Launch race:** the status move now locks the campaign row before pending rows are read (`sender.go:341-350`).
- **Consent and pause read too early:** the waits come first, then reload, state and consent (`worker.go:76-101`).

## (b) D44 and D45

### D44: 429 handling (`sender.go:133-235`, `worker.go:79-81,150-162`)

- **Trigger:** each 429 is recorded. The channel counts as saturated only with at least 3 429s in the last second and 429s at least 10% of the calls started in that second.
- **Otherwise:** the job snoozes for `Retry-After` and its `snoozes` counter rises; it fails after 20.
- **Hold:** `until = now + max(schedule[n], Retry-After)` with schedule 1, 5, 10 minutes. Jobs that come up are snoozed until `until` with no provider call (`worker.go:79-81`).
- **Episode:** saturation again within `HoldQuiet` (2 min) of a hold's end takes the next step. After the third, `exhausted` runs `pauseSaturated` (`sender.go:465-485`), which pauses every sending campaign with pending rows on that channel. Only a marketer's Resume restarts them.
- **Tested without real minutes:** yes, the schedule is config (`sending_test.go:95,618-643`, 100 ms holds). There is no pure unit test of `holds`, although it takes `now` as a parameter.

**Throughput now, measured from stored `updated_at` via GET `/api/campaigns/{id}/deliveries`:**

| Campaign | When | Whole campaign | First 90% |
|---|---|---|---|
| 24 and 31 (before the fix) | 16:00Z, 16:17Z | 18–22 msg/s per channel | 21–25 msg/s |
| 34 (at HEAD, 446 SMS + 501 email) | 17:24Z | SMS 55.8/s, email 51.6/s (8.0 s and 9.7 s) | 77–86 msg/s (5.2 s) |

The remaining gap to 95/s is the retry tail. About 9% of first attempts fail, throttle or hang by mock design, so the limiter-bound ceiling is roughly 87 delivered/s.

**D44 risks:**
1. **False positive at low volume.** With fewer than about 30 calls in the window, 3 random 429s meet the "10%" rule, and the penalty is 60 s where the provider asked for 1 s. My estimate for the dev mock (3%) is about 6% of sends starting on an idle channel or with 30 or fewer recipients (binomial, not run). The rule has no minimum call count.
2. **Stuck by design.** After about 16 minutes of saturation the campaigns pause until a human resumes. There is no auto-resume, no metric and no log when a hold starts (`bs/observe/observe.go:25-49` has no hold or auto-pause series).
3. **Reason lost on restart.** `paused_because` lives in `autoPaused` (`sender.go:83,454`), so after a restart the campaign is paused with no explanation.
4. **Resume resets everything.** `Resume` of any campaign calls `holds.reset()`, which clears all channels (`sender.go:405,208-214`). One marketer resuming an unrelated campaign cancels another channel's 10-minute hold. Jobs already snoozed keep their old `scheduled_at`, so the UI shows "sending", no hold, and nothing moves for up to 10 minutes.
5. **Queue churn.** A hold does not pause queues: every pending job is fetched, loaded with a 5-table join and snoozed. That is one read and one write per pending job per hold, which is fine at 10,000 rows and a write storm at millions.
6. **Cross-channel pause.** SMS saturation pauses the campaign's queue, so its email stops too (`sender.go:478`).
7. **Retries consumed:** none. Snoozes do not spend River attempts. Stop during a hold leaves no-op jobs scheduled for up to 10 minutes.

### D45: same message across campaigns (`bs/campaign/text.go:347-356`, `delivery.go:110-123`, `worker.go:124-131`, `schema.sql:116-123`)

- **Definition:** `sha256(channel \0 template)`. The template is the SMS text, or subject plus body for email, before personalisation. It is per channel, byte-exact, not normalised, with no time window.
- **Enforcement:** primary key `(contact_id, channel, content_hash)`; `INSERT … ON CONFLICT DO NOTHING`, then a read of the owner. This is atomic in the database, so there is no check-then-insert race. If the owner releases between the two statements, the read errors and the job retries after 1 s.
- **Status:** `skipped_duplicate`, shown as "already got it", with the owning delivery id in the detail.
- **Tested:** one happy-path test with two campaigns enqueued together (`sending_test.go:648-665`). Nothing covers release, stop or an owner that later fails.
- **Counts shown to the marketer:** unchanged. Review and approval know nothing about claims (`bs/campaign/service.go`, Review), so duplicates appear only as skips at send time.
- **Legitimate re-send:** blocked forever, with no override. A marketer repeating an identical reminder next month gets 100% `skipped_duplicate`. A one-character change bypasses the whole mechanism.

**D45 bugs:**
1. **Claim leak on stop.** `StopCampaign` bulk-cancels rows without touching claims (`sender.go:426-438`), and the no-op job returns before `finishTx` (`worker.go:72-74,88-90`). A delivery that was mid-retry when stopped keeps its claim forever, so every later campaign with that text skips the person with "already got the very same message", which is false.
2. **Skip while the owner is only pending.** B is finalised as a duplicate the moment A holds the claim, even if A has not sent (`worker.go:129-131`). If A then fails or is stopped, nobody gets the message. B should wait until the owner is final.
3. **Provider outage leaves claims.** 5xx is recorded as `unreachable` (`delivery.go:247`), which counts as "may have reached" (`delivery.go:102`), so failed-on-outage deliveries keep their claims.
4. **Dedupe by contact, not address.** Two CRM contacts sharing a phone both receive the message.
5. **Cost.** Two extra round trips per send, and an unbounded table with a 64-character text hash in its primary key.

## (c) New findings

| Sev | Where | Finding and why it matters at scale |
|---|---|---|
| **High** | `bs/sending/worker.go:107-117`, `delivery.go:72-78,247`, `sending/provider.go:87`, `scc-backend/mock-providers/provider/provider.go:186-215` | **N1. D43 can send without consent.** Any earlier `unreachable` attempt counts as "may have reached", and that includes a plain 500 the provider never accepted. If consent is withdrawn during the backoff (1–60 s, or the whole 2 minutes of an outage), the retry is a new delivery to an opted-out person. The comment "nothing new is delivered" holds only for accept-then-lost; the test covers only `TimeoutRate=1`. The path also skips `validAddress`. 5% of first attempts are 500s in the default mock. |
| **Medium** | `sender.go:426-438`, `worker.go:72-74,129-131` | **N2. D45 under-delivery** (claim leak on stop; skip while the owner is pending), with a row that tells the operator the wrong thing. |
| **Medium** | `sender.go:155,188` | **N3. Hold false positive** at low call counts: 60 s where the provider asked for 1 s. |
| **Medium** | `sender.go:405`, `sender.go:83`, `observe/observe.go` | **N4. Hold state is global, in memory and invisible:** reset by any resume, reason lost on restart, no metric or alert for a held channel or auto-paused campaign. |
| **Medium** | `sender.go:62-64`, `campaign/campaign.go:61` | **N5. No protection against a 5xx outage.** At 95/s per channel a 3-minute outage permanently fails about 17,000 deliveries per channel, and the campaign reads `completed`. |
| **Medium** | `main.go:69-83`, `sender.go:63` | **N6. Pools unsized.** Roughly 12 DB round trips per message (two 5-table loads, CRM read, claim insert and read, attempt insert, finish transaction with the campaign row lock). The database and that lock become the real ceiling, not 100/s. |
| **Low** | `sender.go:105` | **N7.** `http.DefaultTransport` keeps 2 idle connections per host against 20+ concurrent calls to one provider, so most sends open a new connection. |
| **Low** | `worker.go:82` | **N8.** The limiter token is spent before the state, consent and duplicate checks, so a campaign of skips is paced at 95/s for no provider call. |
| **Low** | `sender.go:266,302-327` | **N9.** A stopped campaign's leftover jobs are never drained after a restart (its queue is not re-added at boot). |
| **Low** | `main.go:219`, `api/routes.go:55` | **N10.** `/readyz` pings three pools (brief, CRM reader, CRM sender); the text says "both". It does not check that River is running or that CRM grants work. |
| **Low** | `sender.go:272` | **N11.** The sweep goroutine's context is never cancelled. |

## (d) Strengths to credit

- **Throughput fix is real and regression-tested** (`sending_test.go:601-614`): about 3–4× on live data.
- **Shutdown is done correctly:** HTTP drains, then a soft River stop with a deadline, then kill, with a matching compose grace period.
- **Launch race closed** by lock-then-read ordering, with a comment explaining why (`sender.go:341-343`).
- **Queue lifecycle** now has a sweep and a test; unknown campaigns return 404 before any queue exists.
- **D45's claim is a real database constraint**, not an application check; the concurrent case is tested.
- **Still solid:** the final status and River job completion in one transaction, already-final rows as no-ops, pause as a River queue pause in the same transaction as the status, lost jobs re-enqueued on start and resume, and an attempts audit table.
- **Limits are honestly owned** in the README (single sender, large campaigns, no manual retry).

## (e) Suggested scores

- **Backend reliability: 17/20** (was 16). Throughput, shutdown, the launch race, consent ordering, the queue leak and 404 were fixed and partly proven live. Held back by N1, which touches the case's hard consent rule, the D45 under-delivery paths, the unchanged outage behaviour, and D44 state that is in memory, unobservable and needs a human. Without N1 this would be 18.
- **Architecture: 17/20** (unchanged; 17.5 if halves are allowed). D27 is corrected, and D43–D45 are written with reasons and limits. But the two new mechanisms add more per-process state, the owner credential is still required at runtime, D45 is a narrow byte-identical-forever rule with no override, D44 ignores the provider's `Retry-After` in favour of a fixed human-scale schedule, and the fix has no measured number recorded.

## (f) Interview questions

1. **"A send got a 500, the customer opted out ten seconds later, the retry fires. What happens?"** Strong answer: finds that `mayHaveReached` counts 5xx as "may have reached" and so sends. Separates a definite non-acceptance from an ambiguous timeout, and proposes an "unknown" status plus provider-side lookup by key instead of re-posting, with consent winning when in doubt.
2. **"Campaign A is paused mid-send, B has the same SMS and the same audience, then A is stopped. Who got the message, and what do the rows say?"** Strong answer: B is skipped against a pending owner, and the stop leaks the claim. Proposes waiting while the owner is pending, releasing claims on cancel, a time window or explicit override for deliberate re-sends, and dedupe by address.
3. **"Why 3 in a second and 10%, and why 1, 5, 10 minutes when the provider said `Retry-After: 1`? What happens at 02:00 when it pauses?"** Strong answer: admits the thresholds are unmeasured, sees the low-volume false positive, and proposes a minimum sample size, adaptive rate (AIMD or token bucket driven by `Retry-After`) and half-open probing instead of a full stop. Wants hold state in Postgres or Redis so it survives restarts and works across replicas, plus a metric and alert, and names the global `reset()`.

## (g) Not verified

- Nothing was executed: shutdown, the hold and auto-pause, the D45 race, the queue sweep and the N1/N2 scenarios are code-read only.
- The live throughput is one campaign (34) on a stack with other containers running, computed from finish timestamps rather than provider `/stats`.
- The N3 probability is an estimate.
- River v0.51.2 internals (snooze accounting, `Queues().Remove`) are assumed from the API and the candidate's tests.
- Whether campaigns 24, 31 and 34 had identical texts (all show 0 duplicates).
- Planning lock, multi-replica behaviour, a clean-volume start, and whether the POST endpoints return 404 live (GET does).
