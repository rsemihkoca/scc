# 2026-11-29_main-session_subagent-10

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 15:53

You are a senior backend reviewer judging (a) scalability and reliability bugs and (b) whether the implementation actually fits the case's requirements. READ-ONLY: do not edit or commit. Never read `.env`.

Repo: ~/Projects/InsiderCase/scc. Read the case first: `scc-docs/Smart Campaign Composer Case.html` (requirements, tech preferences) and `scc-docs/AI Native - Software Engineer — Smart Campaign Composer Case.html` (deliverables, evaluation criteria). Then `README.md`, `DECISIONS.md`, and the latest evaluation in `scc-docs/reviews/evaluations/` (so you don't repeat fixed items).

Code: `scc-backend/brief-service` (Go; `sending/` = River queue per campaign, per-channel rate limiter at 95/s, 429 channel hold, idempotency key, consent re-check before each send; `campaign/` approval freezes recipients; `planning/` background planning attempts with Claude; `audience/` counts; `budget/` AI budget; `observe/` OTel), `scc-backend/dsl` (rule → parameterized SQL), `scc-backend/mock-providers`, `scc-db` (schemas; CRM has 10,000 contacts), tests in `scc-backend/brief-service/tests` (run with `make test` from the repo root; it takes ~1 min and needs Docker running — you may run it once).

(a) Hunt for: what breaks at 100k–1M recipients (approval freezing all recipients in one transaction, enqueueing one job per delivery, per-delivery CRM queries, progress counting queries without indexes, deliveries list pagination, memory held per campaign); the ≤100 msg/s per channel guarantee across multiple service instances; restart/crash safety (jobs lost, double send, stuck "sending"); connection pool exhaustion; unbounded goroutines; missing DB indexes for hot queries (check `scc-db/brief/schema.sql` against the queries in the stores); time zone/date-window correctness in audience rules.
(b) Case-fit: go requirement by requirement and say met / partly / not met with evidence (file:line), and anything the case asks for that is missing or contradicted (e.g. statuses, streaming, metrics, health, tests, docs, AI usage transparency).

Verify each finding by reading the code (and SQL). Report: a requirement table for (b), then verified findings for (a) with severity, file:line, concrete failure scenario, one-line fix. Distinguish real bugs from "fine for a case, note in docs". Under ~1000 words.


> tool: Bash — List repo structure and Go files

> result: .claude/
> scc-backend/
> scc-client/
> scc-db/
> scc-docs/
> scc-observe/
> .dockerignore  23B
> .env.example  192B
> .gitignore  94B
> CLAUDE.md  1.6K
> DECISIONS.md  35.3K
> DISCUSSION.md  28.1K
> LICENSE  1.2K
> Makefile  4.1K
> README.md  8.4K
> docker-compose.prod.yml  1.6K
> docker-compose.yml  6.5K
> ai-recordings/
> archive/
> journal/
> research/
> reviews/
> AI Native - Software Engineer — Smart Campaign Composer Case.html  8.9K
> Smart Campaign Composer Case.html  16.4K
> 2026-12-06-1-gpt-6.2-sol.md  23.7K
> 2026-12-06-2-fable-5.2.md  23.9K
>       96 scc-backend/brief-service/sending/provider.go
>       96 scc-backend/dsl/crm/table/e … [2564 more characters]


> tool: Bash — Read case documents as text

> result:  :root{color-scheme:light;box-sizing:border-box;padding-top:env(safe-area-inset-top,0px);padding-bottom:env(safe-area-inset-bottom,0px)}html{scroll-padding-top:env(safe-area-inset-top,0px)}body{margin:0;padding:0;font:14px -apple-system,BlinkMacSystemFont,sans-serif;background:#faf9f5;color:#141413}img{max-width:100%}[hidden]:not([hidden=until-found i]){display:none!important} 
>  Smart Campaign Composer Case (Copy) 
>  
>  
>  
>  
> /* Layout: tek sütunlu belge + geniş ekranda solda yapışkan içindekiler; kanal renkleri (SMS/Email) tek dekoratif sistem */
> :root {
>  --bg: #F5F6F8;
>  --surface: #FFFFFF;
>  --i … [18683 more characters]


> tool: Bash — Read README and brief schema

> result: # Smart Campaign Composer
> 
> A marketer writes what they want in plain words. Claude turns it into an audience rule (never SQL),
> the system counts who it reaches on each channel, writes one SMS and one email, a human approves, and
> the messages go out through a queue to mock SMS and email providers while the screen shows every
> delivery live. Insider One case.
> 
> The product idea (D00): the marketer makes as few decisions as possible. The system builds the funnel,
> the messages, the opt-out lines, the pace and the retries; it asks only what only a person can answer
> (an unclear brief, a warning to acc … [14614 more characters]


> tool: Bash — Check ai-sessions and read latest evaluation

> result: .claude/
> .git/
> scc-backend/
> scc-client/
> scc-db/
> scc-docs/
> scc-observe/
> .dockerignore  23B
> .env  125B
> .env.example  192B
> .gitignore  94B
> CLAUDE.md  1.6K
> DECISIONS.md  35.3K
> DISCUSSION.md  28.1K
> LICENSE  1.2K
> Makefile  4.1K
> README.md  8.4K
> docker-compose.prod.yml  1.6K
> docker-compose.yml  6.5K
> ls: ai-sessions: No such file or directory
> # Smart Campaign Composer — Evaluation 2
> 
> **6 December 2026 · Commit `f24d918` · 78/100** (previous: 50/100 at `9a7addb`)
> 
> **Verdict:** This is now the end-to-end composer the case asks for: brief → validated rule → counted audience → streamed SMS and email → edit … [24063 more characters]


> tool: Bash — Git log and read sending sender/worker

> result: 3f0ca27 Keyless path complete: every example brief recorded end to end with t...
> b70a4a9 Replay keys include what options were asked for and the messages they...
> 51ff481 The case end to end over HTTP without a key (brief, audience, streame...
> 706be04 Without a key the recorded message streams in pieces like the model's...
> 78d9444 Compose: brief-service has a healthcheck (/readyz; wget in dev, the b...
> 03197f6 Prompt plan-v7: a window given for a phrase covers every action in it...
> 1db662d Documents in line with the code: D03 PostgreSQL and one cell, D11 fea...
> 27592b1 D25 split: the hosted dem … [25026 more characters]


> tool: Bash — Read delivery and list code

> result:   1 │ package sending
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"errors"
>   6 │ 	"time"
>   7 │ 
>   8 │ 	pg "github.com/go-jet/jet/v2/postgres"
>   9 │ 	"github.com/jackc/pgx/v5"
>  10 │ 	"github.com/jackc/pgx/v5/pgxpool"
>  11 │ 
>  12 │ 	"scc/brief-service/briefdb"
>  13 │ 	t "scc/brief-service/briefdb/table"
>  14 │ 	"scc/brief-service/campaign"
>  15 │ 	"scc/brief-service/observe"
>  16 │ )
>  17 │ 
>  18 │ // Status is where one delivery (one contact on one channel) is. The only list of them.
>  19 │ type Status string
>  20 │ 
>  21 │ const (
>  22 │ 	Pending               Status = "pending"
>  23 │ 	Sent             … [13361 more characters]


> tool: Bash — Read approval store code and service index

> result: 5 matches in 1 files:
> 
> go.mod:15:github.com/riverqueue/river v0.51.2
> go.mod:16:github.com/riverqueue/river/riverdriver/riverpgxv5 v0.51.2
> go.mod:55:github.com/riverqueue/river/riverdriver v0.51.2 // indirect
> go.mod:56:github.com/riverqueue/river/rivershared v0.51.2 // indirect
> go.mod:57:github.com/riverqueue/river/rivertype v0.51.2 // indirect
> 100 │ 		WHERE(t.MessageVersions.CampaignID.EQ(pg.Int(id))).ORDER_BY(t.MessageVersions.Version))
> 101 │ 	out := make([]Revision, len(rows))
> 102 │ 	for i, r := range rows {
> 103 │ 		out[i] = Revision{Version: r.Version, Source: r.Source, Model: r.Model, Crea … [7297 more characters]


> tool: Bash — Read Review/Approve and crm contacts

> result: 	recipients []Recipient
> }
> 
> // Review counts the audience again and lists what approval needs accepted.
> func (s *Service) Review(ctx context.Context, id int64) (Review, error) {
> 	c, err := s.Store.Get(ctx, id)
> 	if err != nil {
> 		return Review{}, err
> 	}
> 	if c.MessageVersion == 0 {
> 		return Review{}, ErrNoMessage
> 	}
> 	vs, err := s.Store.Versions(ctx, id)
> 	if err != nil {
> 		return Review{}, err
> 	}
> 	msg := vs[len(vs)-1].Message
> 	if ps := Check(msg); len(ps) > 0 { // one SMS, one email, nothing unknown: edit first (D28)
> 		return Review{}, &InvalidError{Problems: ps}
> 	}
> 	ready, _, err := s.readyAudien … [7495 more characters]


> tool: Bash — Read main wiring and pool config

> result:  60 │ 	defer tel.Shutdown(context.WithoutCancel(ctx))
>  61 │ 	// Every line to stdout (JSON) and to the log store, each with trace_id, span_id and user.
>  62 │ 	log := slog.New(observe.LogHandler{Handler: slog.NewMultiHandler(slog.NewJSONHandler(os.Stdout, nil), tel.Logs)})
>  63 │ 	slog.SetDefault(log)
>  64 │ 	loc, err := time.LoadLocation(cfg.TimeZone)
>  65 │ 	if err != nil {
>  66 │ 		return err
>  67 │ 	}
>  68 │ 
>  69 │ 	briefDB, err := pgxpool.New(ctx, cfg.BriefDatabaseURL)
>  70 │ 	if err != nil {
>  71 │ 		return err
>  72 │ 	}
>  73 │ 	defer briefDB.Close()
>  74 │ 	crmDB, err := pgxpool.New(ctx, cfg.CRMDat … [5981 more characters]


> tool: Bash — Check pool size and timezone config

> result: docker-compose.yml:72:      BRIEF_DATABASE_URL: postgres://brief_app:brief-app-local-dev@brief-db:5432/brief?sslmode=disable
> docker-compose.yml:73:      CRM_SENDER_DATABASE_URL: postgres://crm_sender:crm-sender-local-dev@crm-db:5432/crm?sslmode=disable
> docker-compose.yml:74:      CRM_DATABASE_URL: postgres://crm_reader:crm-reader-local-dev@crm-db:5432/crm?sslmode=disable
> docker-compose.yml:80:      BRIEF_OWNER_DATABASE_URL: postgres://brief:brief-local-dev@brief-db:5432/brief?sslmode=disable # River's migrations only
> scc-backend/brief-service/config/config.go:12:	BriefDatabaseURL string        … [1664 more characters]


> tool: Bash — Find date window handling in DSL

> result: 40 matches in 6 files:
> 
> compile/compile.go:29:// now is the rule's reference moment; loc is the user's zone (dates and ages).
> compile/compile.go:30:func Audience(r rule.Rule, now time.Time, loc *time.Location) pg.SelectStatem...
> compile/compile.go:46:).WHERE(where(r, now, loc))
> compile/compile.go:51:func Recipients(r rule.Rule, now time.Time, loc *time.Location) pg.SelectStat...
> compile/compile.go:63:).WHERE(where(r, now, loc)).ORDER_BY(contacts.ID)
> compile/compile.go:67:func where(r rule.Rule, now time.Time, loc *time.Location) pg.BoolExpression {
> compile/compile.go:68:w := conditions{now: no … [2331 more characters]


> tool: Bash — Check CRM schema indexes and compile window SQL

> result: loreal/
> 01-schema.sql  2.3K
> 02-data.sql.gz  2.5M
> 03-roles.sql  1.5K
> addresses.go  5.5K
> fixed.go  6.6K
> generate.go  9.3K
> go.mod  27B
> go.sum  0B
> main.go  1.3K
> names.go  2.7K
> sqlfile.go  3.5K
> tenant.go  5.8K
> 19 matches in 2 files:
> 
> init/01-schema.sql:5:CREATE SCHEMA crm;
> init/01-schema.sql:8:CREATE TABLE crm.tenant (
> init/01-schema.sql:16:CREATE TABLE crm.contacts (
> init/01-schema.sql:26:birth_date date NOT NULL,
> init/01-schema.sql:28:signup_at  timestamptz NOT NULL
> init/01-schema.sql:30:CREATE INDEX contacts_city ON crm.contacts (city);
> init/01-schema.sql:33:CREATE TABLE crm.events (
> init/01-sch … [3635 more characters]


> tool: Bash — Consents schema and concurrency primitives

> result: CREATE INDEX contacts_city ON crm.contacts (city);
> 
> -- What contacts did.
> CREATE TABLE crm.events (
>   id           bigserial PRIMARY KEY,
>   contact_id   bigint NOT NULL REFERENCES crm.contacts (id),
>   type         text NOT NULL CHECK (type IN ('page_view', 'cart_add', 'purchase')),
>   occurred_at  timestamptz NOT NULL,
>   category     text,
>   product      text,
>   amount_minor bigint,              -- minor units of the tenant's currency
>   CHECK (type = 'page_view' OR (amount_minor IS NOT NULL AND category IS NOT NULL))
> );
> CREATE INDEX events_type_time ON crm.events (type, occurred_at);
> CREATE IND … [598 more characters]


> tool: Bash — Find in-process locks and goroutines

> result: ./planner/recording.go:19:	mu sync.Mutex
> ./planner/plannertest/scripted.go:23:	mu        sync.Mutex
> ./planning/audit.go:14:	mu       sync.Mutex
> ./planning/audit.go:20:// AttemptProgress is where a running attempt is: its step and, while options are counted, how many of
> ./planning/service.go:44:	running sync.Map // brief id -> *auditLog (or a placeholder): one planning attempt per brief at a time
> ./planning/service.go:51:// claim marks the brief as being planned; false if an attempt is already running. The attempt that
> ./planning/service.go:55:	_, busy := s.running.LoadOrStore(id, l)
> ./planning … [3224 more characters]


> tool: Bash — Read RecoverInterrupted and attempt goroutines

> result: 	}
> 	if err != nil {
> 		return View{}, err
> 	}
> 	return s.view(ctx, b)
> }
> 
> // RecoverInterrupted runs once at startup: an attempt left "planning" by a stopped process is
> // recorded as failed (the marketer can retry it), so no brief waits for an attempt that is gone.
> func (s *Service) RecoverInterrupted(ctx context.Context) error {
> 	bs, err := s.Briefs.Interrupted(ctx)
> 	if err != nil {
> 		return err
> 	}
> 	for _, b := range bs {
> 		now := s.Clock()
> 		if _, err := s.record(ctx, b, Failed{Error: "Planning this brief was interrupted (the service restarted). Try again."},
> 			planner.Answer[string]{}, now, n … [1893 more characters]


> tool: Bash — Check River snooze semantics and queue API

> result: ~/go/pkg/mod/github.com/riverqueue/river@v0.51.2
> ~/go/pkg/mod/github.com/riverqueue/river@v0.51.2/CHANGELOG.md:51:- Fixed resumable transactional checkpoints being saved again after rollback or a failed write, and first-step cursors being lost on error, snooze, or cooperative shutdown. After a successful checkpoint write, the caller's transaction owns that progress; rollback may replay earlier unpersisted steps. The Rust, JavaScript, and Java runtimes now share the applicable behavior, including preserving progress on snooze. [PR #1521](https://github.com/riverq … [3585 more characters]


> tool: Bash — Check River QueueBundle API for removal

> result: ~/go/pkg/mod/github.com/riverqueue/river@v0.51.2/client.go:3093:func (b *QueueBundle) Add(queueName string, queueConfig QueueConfig) error {
> ~/go/pkg/mod/github.com/riverqueue/river@v0.51.2/client.go:3132:func (b *QueueBundle) Remove(ctx context.Context, queueName string) error {
> ~/go/pkg/mod/github.com/riverqueue/river@v0.51.2/periodic_job.go:194:func (b *PeriodicJobBundle) Remove(periodicJobHandle rivertype.PeriodicJobHandle) {
> ~/go/pkg/mod/github.com/riverqueue/river@v0.51.2/periodic_job.go:210:func (b *PeriodicJobBundle) Remov … [595 more characters]


> tool: Bash — Check queue removal and client polling

> result: ./sending/sender.go:163:	err := s.river.Queues().Add(name, river.QueueConfig{MaxWorkers: s.cfg.WorkersPerCampaign})
> ../../scc-client/src/queries.ts:35:export function useReview(c: Ref<CampaignDetails>) {
> ../../scc-client/src/queries.ts:81:    refetchInterval: (q) => (q.state.data?.plan.outcome.status === 'planning' ? 2000 : false),
> ../../scc-client/src/api-types.ts:924:        Review: {
> ../../scc-client/src/api-types.ts:1817:                    "application/json": components["schemas"]["Review"];
> ../../scc-client/src/api.ts:23:export type Review = S['Review']


> tool: Bash — Find polling intervals in client

> result: ./queries.ts:81:    refetchInterval: (q) => (q.state.data?.plan.outcome.status === 'planning' ? 2000 : false),
> ./components/DeliveryList.vue:28:  refetchInterval: () => (props.live ? 2000 : false),
> ./components/Working.vue:9:const tick = setInterval(() => { seconds.value = Math.floor((Date.now() - started) / 1000) }, 1000)
> ./components/SendPanel.vue:18:  refetchInterval: (q) => (live(q.state.data?.status) ? 1000 : false),
> ./unread.ts:16:let timer: ReturnType<typeof setInterval> | undefined
> ./unread.ts:35:  if (!timer) timer = setInterval(poll, 3000)


> tool: Bash — List decisions and scale notes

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
> DECISIONS.md:73:## D08 … [985 more characters]


> tool: Bash — More decisions and scale/process notes

> result: DECISIONS.md:153:## D22 · AI'ın hesap verebilirliği: açık > örtük
> DECISIONS.md:160:## D23 · [owner] gönderim anında yeniden kontrol edilir (TOCTOU)
> [+15 more]
> 90:- HTTP + API sözleşmesi: Huma v2 (tipli handler'lar, istek doğrulama, OpenAPI). Canlı durum ve LLM akışı: Huma SSE.
> 109:- Örnekler ve uç durumlar arttıkça testler büyür; farklı bakış açısı için senaryolar ileride birden fazla agent'la üretilir.
> 122:- Kullanıcıya kitlenin nasıl daraldığı her kanal için bir huniyle (funnel) gösterilir: herkes → izin → her koşul; çubuklar aynı ölçekte.
> 151:- Elendi (kullanıcının kararı, 6 Aralık): ciddi bir … [2175 more characters]


> tool: Bash — Gather evidence for case requirements

> result: 4 matches in 1 files:
> 
> scc-backend/brief-service/api/routes.go:54:huma.Get(api, "/healthz", h.health, op("health", "Liveness: the process answe...
> scc-backend/brief-service/api/routes.go:55:huma.Get(api, "/readyz", h.readiness, op("readiness", "Readiness: both databa...
> scc-backend/brief-service/api/routes.go:66:mux.Handle("GET /metrics", observe.Metrics()) // Prometheus
> scc-backend/brief-service/api/routes.go:95:// line, its spans and everything it starts carry brief_id, so one id follows...
> 7 matches in 1 files:
> 
> Makefile:5:...f-gen migrate-plan dev down reset-data logs test eval crm-data ds … [2356 more characters]


> tool: Bash — Run make test once and show results

> result: ignored
> docker-ok
> exit=127
> (eval):1: command not found: timeout


> tool: Bash — Run make test and summarize results

> result: exit=2
> ok  	scc/dsl/tests	(cached)
> ok  	scc/mock-providers/tests	0.330s
> ok  	scc/brief-service/tests	(cached)
> src/components/BriefView.vue(36,15): error TS2304: Cannot find name 'useToast'.
> src/components/CampaignPanel.vue(190,7): error TS6133: 'sectionNotes' is declared but its value is never read.
> src/components/CampaignPanel.vue(234,15): error TS2304: Cannot find name 'useToast'.
> src/components/DeliveryList.vue(34,35): error TS2322: Type 'Promise<InfiniteQueryObserverResult<InfiniteData<{ next: number; rows: { attempts: number; channel: "sms" | "email"; contact_id: number; detail: string; i … [2152 more characters]


> tool: Bash — Investigate client typecheck failure cause

> result: Exit code 1
> oktest: ## dsl + brief-service tests against real PostgreSQL, then a typed build of the client
> 	docker compose up -d --wait crm-db brief-db
> 	docker compose run --rm --no-deps -w /src/dsl -e TEST_CRM_URL=$(CRM_READER) brief-service go test ./...
> 	docker compose run --rm --no-deps mock-sms-provider go test ./...
> 	docker compose up -d --wait mock-sms-provider mock-email-provider
> 	docker compose run --rm --no-deps -e TEST_DATABASE_URL=$(TEST_DB) -e TEST_CRM_URL=$(CRM_READER) -e TEST_CRM_SENDER_URL=$(CRM_SENDER) -e TEST_SMS_PROVIDER_URL=http://mock-sms-provider:8080 -e TEST_EMAIL_PROVID … [383 more characters]


> tool: Bash — Check client auto-import config

> result: public/
> src/
> .dockerignore  18B
> .gitignore  253B
> Dockerfile  622B
> auto-imports.d.ts  1.9K
> bun.lock  91.5K
> bunfig.toml  276B
> components.d.ts  5.3K
> index.html  389B
> nginx.conf  555B
> package.json  873B
> tsconfig.app.json  708B
> tsconfig.json  119B
> tsconfig.node.json  558B
> vite.config.ts  1.4K
> # Logs
> logs
> *.log
> npm-debug.log*
> yarn-debug.log*
> yarn-error.log*
> pnpm-debug.log*
> lerna-debug.log*
> 
> node_modules
> dist
> dist-ssr
> *.local
> 
> # Editor directories and files
> .vscode/*
> !.vscode/extensions.json
> .idea
> .DS_Store
> *.suo
> *.ntvs*
> *.njsproj
> *.sln
> *.sw?
> 1 matches in 1 files:
> 
> vite.config.ts:10:ui({
> Sun Dec 6 18 … [17 more characters]


> tool: Bash — Check auto-imports file and build script

> result: 1
> ok1 matches in 1 files:
> 
> package.json:8:"build": "vue-tsc -b && vite build",
> d6bbbd5 Drag a brief onto a folder (No folder included) to move it: the dragged row fades, the folder under it lights...
> 46dcd3c Back to any step: Brief and Clarify open the brief's first screen with its words and answers (change and send...
> 6a65622 Sidebar as a menu: New brief, Search, the open brief's flow (done steps checked, the next one dotted, the one...


> tool: Bash — Check tsconfig include and client volumes

> result: {
>   "extends": "@vue/tsconfig/tsconfig.dom.json",
>   "compilerOptions": {
>     "tsBuildInfoFile": "./node_modules/.tmp/tsconfig.app.tsbuildinfo",
>     "types": ["vite/client"],
>     "allowArbitraryExtensions": true,
> 
>     /* Imports: always from the src root (@/...), never ../ */
>     "paths": { "@/*": ["./src/*"] },
> 
>     /* Strictness beyond "strict" (from @vue/tsconfig) */
>     "noUncheckedIndexedAccess": true,
>     "noImplicitOverride": true,
>     "noPropertyAccessFromIndexSignature": true,
> 
>     /* Linting */
>     "noUnusedLocals": true,
>     "noUnusedParameters": true,
>     "erasableSyntaxOnly": true, … [524 more characters]


> tool: Bash — Check mock provider idempotency storage

> result: 10 matches in 1 files:
> 
> provider.go:60:DeliveredPerKey map[string]int `json:"delivered_per_key"`
> provider.go:62:PeakPerSecond   map[string]int `json:"peak_per_second"`
> provider.go:82:seen      map[string]int    // key -> requests so far
> ../../../README.md:107:- **Redacted.** The exports in `ai-sessions/` cover the work on this case. Parts that belong to other


### Claude · 2026-12-06 15:56

The core flow fits the case and the delivery guarantees hold for one process, but two things fail today: `make test` exits 2, and `ai-sessions/` is missing. The main scale risks are running a second instance and campaigns of 1M+ recipients. I ran `make test` once (DSL, mock-provider and service tests pass; the client build fails) and changed nothing.

## (b) Case fit

| Requirement | Status | Evidence |
|---|---|---|
| Claude writes the rule, the backend checks it, never raw SQL | Met | DSL pipeline; parameterised SQL in `dsl/compile/compile.go:30-63`; read-only role (`scc-db/crm/init/03-roles.sql`) |
| UI shows how many people it reaches | Met | `audience/`; counted again at review (`campaign/service.go:291-296`) |
| No message without consent on that channel | Met, one edge case (A4) | Frozen by consent at approval; checked again before each send (`sending/worker.go:85-92`, `crm/contacts.go:36-51`) |
| SMS ≤160, subject ≤80, `{{first_name}}` | Met | `campaign/text.go`; checked again at review (`service.go:277`) |
| SMS and email streamed to the screen | Met | SSE; without a key the recorded answer now streams in pieces (commit 706be04) |
| Marketer previews, edits, approves | Met | `campaign/store.go:119-154` |
| Async queue, ≤100 msg/s per channel | Met for one process only | Limiter at 95/s (`sender.go:151-153`); single process assumed in `DECISIONS.md:220` |
| Never twice, retry design | Met | UNIQUE index (`schema.sql:103`); status write and job completion in one transaction (`worker.go:152-165`); idempotency key now includes the campaign (`worker.go:193-195`, fixed) |
| Live status, metrics, health | Met | Polling, explained in D41; `/metrics`, `/healthz`, `/readyz` (`api/routes.go:54-66`) |
| JSON AI output checked; tests run with a mock LLM | Met | `planner/decode.go`, `plannertest/scripted.go` |
| `.env` / `.env.example`, seed, faulty mock providers | Met | 10k contacts; 429 with Retry-After (`mock-providers/provider/provider.go:168`) |
| `docker compose up` | Partly | Healthcheck added (78d9444); I did not start the stack |
| **`make test`** | **Not met** | Exits 2: the client step fails `vue-tsc` with `useToast` not found (`BriefView.vue:36`, `CampaignPanel.vue:234`, `library.ts:21`), because `tsconfig.app.json` only includes `src/**` and `auto-imports.d.ts` is in the client root. Also an unused `sectionNotes` (`CampaignPanel.vue:190`) and a refetch type error (`DeliveryList.vue:34`). |
| README, DECISIONS | Met | The stale entries from evaluation 2 are fixed (1db662d) |
| **`ai-sessions/`** | **Not met** | Not in the tree; the README (line 107) describes it as if it were there |
| Bonus items | Not done, declared in the README | — |

## (a) Verified findings

**A1 — High (only if you run more than one instance; fine for the case if the docs say so).** The limiter and the 429 hold live in process memory (`sender.go:101`, `sender.go:131-146`), so two replicas send about 190/s per channel. Each instance also only runs queues it added itself: at launch (`sender.go:158-168`) or for campaigns that were already sending when it started (`sender.go:172-190`). If the instance that launched a campaign dies, the campaign stays "sending" with nobody working it until some instance restarts. Separately, `RecoverInterrupted` (`planning/service.go:278-291`) runs on every start and fails planning attempts another live instance is still running. D21/D30 note the single process, but nothing enforces one replica. **Fix:** have one sender owner (a Postgres advisory-lock leader) or a shared token bucket in Postgres, and list the sending campaigns' queues on a timer rather than only at start.

**A2 — Medium-High (1M recipients).**
- Review loads every match, then all SMS first names in one array query (`campaign/service.go:291-337`). Approve runs Review again (`service.go:357`), then one COPY of all recipients in one transaction (`store.go:144`).
- Launch reads every pending id and does one `InsertManyTx` of N jobs inside the HTTP request (`sender.go:220-235`).
- The same full re-enqueue runs on every Resume (`sender.go:268`) and for every sending campaign at each process start (`sender.go:186`).
- At 2M deliveries that means long transactions, a large memory spike and slow restarts.
- **Fix:** freeze and enqueue in chunks of about 5k with a cursor, or have a "feeder" job enqueue pages.

**A3 — Medium.** Each delivery gets its own River queue (`sender.go:155-168`), and queues are never removed. `Queues().Remove` exists in River v0.51 and is unused. Every finished campaign keeps a queue poller running (every 200 ms, `sender.go:118`) until restart, and worker goroutines are 20 × active campaigns. Once waiting for the limiter takes longer than `JobTimeout` (30s), at roughly 150 or more concurrent campaigns, `Limiter.Wait` fails and jobs snooze over and over (`worker.go:102-103`). **Fix:** remove the queue on complete or stop, or use one queue per channel.

**A4 — Medium (still open from evaluation 2).** Consent is checked (`worker.go:85-92`) before anything looks at earlier accepted attempts. Scenario: the provider accepts, the finish transaction fails (`worker.go:160-161`) or the process crashes, the customer withdraws consent, and the retry writes `skipped_no_consent` for a message that actually went out. The attempt insert's error is also ignored (`delivery.go:212`), so the audit trail can be missing that call. **Fix:** if the delivery has any earlier attempt, skip the consent check and resend with the same idempotency key (the provider answers with the first result).

**A5 — Medium.** `progress` counts per channel and status over every row of the campaign (`delivery.go:173-174`), and the UI polls it every second per open tab (`SendPanel.vue:18`). The index `(campaign_id, status)` has no `channel`, so each poll reads every row from the table: likely hundreds of ms per poll at 2M rows (not measured). **Fix:** an index on `(campaign_id, channel, status)` or a counters table.

**A6 — Medium.** The `scc_deliveries_pending` gauge runs `count(*) WHERE status='pending'` across all campaigns on every scrape (`main.go:153-160`). No index starts with `status`, so it scans the whole table, and that table only grows. **Fix:** a partial index `ON deliveries(campaign_id) WHERE status='pending'`; it also helps `completeIfDoneTx` and `enqueuePendingTx`.

**A7 — Low-Medium.**
- The deliveries list orders by `id DESC` filtered by campaign (`list.go:74`) and is polled every 2s (`DeliveryList.vue:28`). Without an index on `(campaign_id, id)`, an older campaign's page walks through newer campaigns' rows or sorts its own full set.
- Person search sends up to 50,000 ids as one array (`list.go:58`).
- **Fix:** an index on `(campaign_id, id)`.

**A8 — Low (fine for the case).** Every finish takes `FOR UPDATE` on the campaign row (`delivery.go:75,93-96`), so all finishes of a campaign go one at a time. At about 190/s that is acceptable.

**A9 — Low.**
- No connection pool sizes are set (`main.go:69-83`), so pgx uses its default of max(4, CPUs). River's pollers, 20 workers per campaign, HTTP and the gauge share it, and waiting for a connection counts against `JobTimeout`.
- A pending delivery whose job is discarded stays "sending" until Resume or a restart. That happens after a panic or after `MaxAttempts` on the non-provider error branch (`worker.go:82`).
- The 429 hold is checked before `Limiter.Wait` (`worker.go:99-102`), so workers already waiting still send into a throttled channel.

**Checked and fine:**
- Crash and restart: finish and job completion in one transaction, a 2-minute rescue, and a namespaced idempotency key. A double send is possible only if the in-memory mock provider restarts, since it keeps keys in memory (`provider.go:82`).
- Indexes on the CRM's hot paths: `events_contact_type_time` and the consents primary key.
- Time windows are resolved in the user's zone (`rule/interval.go:29-69`), and "last N days" is a rolling N×24h (documented in `rule/unions.go:17`). Review and Approve recompile against the current time rather than the plan's reference time. That looks deliberate, since the "audience changed" warning covers it.

## Priorities

1. Fix `make test`: add `auto-imports.d.ts` and `components.d.ts` to the tsconfig include, and fix the two other TypeScript errors.
2. Export `ai-sessions/`.
3. Add the A5, A6 and A7 indexes.
4. Fix A4.
5. Note A1, A2 and A3 in the README as known limits beyond one process or 1M recipients.

The full test log is at `/private/tmp/claude-503/s/013429697154/scratchpad/maketest.log`.
