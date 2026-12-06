# 2026-11-29_main-session_subagent-16

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 15:57

You are helping a senior engineer evaluate a job candidate's take-home ("Smart Campaign Composer": marketer's brief -> Claude produces audience rule + SMS/email -> human approves -> async queue sends to mock SMS/email providers -> live dashboard). Your part: **backend reliability and architecture of the sending half** (queue, rate limit, idempotency, retries, consent, approval freeze, mock providers, DB schema, wiring). Read code paths end to end; do not trust docs' claims.

Repo (read-only!): ~/Projects/InsiderCase/scc at commit 3f0ca27. HARD RULES: do not modify, create, commit or push anything in the repo; never read or print `.env`; never print environment variables; do not stop/restart containers; do NOT call any API endpoint that triggers the AI or changes state (no POST/PUT/DELETE). GETs against http://localhost:5173/api/..., /openapi.json, /api/metrics or wherever metrics/healthz/readyz are served are fine (find the routes in scc-backend/brief-service/api/routes.go). Do not run `make test`. Read-only `docker compose ps` / `docker compose logs --tail` from the repo dir are OK, as is read-only psql inside the db containers if you want to inspect schema/indexes (SELECT only; do not print personal data in bulk).

Where to look: `scc-backend/brief-service/sending/` (sender.go, worker.go, delivery.go, provider.go...), `campaign/` (service.go, store.go: approval freeze), `crm/contacts.go`, `api/` (sending.go, campaign.go, routes.go), `main.go`, `config/`, `observe/`, `budget/`, `planning/service.go` (in-process lock, startup sweeper), `scc-backend/mock-providers/` (provider.go, channels.go), `scc-db/brief/schema.sql`, `scc-db/brief/init`, `scc-db/crm/init/03-roles.sql`, `docker-compose.yml`, `docker-compose.prod.yml`, Dockerfiles, `tests/sending_test.go`, `tests/acceptance_test.go`, `DECISIONS.md` (D17, D19, D21, D23, D24, D25, D27, D30, D40 and anything on rate limiting / River), `scc-docs/reviews/2026-12-06-round3/README.md` (B7, B11, B12 were open), `scc-docs/research/2026-12-06-river.md`.

The previous evaluation (commit f24d918; backend 16/20, architecture 16/20) listed these. For EACH say fixed / partly / not, with current file:line evidence:
1. 100/s limiter and the one-planning-attempt-per-brief lock live in process memory (sending/sender.go ~129, planning/service.go ~44); a second replica doubles the rate. Anything preventing two instances? Any decision text owning this?
2. Idempotency key was the bare delivery id (sending/worker.go ~104) — collides after DB reset / across environments. (sending/provider.go changed.)
3. Provider accepted, our write failed, consent withdrawn before retry -> row ends `skipped_no_consent` though the message went out (worker.go ~86-93,139-149).
4. All recipients, first names, one COPY and one InsertManyTx per campaign in memory in one transaction (campaign/service.go ~293-336, campaign/store.go ~144, sender.go ~199).
5. Every finish takes FOR UPDATE on the campaign row (sending/delivery.go ~93).
6. Graceful shutdown does not wait for running sends (main.go, round3 B11).
7. `make test` reset the mock providers shared with the running stack (tests/sending_test.go ~79-89) — still?
8. Ignored errors (sender.go ~156 query in Start; delivery.go ~212 attempt insert).
9. No authentication; deliveries list shows names/cities (README says masked now — check what is actually returned by the API struct).
10. Commit 45ffbc4: "A 429 holds the whole channel for Retry-After". Read it critically: is it correct with many workers, is the hold shared, could it deadlock/starve, does a hold for one campaign block others (intended?), is it tested?
11. Commit 82565a0: sending starts on POST /campaigns/{id}/start rather than at approval. Is the start idempotent (double click / two tabs)? Is enqueue transactional with the status change? What states exist and what transitions are allowed (pause/resume/stop/retry-failed/retry-one)? Can retry-failed ever double-send? What does "stop" do to in-flight jobs?
12. compose: brief-service now has a healthcheck and client waits for it; default targets are dev images (air hot reload, compile at start). Assess first-run experience of plain `docker compose up` on a clean machine (what gets built, how long would it plausibly take, does anything need the host). Is prod compose sound?

Then look for NEW problems with fresh eyes: exactly-once reasoning end to end (unique constraint, River job uniqueness, what if a job runs twice concurrently, provider-side dedupe window semantics in the mock, timeouts where the provider may have accepted), retry policy (max attempts, backoff, jitter, which statuses retry, what's terminal, dead-letter visibility), rate limiter correctness (burst size, 95/s vs 100, per channel across campaigns, interplay with retries), River config (workers count, queues per campaign — queue count growth, cleanup), consent check (per-send query cost; fail-closed), personalisation at send time (hostile names, missing first_name, length overflow at send time -> what happens), campaign completion detection, metrics (which ones exist; cardinality; are they useful — curl the metrics endpoint), health vs readiness semantics, context/timeouts on provider HTTP calls, DB pool sizes, transactions held across network calls, indexes for the deliveries list/progress queries at millions of rows, SQL injection surface in any hand-built SQL, roles/privileges (brief_app, crm_reader, crm_sender), secrets in compose, and whether the API has any input size limits. Also judge the architecture: package boundaries, dependency direction, anything over-engineered for a 7-day case (Atlas, LGTM, dossier, etc.) or under-built.

Report format (concise, dense, no filler, max ~900 words): (a) table of the 12 prior items with status + evidence file:line; (b) new findings list with severity (High/Medium/Low), file:line, and why it matters at millions of messages/day; (c) 5 things genuinely well done with file:line; (d) suggested scores: backend reliability out of 20 and architecture out of 20, two sentences each; (e) what you could not verify. Every claim needs a path:line you actually read.


> tool: Bash — List recent commits and file sizes

> result: Exit code 1
> 3f0ca27 Keyless path complete: every example brief recorded end to end with t...
> b70a4a9 Replay keys include what options were asked for and the messages they...
> 51ff481 The case end to end over HTTP without a key (brief, audience, streame...
> 706be04 Without a key the recorded message streams in pieces like the model's...
> 78d9444 Compose: brief-service has a healthcheck (/readyz; wget in dev, the b...
> 03197f6 Prompt plan-v7: a window given for a phrase covers every action in it...
> 1db662d Documents in line with the code: D03 PostgreSQL and one cell, D11 fea...
> 27592b1 D25 split: th … [688 more characters]


> tool: Bash — Read sender and worker

> result:   1 │ // Package sending messages a campaign's frozen recipients (D17) through the SMS/email provider.
>   2 │ //
>   3 │ // Every delivery row is one River job (D27): River queues, retries, snoozes and rescues; what River
>   4 │ // cannot guarantee is ours and lives here:
>   5 │ //   - never twice: UNIQUE(campaign, contact, channel) on the rows, the delivery id as the provider's
>   6 │ //     idempotency key, the row marked sent and the job completed in one transaction, and a job whose
>   7 │ //     row is already final does nothing;
>   8 │ //   - at most RatePerSecond messages per channel, for all ca … [23811 more characters]


> tool: Bash — List dirs, read delivery and provider

> result: ../scc-db/brief:
> total 16
> drwxr-xr-x@ 4 rsemihkoca  staff   128 Dec  6 12:55 .
> drwxr-xr-x@ 5 rsemihkoca  staff   160 Dec  6 13:04 ..
> drwxr-xr-x@ 4 rsemihkoca  staff   128 Dec  6 12:55 init
> -rw-r--r--@ 1 rsemihkoca  staff  6742 Dec  6 18:26 schema.sql
> 
> ../scc-db/crm/init:
> total 5144
> drwxr-xr-x@ 5 rsemihkoca  staff      160 Dec  3 23:41 .
> drwxr-xr-x@ 4 rsemihkoca  staff      128 Dec  6 13:04 ..
> -rw-r--r--@ 1 rsemihkoca  staff     2305 Dec  5 23:28 01-schema.sql
> -rw-r--r--@ 1 rsemihkoca  staff  2622607 Dec  6 13:04 02-data.sql.gz
> -rw-r--r--@ 1 rsemihkoca  staff     1569 Dec  6 18:18 03-roles.sql
>  … [16769 more characters]


> tool: Bash — Read list, api sending, routes, campaign states

> result:   1 │ package sending
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"strings"
>   6 │ 	"time"
>   7 │ 
>   8 │ 	"scc/brief-service/crm"
>   9 │ 
>  10 │ 	pg "github.com/go-jet/jet/v2/postgres"
>  11 │ 
>  12 │ 	"scc/brief-service/briefdb"
>  13 │ 	t "scc/brief-service/briefdb/table"
>  14 │ )
>  15 │ 
>  16 │ // The deliveries of a campaign as a list to follow and filter (status, channel), newest change
>  17 │ // first, and every provider call of one delivery: what a log line would say, kept as data.
>  18 │ 
>  19 │ // Row is one delivery in the list.
>  20 │ type Row struct {
>  21 │ 	ID         int64      `json:"id" db:" … [17655 more characters]


> tool: Bash — Read approval freeze, store, main

> result: 230 │ 	return s.Get(ctx, id)
> 231 │ }
> 232 │ 
> 233 │ // InvalidError: the messages cannot be saved as they are.
> 234 │ type InvalidError struct{ Problems []Problem }
> 235 │ 
> 236 │ func (e *InvalidError) Error() string {
> 237 │ 	msgs := make([]string, len(e.Problems))
> 238 │ 	for i, p := range e.Problems {
> 239 │ 		msgs[i] = p.Message
> 240 │ 	}
> 241 │ 	return strings.Join(msgs, "; ")
> 242 │ }
> 243 │ 
> 244 │ // Warning is something the marketer must explicitly accept before approval (D22, D28).
> 245 │ type Warning struct {
> 246 │ 	ID   string `json:"id" doc:"stable for the same situation; sent back in acknowle … [19973 more characters]


> tool: Bash — Read contacts, config, mock providers

> result:   1 │ package crm
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"errors"
>   6 │ 	pg "github.com/go-jet/jet/v2/postgres"
>   7 │ 	"scc/brief-service/briefdb"
>   8 │ 	ct "scc/dsl/crm/table"
>   9 │ 	"strconv"
>  10 │ 	"strings"
>  11 │ 	"time"
>  12 │ 
>  13 │ 	"github.com/jackc/pgx/v5"
>  14 │ 	"github.com/jackc/pgx/v5/pgxpool"
>  15 │ )
>  16 │ 
>  17 │ // Contacts reads, through the sender role (crm_sender), what one send needs right before it goes
>  18 │ // out (D23): the first name, the address and whether the contact still grants the channel.
>  19 │ type Contacts struct {
>  20 │ 	db *pgxpool.Pool
>  21 │ }
>  22 │ 
>  2 … [26726 more characters]


> tool: Bash — Read schema, roles, compose

> result:   1 │ -- The brief database's schema: the desired state, applied by Atlas on every start (D35). Change
>   2 │ -- this file; Atlas works out and applies the difference. Never write migrations by hand.
>   3 │ -- Briefs: what the marketer asked for. Owned by the brief service.
>   4 │ -- Statuses and their moves are defined in Go (brief/brief.go: Moves), the single place for them.
>   5 │ CREATE TABLE briefs (
>   6 │   id         bigserial PRIMARY KEY,
>   7 │   uid        uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(), -- the public id: links, the UI, logs and traces
>   8 │   text       text NOT NULL,     … [18945 more characters]


> tool: Bash — Read roles, Dockerfiles, prod compose

> result: 1 │ -- An empty database Atlas uses to plan schema changes (its "dev database"); never holds data.
> 2 │ CREATE DATABASE atlas_dev;
>  1 │ -- The brief service connects as an application role, not as the database owner: it can read and
>  2 │ -- write rows, never change the schema. Local development credentials (compose network only).
>  3 │ -- The tables themselves come from scc-db/brief/schema.sql, applied by Atlas (D35); every table the
>  4 │ -- owner creates later gets the same grants automatically.
>  5 │ CREATE ROLE brief_app LOGIN PASSWORD '[REDACTED]';
>  6 │ GRANT USAGE ON SCHEMA public T … [6221 more characters]


> tool: Bash — Read personalisation and metrics

> result:   1 │ package campaign
>   2 │ 
>   3 │ import (
>   4 │ 	"crypto/sha256"
>   5 │ 	"encoding/hex"
>   6 │ 	"fmt"
>   7 │ 	"golang.org/x/text/unicode/norm"
>   8 │ 	"regexp"
>   9 │ 	"slices"
>  10 │ 	"strconv"
>  11 │ 	"strings"
>  12 │ 	"time"
>  13 │ 	"unicode/utf8"
>  14 │ )
>  15 │ 
>  16 │ // The message rules (D28), in one place; the API serves them to the editor, so the client holds no
>  17 │ // copy of them. An SMS is always exactly one SMS: standard GSM characters only, at most 160 after
>  18 │ // {{first_name}} is filled in. An email is one email: its subject at most 80.
>  19 │ 
>  20 │ // Spec is a text's limit and t … [17585 more characters]


> tool: Bash — Check containers and probe GET endpoints

> result: SERVICE               STATUS
> brief-db              Up 18 hours (healthy)
> brief-service         Up 6 minutes (healthy)
> client                Up 5 hours
> crm-db                Up 20 hours (healthy)
> lgtm                  Up 4 hours (healthy)
> mock-email-provider   Up 4 hours
> mock-sms-provider     Up 4 hours
> import vue from '@vitejs/plugin-vue'
> import ui from '@nuxt/ui/vite'
> import { fileURLToPath } from 'node:url'
> import { defineConfig } from 'vite'
> 
> export default defineConfig({
>   resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } }, // imports from the src root, never ../ … [2326 more characters]


> tool: Bash — Read sending metrics and aggregate DB counts

> result: # HELP scc_ai_call_seconds Model call latency by kind.
> # HELP scc_ai_calls_total Model calls by kind (read, rule, message) and result (ok, unusable, unavailable).
> # HELP scc_deliveries_pending Deliveries waiting to be sent (the sending queue's saturation).
> scc_deliveries_pending 150
> # HELP scc_http_request_seconds HTTP request latency by route.
> # HELP scc_http_requests_total HTTP requests by route, method and status.
> # HELP scc_plan_attempts_total Planning attempts by outcome (ready, clarify, reject, error).
> # HELP scc_plan_seconds How long a planning attempt takes.
> ---
> approved|1
> draft|19
> com … [638 more characters]


> tool: Bash — Aggregate throughput and attempt coverage per campaign

> result: 3|email|502|0|2026-12-06 10:24:39.983366+00|2026-12-06 10:24:50.68722+00
> 3|sms|445|0|2026-12-06 10:24:39.965274+00|2026-12-06 10:24:50.885016+00
> 5|email|566|566|2026-12-06 10:40:56.439455+00|2026-12-06 10:41:07.160609+00
> 7|email|502|502|2026-12-06 12:05:03.068195+00|2026-12-06 12:05:14.2469+00
> 7|sms|445|445|2026-12-06 12:05:03.087609+00|2026-12-06 12:05:15.706189+00
> 11|email|493|493|2026-12-06 14:57:05.546763+00|2026-12-06 14:57:18.526991+00
> 11|sms|439|439|2026-12-06 14:57:05.514054+00|2026-12-06 14:57:17.445229+00
> 5|email|566|14|10.7
> 7|email|502|16|11.2
> 7|sms|445|6|12.6
> 11|email|493|16|13.0
> 1 … [973 more characters]


> tool: Bash — Survey sending tests

> result: eval/
> testdb/
> acceptance_test.go  4.7K
> api_test.go  6.6K
> brief_test.go  5.3K
> campaign_test.go  10.7K
> concurrency_test.go  5.2K
> db_test.go  309B
> injection_test.go  4.2K
> library_test.go  2.2K
> planning_test.go  14.4K
> replay_test.go  3.8K
> sending_test.go  23.3K
> 29 matches in 1 files:
> 
> scc-backend/brief-service/tests/sending_test.go:29:// tables, a fresh CRM database) and the mock provider (TEST_PROVIDER_URL), r...
> scc-backend/brief-service/tests/sending_test.go:37:ThrottleRate float64       `json:"throttle_rate"`
> scc-backend/brief-service/tests/sending_test.go:70:sms, email := os.Getenv("TEST_SMS_ … [2616 more characters]


> tool: Bash — Read test setup, 429 tests, Makefile test target

> result: 	"scc/brief-service/tests/testdb"
> )
> 
> // Sending (D27), scenario by scenario, against real PostgreSQL (a fresh brief database with River's
> // tables, a fresh CRM database) and the mock provider (TEST_PROVIDER_URL), reset per test. The
> // provider counts what it delivered per idempotency key and per second: "never twice" and
> // "≤100/s per channel" are measured where they matter, at the provider.
> 
> // ---- environment -------------------------------------------------------------------------
> 
> type providerConfig struct {
> 	FailRate     float64       `json:"fail_rate"`
> 	ThrottleRate float64       `j … [9063 more characters]


> tool: Bash — List decisions and search for retry-failed

> result: 40 matches in 1 files:
> 
> DECISIONS.md:13:## D00 · Pazarlamacı az karar verir, funnel kendiliğinden kurulur
> DECISIONS.md:23:## D01 · Backend Go
> DECISIONS.md:27:## D02 · Frontend Vue + TypeScript + Bun
> DECISIONS.md:30:## D03 · Müşteri (marka) bazında mutlak izolasyon
> DECISIONS.md:40:## D04 · Kitle kuralı formatı: JSON DSL
> DECISIONS.md:46:## D05 · Testler ayrı klasörde, senaryo odaklı
> DECISIONS.md:52:## D06 · Veri: veri sahibine göre ayrı PostgreSQL server'ları, init SQL ile
> DECISIONS.md:62:## D06a · İsimlendirme: CRM dili
> DECISIONS.md:67:## D07 · Kod yapısı: parçalı ve sade
> DECISIONS.md:73:## D08 … [1028 more characters]


> tool: Bash — Search decisions for ownership text and retry endpoints

> result: 168:## D24 · Müşterinin veritabanında değişiklik yapmayız
> 173:## D25 · AI çağrı bütçesi
> 177:## D26 · Kod ilkeleri
> 186:## D27 · Gönderim kuyruğu: River (OSS)
> 200:## D28 · Bir SMS her zaman tek SMS, bir email tek email
> 209:## D29 · Kod ve paket düzeni: göreli yol yok, Bun ≥ 1.4
> 216:## D30 · Gönderimin tasarımı
> 228:## D34 · SQL'i elle yazmayız: Jet
> 234:## D35 · Şema değişikliği: Atlas (deklaratif)
> 243:## D36 · İmajlar: geliştirme ve üretim ayrı hedefler
> 250:## D37 · Uçtan uca izlenebilirlik
> 261:## D38 · Tema: tek kaynak
> 267:## D39 · Hiç kimseyi saymayan netleştirme seçeneği
> 272:## D40 · Onay dond … [2058 more characters]


> tool: Bash — Read D27, D30, D40 and round3 items

> result: ## D27 · Gönderim kuyruğu: River (OSS)
> Kullanıcının kararı (6 Aralık). Araştırma: `scc-docs/research/2026-12-06-river.md`.
> - Karar: Gönderim işleri River ile çalışır (Go, Postgres üstünde iş kuyruğu, MPL-2.0). Kendi gönderim tablomuz (`deliveries`) iş kayıtlarının yanında durur.
> - Neden River:
>   - **Transactional:** işler onayın kendi transaction'ında kuyruğa yazılır (`InsertManyTx`). Onay geri alınırsa iş de yoktur; ayrı bir outbox ve aktarıcı süreç yazmayız. Veritabanımız zaten Postgres: yeni bir altyapı (Redis, ayrı sunucu) gelmez.
>   - **Hazır sorumluluklar:** yeniden deneme ve backoff, 429 … [5987 more characters]


> tool: Bash — Check River version and planning lock

> result: 13:	github.com/jackc/pgx/v5 v5.13.0
> 15:	github.com/riverqueue/river v0.51.2
> 16:	github.com/riverqueue/river/riverdriver/riverpgxv5 v0.51.2
> 31:	golang.org/x/time v0.16.0
> 55:	github.com/riverqueue/river/riverdriver v0.51.2 // indirect
> 56:	github.com/riverqueue/river/rivershared v0.51.2 // indirect
> 57:	github.com/riverqueue/river/rivertype v0.51.2 // indirect
> river/
> river@v0.51.2/
> 	Planner    planner.Planner
> 	Audience   audience.Service
> 	Catalog    CatalogSource
> 	TenantName string
> 	Location   *time.Location   // the user's zone
> 	Clock      func() time.Time // the reference moment of every plan
> 	L … [2409 more characters]


> tool: Bash — Check River source for stop, queues, uniqueness, snooze

> result: 1129:func (c *Client[TTx]) Start(ctx context.Context) error {
> 1211:		if err := c.completer.Start(context.WithoutCancel(ctx)); err != nil {
> 1226:			workParentCtx = context.WithoutCancel(ctx)
> 1228:		workCtx, workCancel := context.WithCancelCause(workParentCtx)
> 1344:func (c *Client[TTx]) Stop(ctx context.Context) error {
> 1361:// more aggressive stop than Stop because the contexts for any in-progress jobs
> 1376:func (c *Client[TTx]) StopAndCancel(ctx context.Context) error {
> 1399:func (c *Client[TTx]) Stopped() <-chan struct{} {
> 13:3105-	producer, err := b.producerAdd(queueName, queueConfig)
> 18:311 … [2877 more characters]


> tool: Bash — Read River work context and unique states default

> result: 		// We use separate contexts for fetching and working to allow for a
> 		// graceful stop. When SoftStopTimeout is configured, the work context
> 		// is detached from the start context so that cancelling the start
> 		// context initiates a soft stop (with timeout escalation) rather than
> 		// an immediate hard stop. When SoftStopTimeout is not configured, the
> 		// work context inherits from the start context to preserve the
> 		// existing behavior where cancelling the start context is equivalent
> 		// to StopAndCancel.
> 		workParentCtx := ctx
> 		if c.config.SoftStopTimeout > 0 {
> 			workParentCtx = con … [1429 more characters]


> tool: Bash — Read error mapping, input limits, pool config

> result: 111:func (h handlers) fail(err error) error {
> 112-	if err == nil {
> 113-		return nil
> 114-	}
> 115-	var bad *planning.BadAnswerError
> 116-	var invalid *campaign.InvalidError
> 117-	switch {
> 118-	case errors.Is(err, brief.ErrInvalidText), errors.Is(err, brief.ErrFolderName), errors.As(err, &bad), errors.As(err, &invalid):
> 119-		return huma.Error422UnprocessableEntity(err.Error())
> 120-	case errors.Is(err, brief.ErrNotFound), errors.Is(err, campaign.ErrNotFound), errors.Is(err, brief.ErrFolderNotFound):
> 121-		return huma.Error404NotFound(err.Error())
> 122-	case campaign.IsBudget(err):
> 123-		return huma.E … [1893 more characters]


> tool: Bash — Final greps for locks, hooks, README claims

> result: scc-backend/brief-service/campaign/service.go:48:	// OnApproved runs in the approval's transaction after the recipients are frozen: sending
> scc-backend/brief-service/campaign/service.go:50:	OnApproved func(ctx context.Context, tx pgx.Tx, campaignID int64) error
> scc-backend/brief-service/campaign/service.go:375:	if err := s.Store.Approve(ctx, id, a, r.recipients, s.OnApproved); err != nil {
> scc-backend/brief-service/sending/sender.go:199:// EnqueueTx is the approval hook (campaign.Service.OnApproved): in the approval's transaction, one
> 9-	"scc/brief-service/observe"
> 48:| Live dashboard, metrics … [482 more characters]


### Claude · 2026-12-06 16:02

Paths: `R` = `~/Projects/InsiderCase/scc`, `B` = `R/scc-backend/brief-service`. Everything is from reading code at 3f0ca27, GETs and SELECT aggregates; nothing was modified and no tests were run.

## (a) Prior items

| # | Status | Evidence |
|---|---|---|
| 1 In-process limiter and planning lock | Not fixed, owned in text | Limiters `B/sending/sender.go:77,101,151-153`; 429 holds also in-process `:131`; planning lock `B/planning/service.go:45,56-59`. No advisory lock or replica guard anywhere. `R/DECISIONS.md:220` (D30) states the single-sender assumption. A second replica doubles the rate, and its startup sweep (`planning/service.go:279-292`) would fail the other's running plans. |
| 2 Idempotency key | Partly | Now `scc:c%d:d%d` (`B/sending/worker.go:193-195`). Both ids are bigserial (`R/scc-db/brief/schema.sql:53,92`), so they restart at 1 after a DB reset or in another environment. Stale text still says "delivery id": `sender.go:5`, `DECISIONS.md:221`. |
| 3 Accepted, write failed, consent withdrawn | Not fixed | `worker.go:120` → `finish` fails → `wait` (`:160-161`) → rerun re-reads consent `:85-92` → `skipped_no_consent`. The earlier "accepted" attempt is never consulted. |
| 4 Everything in memory, one transaction | Not fixed, now more frequent | `B/campaign/service.go:292-311,330`; one COPY `B/campaign/store.go:144`; all pending ids plus one `InsertManyTx` `sender.go:220-235`. This now also runs on every Resume (`:268`) and at boot for each sending/paused campaign before HTTP listens (`:183-189`). |
| 5 FOR UPDATE per finish | Not fixed, owned | `B/sending/delivery.go:75,93-96`; D30 `DECISIONS.md:224`. |
| 6 Graceful shutdown | Not fixed | `main.go:49,164` passes the signal context to `river.Start`, and `SoftStopTimeout` is unset (`sender.go:106-120`). In River v0.51.2 (`client.go:1216-1228`) that makes SIGTERM equal to StopAndCancel, so the deferred `Stop` at `main.go:167` drains nothing. HTTP `Shutdown` (`main.go:176-181`) is not awaited. Round 3 B11 is still open (`R/scc-docs/reviews/2026-12-06-round3/README.md:17`). |
| 7 `make test` resets the shared mocks | Still, partly mitigated | `B/tests/sending_test.go:80` resets them; cleanup `:84-88` restores defaults. `R/Makefile:44-45` points tests at the stack's own mocks. A reset wipes the dedupe memory (`R/scc-backend/mock-providers/provider/provider.go:95-101`). |
| 8 Ignored errors | Partly | `sender.go:178` is harmless (pgx surfaces the error through `CollectRows` at `:179`). `delivery.go:212` still drops the insert error; the comment at `:197` promises a metric that does not exist. New: the pending gauge ignores its error and reports 0 (`main.go:158`). |
| 9 No auth, personal data in list | Partly | No auth middleware (`B/api/routes.go:44-71`); `X-User` is trusted (`B/observe/observe.go:64`). The list returns full name and city in clear; only phone and email are masked (`B/crm/contacts.go:54-59,80`). Name search is exposed (`B/sending/list.go:36,57-58`). |
| 10 429 holds the channel | Works, with a throughput flaw | See N2. The hold is shared across workers and campaigns in one process only. It cannot deadlock (no locks held); `hold()` is a non-atomic load-then-store (`sender.go:133-138`), which is benign. Held jobs do not count snoozes (`worker.go:99-101`). Blocking other campaigns on the same channel is intended. Tested only for the provider-rate-limit case (`sending_test.go:348-363`). |
| 11 Start, states, transitions | Safe, not idempotent | Table at `B/campaign/campaign.go:55-62`. Enqueue and status change share one transaction (`sender.go:201-211,242`). A second click gets 409 (`store.go:168-169`, `B/api/handlers.go:124-126`); River uniqueness prevents duplicate jobs (`worker.go:25,31-33`). Retry-failed and retry-one were removed (`DECISIONS.md:275`), so no double-send path exists there. Stop cancels pending rows; an in-flight accepted send is still recorded as sent (`delivery.go:78-81`); remaining jobs drain as no-ops (`sender.go:284-296`). An approved campaign cannot be stopped or un-approved. |
| 12 Compose | Dev works, slow first run; prod is demo-grade | Needs only Docker and free ports 5173/3000. I estimate 4-8 minutes on a clean machine: image pulls (the Grafana LGTM image is the big one), `go install air` (`B/Dockerfile:7`), cold module download and compile at container start (`:12-15`), two `go run` mocks (`mock-providers/Dockerfile:11`), then `bun install`. The health budget is about 6 minutes (`R/docker-compose.yml:65-70`). Prod (`R/docker-compose.prod.yml`) keeps the dev passwords, Atlas `--auto-approve` (`docker-compose.yml:50`), fault-injecting mocks and the owner DB URL in the service environment (`:80`). |

## (b) New findings

- **N1 High: a provider outage longer than about two minutes permanently fails deliveries.** Eight attempts with 1s doubling to 60s and no jitter (`sender.go:58-60`, `worker.go:41-44,134-135`) total about 123s. There is no hold or circuit breaker for 5xx or timeouts, no requeue path (D40), and the campaign still ends `completed`.
- **N2 High: the hold collapses throughput against the repo's own mock.** The mock returns random 429s at 3% (`docker-compose.yml:108`, `provider.go:196`), and each one freezes the channel for at least 1s (`worker.go:122`, `provider.go:184`). I estimate a ceiling near 25/s per channel; this is not measured, since all DB data predates the commit.
- **N3 Medium: a single campaign cannot reach 100/s.** 20 workers per campaign (`sender.go:59`) plus the serialising lock gave about 37/s per channel with both channels running (campaign 11: 493 email in 13.0s, 439 SMS in 11.9s) and 53/s email-only (campaign 5: 566 in 10.7s), from `delivery_attempts`.
- **N4 Medium: campaign queues are never removed.** There is no `Queues().Remove`. `addQueue` runs before the campaign is validated (`sender.go:225` precedes `:207`), so an unauthenticated `POST /start` on any id mints a permanent producer polling every 200ms (`:118`).
- **N5 Medium: pool sizes are pgx defaults** (`main.go:69-83`). River workers, per-second UI polling and HTTP share one small pool.
- **N6 Medium: counting queries scale with table size.** The pending gauge counts across all campaigns with no status-leading index (`main.go:153-160`, `schema.sql:104`). Progress groups the whole campaign on every poll (`delivery.go:173-174`). The unfiltered list has no `(campaign_id, id)` index (`list.go:74`).
- **N7 Medium: the service holds the DB owner URL at runtime** (`B/config/config.go:19`), which undoes the `brief_app` separation (`R/scc-db/brief/init/02-roles.sql`).
- **N8 Low: our-side waits are uncapped.** Each snoozes 1s with a WARN line (`worker.go:144-147`), and a retry after a long pause can outlive a real provider's dedupe window.
- **N9 Low: the final-status metric increments even when zero rows changed** (`worker.go:163`). No metrics exist for retries, holds, limiter wait or queue age; label cardinality is fine.
- **N10 Low: personalisation edge cases.** An empty first name sends "Merhaba ," with no fallback (`B/campaign/text.go:246-255`). Over-limit text is still returned (`:270`) and the provider's 400 becomes `failed`. LIKE wildcards are unescaped (`contacts.go:88`).
- **N11 Low: `/readyz` pings databases only** (`main.go:200-208`). The mock keeps unbounded per-key maps.
- **N12 Low: `OnApproved` is dead wiring** (`campaign/service.go:48-50`, `sender.go:199`).

## (c) Well done

1. Final status and job completion in one transaction, with no transaction held across the provider call (`worker.go:152-159`).
2. Approval freeze is one conditional transaction and idempotent on double approve (`store.go:119-153`, `service.go:351,377`).
3. Exactly-once and rate are measured at the provider, including restart, duplicate jobs and lost answers (`sending_test.go:231-300,331-345`).
4. Consent is fail-closed through a column-scoped, read-only role with a 5s timeout (`worker.go:85-92`, `R/scc-db/crm/init/03-roles.sql:15-22`).
5. Lifecycle as one table applied by conditional UPDATE, with pause and queue-pause atomic (`campaign.go:55-62`, `sender.go:249-255`).

## (d) Suggested scores

- **Backend reliability: 15/20.** Exactly-once holds under crash, duplicate and lost-answer cases, and it is tested where it matters. Shutdown is still a hard cancel, outages produce unrecoverable failures, the new hold halves or worse the throughput against its own mock, and items 3-5 are untouched.
- **Architecture: 16/20.** Boundaries and dependency direction are clean (`sending → campaign, crm`), River-in-Postgres is well justified, and the single-process limit is owned in writing. Scale paths are missing (batching, shared limiter, queue cleanup, pool sizing, auth), while Atlas, LGTM, the dossier and per-delivery tracing are heavy for seven days.

## (e) Not verified

- Post-hold throughput and any runtime behaviour needing POST.
- Tests were not run.
- Clean-machine timing is an estimate.
- River `InsertManyTx` behaviour at a million rows.
- Whether the distroless non-root prod image can write to the recordings bind mount on Linux.
- A possible `pg_isready`-during-init race on first boot (`docker-compose.yml:15`).
