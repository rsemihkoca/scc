# 2026-11-29_main-session_subagent-01

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 15:57

You are helping a senior engineer evaluate a job candidate's take-home ("Smart Campaign Composer": marketer's brief -> Claude produces audience rule + SMS/email -> human approves -> queue sends to mock providers -> live dashboard; Vue + Go; deliverables: one-command `docker compose up`, `make test`, README.md, DECISIONS.md, `.env.example`, `ai-sessions/`). Your part: **tests, code quality, and whether the documents match the code** (tests+quality is 15% of the score; docs accuracy feeds the "architecture and decisions" 20%). Read the code; do not trust docs.

Repo (read-only!): ~/Projects/InsiderCase/scc at commit 3f0ca27. HARD RULES: do not modify, create, commit or push anything in the repo; never read or print `.env`; never print environment variables; do not stop/restart containers; do NOT run `make test` or `make eval` (someone else runs `make test` once — two runs would collide on the shared test database); do NOT call any API endpoint that triggers the AI or changes state (GETs to http://localhost:5173/api/... and /openapi.json are OK). Static tools that write nothing into the repo are fine if available on the host (e.g. `go vet ./...` in each Go module with GOFLAGS=-mod=mod avoided; `gofmt -l`; `wc -l`; if the Go toolchain isn't on the host, skip — do not exec into containers to run test suites; a quick `docker compose exec -T brief-service go vet ./...` or `gofmt -l .` is acceptable since it writes nothing).

Part A — tests. Inventory every test file (`scc-backend/dsl/tests`, `scc-backend/dsl/**/_test.go`, `scc-backend/brief-service/tests/*`, `scc-backend/brief-service/**/_test.go`, `scc-backend/mock-providers/**/_test.go`, `scc-db/crm/seed`, `scc-client` (any?)): count test functions per file, what layer each exercises (unit / against real Postgres / over HTTP / against the mock providers), and which case requirements each proves. Read `tests/acceptance_test.go` and `tests/replay_test.go` (new since the last evaluation) line by line: do they really drive the flow over HTTP (create brief -> campaign -> SSE generate -> edit -> review -> approve -> start -> completed) without a key, what do they assert (SSE events? provider-side max sends per idempotency key == 1? rate?), what do they skip? Previous evaluation (tests 11/15) said: no HTTP test for campaign/SSE/sending endpoints; no keyless acceptance test replaying an example to `completed`; no frontend tests; no CI; time-based assertions (sending_test.go ~343); tests reset the mock providers shared with the running stack (sending_test.go ~79-89); a failing eval case committed (scc-docs/journal/eval-plan-v7.md); eval grades only status and total. For each: fixed / partly / not, with file:line. Then judge test quality with fresh eyes: negative cases (invalid LLM JSON, over-length SMS, unknown placeholder, consent withdrawn, 429, timeouts, duplicate approval, concurrent edits), flakiness risks (sleeps, wall-clock, shared state, ordering, t.Parallel), test isolation (testdb package), how the mock LLM (planner/plannertest) is injected, whether tests assert behaviour or implementation, missing important tests. Is there any CI config (.github, .gitlab-ci)? Any lint config (golangci, eslint)?

Part B — code quality. For the Go modules (`scc-backend/dsl`, `scc-backend/brief-service`, `scc-backend/mock-providers`, `scc-db/crm/seed`): size per package (wc -l non-test, non-generated), largest files/functions, error handling style (wrapped? ignored `_ =` errors — grep for `_ = ` and `_, _ =`), context propagation, logging (slog? structured? PII in logs?), naming/readability, comments (do they say why?), dead code (`scc-docs/archive` is an archive — is anything archived still referenced?), generated code committed (jet tables, api-types.ts) and whether regeneration is checked, dependency list sanity in go.mod (pinned? anything odd), Dockerfiles (multi-stage, non-root, distroless?), `.gitignore`/`.dockerignore`, secrets committed anywhere (grep for `sk-ant`, passwords beyond the declared local-dev DB ones; report presence/location only, never print a secret value). `git log` hygiene: number of commits, message quality, time span (git log --format='%ad %s' --date=short | head/tail; count per day).

Part C — documents vs code. The previous evaluation flagged stale docs; verify each against the current tree with file:line: DECISIONS.md D03 said SQLite (should be PostgreSQL, one cell); D15 said sankey; D11 "hexagonal layers" vs D07 "feature packages"; D30 and README said approval enqueues while sending starts from POST /start (is there now a D40? does it match main.go / api/sending.go?); README said budget is "planning requests"; README did not state the eval result; CLAUDE.md described `sops` although D08 removed it; `scc-db/brief/schema.sql:38` stale comment; D25 budget 5/day default (now split local 200 / hosted 5 — check config.go, docker-compose.yml, docker-compose.prod.yml agree with README and D25); was a decision added for "polling instead of SSE on the sending page"? Then read ALL of DECISIONS.md (280 lines) and README.md and CLAUDE.md and `.claude/` (what's in there: settings, skills, hooks? are they project-specific and useful?) and list every further statement that the code contradicts or that cannot be true (check at least 12 concrete claims: e.g. "five example briefs", "29 real briefs" in make eval, "95/s", "masked" person in deliveries, "Up to 5 questions", "≤4 options", River "one queue per campaign", roles, `X-User`, ports published, model id `claude-haiku-5-5` in code/config). Does README have: setup, short architecture, a "Not done" list (is it honest and complete — e.g. does it mention no CI, no frontend tests, single-instance limiter, no auth)? Is `ai-sessions/` present (the candidate announced it is added at the very end — just report absent/present, and whether README already describes it)? Is DECISIONS.md good as a decisions doc (alternatives + reasons per decision; superseded decisions marked?) — give 3 strongest and 3 weakest entries.

Report format (concise, dense, no filler, max ~1000 words): (a) test inventory table (file, #tests, layer, what it proves); (b) prior-findings status table with evidence; (c) new findings list with severity and file:line; (d) docs-vs-code contradiction table (claim, where claimed, what the code says, file:line); (e) 4 things genuinely well done; (f) suggested score for tests+code quality out of 15, two sentences; (g) what you could not verify. Every claim needs a path:line you actually read.


> tool: Bash — List repo layout and tracked files

> result: 3f0ca27
> ok.claude/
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
> .dockerignore
> .env.example
> .gitignore
> CLAUDE.md
> DECISIONS.md
> DISCUSSION.md
> LICENSE
> Makefile
> README.md
> docker-compose.prod.yml
> docker-compose.yml
> scc-backend/.dockerignore
> scc-backend/brief-service/Dockerfile
> scc-backend/brief-service/api/campaign.go
> scc-backend/brief-service/api/dto.go
> scc-backen … [7717 more characters]


> tool: Bash — Git history summary and tool/CI presence

> result: Exit code 1
>   50 2026-12-06
>       50
> 2026-12-06 18:52:46 +0300 Keyless path complete: every example brief recorded...
> 2026-12-06 18:44:50 +0300 Replay keys include what options were asked for and...
> 2026-12-06 18:41:29 +0300 The case end to end over HTTP without a key (brief,...
> 2026-12-06 18:31:08 +0300 Without a key the recorded message streams in piece...
> 2026-12-06 18:29:35 +0300 Compose: brief-service has a healthcheck (/readyz; ...
> 2026-12-06 18:28:41 +0300 Prompt plan-v7: a window given for a phrase covers ...
> 2026-12-06 18:26:17 +0300 Documents in line with the code: D03 PostgreSQL and … [2449 more characters]


> tool: Bash — Inventory test files and Makefile

> result: scc-backend/brief-service/planner/plannertest/scripted.go       59 lines, 0 tests, 0 subtests, parallel=0, sleep=0, skip=0
> scc-backend/brief-service/tests/acceptance_test.go      112 lines, 1 tests, 0 subtests, parallel=0, sleep=0, skip=0
> scc-backend/brief-service/tests/api_test.go      183 lines, 4 tests, 1 subtests, parallel=0, sleep=0, skip=0
> scc-backend/brief-service/tests/brief_test.go      165 lines, 10 tests, 1 subtests, parallel=0, sleep=0, skip=0
> scc-backend/brief-service/tests/campaign_test.go      202 lines, 8 tests, 0 subtests, parallel=0, sleep=0, skip=0
> scc-backend/brief-service/ … [7455 more characters]


> tool: Bash — Read acceptance, replay tests and test helpers

> result:   1 │ package tests
>   2 │ 
>   3 │ import (
>   4 │ 	"bufio"
>   5 │ 	"context"
>   6 │ 	"io"
>   7 │ 	"log/slog"
>   8 │ 	"net/http"
>   9 │ 	"net/http/httptest"
>  10 │ 	"strconv"
>  11 │ 	"strings"
>  12 │ 	"testing"
>  13 │ 	"time"
>  14 │ 
>  15 │ 	"github.com/stretchr/testify/require"
>  16 │ 
>  17 │ 	"scc/brief-service/api"
>  18 │ 	"scc/brief-service/audience"
>  19 │ 	"scc/brief-service/brief"
>  20 │ 	"scc/brief-service/campaign"
>  21 │ 	"scc/brief-service/crm"
>  22 │ 	"scc/brief-service/planner"
>  23 │ 	"scc/brief-service/planner/plannertest"
>  24 │ 	"scc/brief-service/planning"
>  25 │ 	"scc/brief-service/tests/testdb"
>  2 … [15534 more characters]


> tool: Bash — Read sending tests

> result:   1 │ package tests
>   2 │ 
>   3 │ import (
>   4 │ 	"bytes"
>   5 │ 	"context"
>   6 │ 	"encoding/json"
>   7 │ 	"fmt"
>   8 │ 	"io"
>   9 │ 	"log/slog"
>  10 │ 	"maps"
>  11 │ 	"net/http"
>  12 │ 	"os"
>  13 │ 	"testing"
>  14 │ 	"time"
>  15 │ 
>  16 │ 	"github.com/jackc/pgx/v5"
>  17 │ 	"github.com/jackc/pgx/v5/pgxpool"
>  18 │ 	"github.com/riverqueue/river"
>  19 │ 	"github.com/riverqueue/river/riverdriver/riverpgxv5"
>  20 │ 	"github.com/stretchr/testify/require"
>  21 │ 
>  22 │ 	"scc/brief-service/campaign"
>  23 │ 	"scc/brief-service/crm"
>  24 │ 	"scc/brief-service/sending"
>  25 │ 	"scc/brief-service/tests/testdb"
>  26 │ )
>  27 │ … [26536 more characters]


> tool: Bash — Read api, campaign, concurrency, injection tests

> result: <persisted-output>
> Output too large (31.5KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bsr2ed1uz.txt
> 
> Preview (first 2KB):
>   1 │ package tests
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"encoding/json"
>   6 │ 	"errors"
>   7 │ 	"io"
>   8 │ 	"log/slog"
>   9 │ 	"net/http"
>  10 │ 	"net/http/httptest"
>  11 │ 	"strconv"
>  12 │ 	"strings"
>  13 │ 	"testing"
>  14 │ 	"time"
>  15 │ 
>  16 │ 	"github.com/jackc/pgx/v5/pgxpool"
>  17 │ 
>  18 │ 	"scc/brief-service/api"
>  19 │ 	"scc/brief-service/audience"
>  20 │ 	"scc/ … [1622 more characters]


> tool: Bash — List test functions with their leading comments

> result: === brief-service/tests/api_test.go
> 88-	return res.StatusCode
> 91:func TestOverviewCountsOnlyGrantedConsents(t *testing.T) {
> 103-	}
> 106:func TestCreateThenReadBrief(t *testing.T) {
> 130-	}
> 133:func TestBadRequestsAreRejected(t *testing.T) {
> 162-	}
> 165:func TestHealthAndReadiness(t *testing.T) {
> === brief-service/tests/campaign_test.go
> 22-var optionsJSON = `{"sms":["Son şans: sepetin %30 indirimle seni bekliyor!","{{first_name}}, %30 indirim bugün bitiyor.","` + strings.Repeat("uzun ", 40) + `"],
> 23-"emails":[{"subject":"Son şans","body":"Merhaba {{first_name}}"},{"subject":"%30 bitiyor","body":" … [9624 more characters]


> tool: Bash — Read HTTP, campaign and concurrency tests in detail

> result: // istanbul: a scripted AI that reads every brief as clear and writes city in [İstanbul].
> func istanbul() *plannertest.Scripted {
> 	return &plannertest.Scripted{
> 		Reads: []plannertest.Script{{JSON: `{"status":"ready","questions":[],"reason":"","feedback":{"mapped":[],"assumptions":[],"unmapped":[],"content":[]}}`}},
> 		Rules: []plannertest.Script{{JSON: `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["İstanbul"]}],"channels":[]}`}},
> 	}
> }
> 
> func newServer(t *testing.T) *httptest.Server {
> 	t.Helper()
> 	briefs := newStore(t)
> 	reader := crm.NewReader(tinyCRM(t))
> 	log := slog.Ne … [12902 more characters]


> tool: Bash — Read eval test, cases, and docs tree listing

> result:   1 │ //go:build eval
>   2 │ 
>   3 │ // Package eval runs the brief cases against the REAL model (costs money; needs ANTHROPIC_API_KEY):
>   4 │ //
>   5 │ //	make eval
>   6 │ //
>   7 │ // Each case says what the planner must do with a brief: ready (and, where known, the exact audience
>   8 │ // on the seeded CRM), clarify, or reject. Every prompt version must pass every case (D13). The
>   9 │ // result table is written to scc-docs/journal/eval-<prompt version>.md.
>  10 │ package eval
>  11 │ 
>  12 │ import (
>  13 │ 	"context"
>  14 │ 	"encoding/json"
>  15 │ 	"fmt"
>  16 │ 	"golang.org/x/sync/errgroup"
>  17 │ 	"io … [5989 more characters]


> tool: Bash — Check eval journals, recordings and replay code

> result: scc-docs/journal/eval-plan-v3.md:1:# Prompt eval: plan-v3
> scc-docs/journal/eval-plan-v3.md:3:Model claude-haiku-5-5, CRM as of 2026-12-05T20:28:12Z. 2026-12-05T22:13:07Z
> scc-docs/journal/eval-plan-v3.md:11:| L06 | ready (1140) | ready | 1122 | FAIL | spent more than 5000 TRY between 10 Dec 2025 20:28 and 5 Dec 2026 20:28 |
> scc-docs/journal/eval-plan-v3.md:14:| L09 | ready (703) | ready | 654 | FAIL | city is Ankara, İzmir; gender is female; aged 36 or older |
> scc-docs/journal/eval-plan-v3.md:34:**24 / 26 passed.**
> scc-docs/journal/eval-plan-v5.md:1:# Prompt eval: plan-v5
> scc-docs/journal/eval- … [6107 more characters]


> tool: Bash — Run gofmt and go vet per module, check eval journal history

> result: [redacted: another project]


> tool: Bash — Identify what changed the recordings file

> result: scc-docs/ai-recordings/2026-12-06.jsonl | 2 ++
>  1 file changed, 2 insertions(+)
>  6 Ara 2026 Paz UTC 15:58:56
> 4 matches in 2 files:
> 
> docker-compose.prod.yml:10:- ./scc-docs/ai-recordings:/ai-recordings # recorded AI answers are still kep...
> docker-compose.yml:76:AI_RECORDINGS_DIR: /ai-recordings
> docker-compose.yml:88:- ./scc-docs/journal:/scc-docs-journal # make eval writes its result table here
> docker-compose.yml:89:- ./scc-docs/ai-recordings:/ai-recordings # every AI answer, kept outside the...


> tool: Bash — Measure code size per package and largest files

> result: == scc-backend/dsl
> rule=562 issue=77 pipeline=277 llmschema=160 validate=575 catalog=79 .=1975 compile=217 
> == scc-backend/brief-service
> observe=370 briefdb=74 audience=360 campaign=1110 guard=87 brief=546 config=32 planner=1066 planning=987 dossier=118 crm=323 budget=64 sending=924 api=693 .=7206 
> == scc-backend/mock-providers
> sms=6 provider=402 email=6 .=414 
> == scc-db/crm/seed
> .=1978 
> 
> tests:
>     2859 total
> generated:
>     1718 total
> 2137
>     2677 total
>      401 scc-client/src/components/CampaignPanel.vue
>      166 scc-client/src/components/BriefView.vue
>      155 scc-client/src/components/Tex … [1054 more characters]


> tool: Bash — Grep for ignored errors, background contexts, panics, TODOs

> result: ## ignored errs
> (eval):1: no matches found: --include=*.go
> ## bg ctx
> (eval):1: no matches found: --include=*.go
> ## panic/fatal
> (eval):1: no matches found: --include=*.go
> ## TODO
> (eval):1: no matches found: --include=*.go
> ## fmt.Errorf %w count / errors.New / bare return err
> (eval):1: no matches found: --include=*.go
> 
> (eval):1: no matches found: --include=*.go
>        0
>     6980 total
> 226
> Σ 989


> tool: Bash — Grep for ignored errors, background contexts, panics, TODOs

> result: Exit code 1
> (eval):1: defining function based on alias `g'
> (eval):1: parse error near `()'


> tool: Bash — Grep for ignored errors, contexts, panics, logging style

> result: ## ignored errs
> scc-backend/mock-providers/provider/provider.go:246:	_, domain, _ := strings.Cut(to, "@")
> scc-backend/brief-service/crm/contacts.go:94:	rows, _ := c.db.Query(ctx, sql, args...)
> scc-backend/brief-service/crm/crm.go:78:		rows, _ := r.db.Query(ctx, sql, args...)
> scc-backend/brief-service/crm/crm.go:125:		rows, _ := tx.Query(ctx, sql, args...)
> scc-backend/brief-service/planning/service.go:79:	l, _ := s.claim(b.ID) // a new brief: nobody else knows its id yet
> scc-backend/brief-service/planning/service.go:90:	raw, _ := MarshalOutcome(Planning{Since: now.UTC(), Progress: AttemptProgre … [3906 more characters]


> tool: Bash — Read config and main

> result:  1 │ // Package config is the service's configuration: one typed struct, read from the environment
>  2 │ // once, in main. A missing required value stops the service at start, not at first use.
>  3 │ package config
>  4 │ 
>  5 │ import (
>  6 │ 	"time"
>  7 │ 
>  8 │ 	"github.com/caarlos0/env/v11"
>  9 │ )
> 10 │ 
> 11 │ type Config struct {
> 12 │ 	BriefDatabaseURL string        `env:"BRIEF_DATABASE_URL,required"`      // owner of the brief database
> 13 │ 	CRMSenderURL     string        `env:"CRM_SENDER_DATABASE_URL,required"` // read-only role that may read first names (D28)
> 14 │ 	CRMDatabaseURL   string        … [11812 more characters]


> tool: Bash — Read compose files and ignore files

> result:   1 │ # The whole system on this machine: `docker compose up` (or `make dev`).
>   2 │ # Only the web UI is published: http://localhost:5173
>   3 │ #
>   4 │ #   client --/api--> brief-service --owns-----------> brief-db (PostgreSQL)
>   5 │ #                                  --reads (crm_reader)--> crm-db (PostgreSQL)
>   6 │ #
>   7 │ # Each database loads its scc-db/<db>/init/*.sql once, when its volume is empty.
>   8 │ # The CRM data (scc-db/crm/init/02-data.sql.gz) is generated by scc-db/crm/seed: `make crm-data`.
>   9 │ # Hot reload: saving a .go file rebuilds brief-service in seconds; the web page u … [9542 more characters]


> tool: Bash — Read Dockerfiles, go.mod files, package.json

> result: Exit code 1
> === scc-backend/brief-service/Dockerfile
>  1 │ # Built from scc-backend (the Go workspace: brief-service + dsl). Two targets:
>  2 │ #   dev  — Go toolchain + air; the source is bind-mounted and rebuilt on change (docker compose).
>  3 │ #   prod — the service binary alone on a distroless, non-root base (deploy).
>  4 │ 
>  5 │ # air, built once in its own stage: its module and build caches stay out of the dev image.
>  6 │ FROM golang:1.27-alpine AS air
>  7 │ RUN go install github.com/air-verse/air@v1.67.4
>  8 │ 
>  9 │ FROM golang:1.27-alpine AS dev
> 10 │ COPY --from=air /go/bin/air /usr/local/b … [5589 more characters]


> tool: Bash — Search for committed secrets (locations only) and read role SQL

> result: sk-ant in tracked files:
> in history:
> 0
> env tracked?
> .env.example
> 
> password-ish:
> CLAUDE.md:12:## Secret'lar
> CLAUDE.md:13:Agent secret değerini görmez: `.env` içeriğini okumaz, yazdırmaz.
> DECISIONS.md:32:- Karar: her marka kendi hücresinde (cell) çalışır. Kod ve mantık her hücrede aynıdır; veri, volume, ağ ve secret gibi kaynaklar t0 anında, yani hücre aya
> DECISIONS.md:75:- Karar: Her şey git'te yazılı. Manuel operasyon yok; her işlem script'li (Makefile, compose). Her şey bir agent tarafından okunabilir, denetlenebilir, ça
> DISCUSSION.md:13:- ✅ **SSOT:** her bilginin tek kaynağı var. Niyetin tek … [4803 more characters]


> tool: Bash — Read README, CLAUDE.md and schema comment

> result:   1 │ # Smart Campaign Composer
>   2 │ 
>   3 │ A marketer writes what they want in plain words. Claude turns it into an audience rule (never SQL),
>   4 │ the system counts who it reaches on each channel, writes one SMS and one email, a human approves, and
>   5 │ the messages go out through a queue to mock SMS and email providers while the screen shows every
>   6 │ delivery live. Insider One case.
>   7 │ 
>   8 │ The product idea (D00): the marketer makes as few decisions as possible. The system builds the funnel,
>   9 │ the messages, the opt-out lines, the pace and the retries; it asks only what only a … [11534 more characters]


> tool: Bash — Read DECISIONS.md first half

> result:   1 │ # DECISIONS
>   2 │ 
>   3 │ Kilitlenmiş kararlar. Tartışılan maddeler `DISCUSSION.md`'de durur, kilitlenince buraya taşınır.
>   4 │ Her karar şu formatta yazılır: karar, gerekçe, değerlendirilen alternatifler.
>   5 │ 
>   6 │ Yol gösteren ilke (mail, madde 3):
>   7 │ > "Yalnızca gereksinimleri karşılayan değil, beklenmeyen durumlarda da kontrollü ve öngörülebilir davranan bir sistem."
>   8 │ 
>   9 │ Ürün yaklaşımı (D00, aşağıda): pazarlamacıya en az kararı aldırıp funnel'ı olabildiğince otomatik kurmak.
>  10 │ 
>  11 │ ---
>  12 │ 
>  13 │ ## D00 · Pazarlamacı az karar verir, funnel kendiliğinden kurulur … [13248 more characters]


> tool: Bash — Read DECISIONS.md second half

> result: 140 │ - Bir brief'ten tek kampanya çıkar (`UNIQUE(brief_id)`); ikinci oluşturma mevcut kampanyayı döner.
> 141 │ - Kitle hiçbir zaman önceki bir hesaplamadan alınmaz: her plan ve onay anında kural CRM'e karşı yeniden sayılır (izinler, şehirler, davranışlar değişir). Onayda yeniden sayılan sonuç dondurulur (D17); ekranda planlamadaki sayıyla farkı gösterilir.
> 142 │ 
> 143 │ ## D20 · Aynı kişiye aynı gün başka kampanya: engel yok
> 144 │ Case'e göre değerlendirildi (6 Aralık): case'in kuralı "aynı kişiye aynı mesaj iki kez gitmez"; frekans sınırı istemiyor.
> 145 │ - Karar: Aynı mesajın iki kez gitmemes … [20987 more characters]


> tool: Bash — Verify sending defaults, rate limiter, routes, X-User

> result: ## sending.Default
> sending/sender.go:58:var Default = Config{RatePerSecond: 100, RequestTimeout: 5 * time.Second, MaxAttempts: 8, Backoff: time.Second,
> sending/sender.go-59-	MaxBackoff: time.Minute, MaxSnoozes: 20, PausePoll: time.Second, WorkersPerCampaign: 20,
> sending/sender.go-60-	JobTimeout: 30 * time.Second, RescueAfter: 2 * time.Minute}
> sending/sender.go-61-
> sending/sender.go-62-// Contacts reads a contact's name, address and consent right before a send (crm.Contacts).
> sending/sender.go-63-type Contacts interface {
> sending/sender.go-64-	Reach(ctx context.Context, contactID int64, channel … [5997 more characters]


> tool: Bash — Verify doc claims: stale terms, raw SQL, budget

> result: ## sankey/sqlite/sops/hexagon in docs
> DECISIONS.md:60:- Alternatifler: SQLite dosyası (kullanıcı istemedi); her açılışta veri basan seed container'ı (veri repoda görünmez, her ortamda yeniden üretil
> DECISIONS.md:75:- Karar: Her şey git'te yazılı. Manuel operasyon yok; her işlem script'li (Makefile, compose). Her şey bir agent tarafından 
> DECISIONS.md:80:- Karar: Tek ortam bu Mac (docker compose, hot reload). [paas] ve uzak ortamlar kullanılmıyor. Tek repo `rsemihkoca/scc`. A
> ## raw SQL in non-test go
> scc-backend/brief-service/briefdb/any.go:8:	return pg.RawBool(col.TableName()+"."+col.Name()+ … [3832 more characters]


> tool: Bash — Check client examples, question limits, masking, variables

> result: ## validate lists
> scc-backend/dsl/validate/validator.go:31:var SchemaChecks = []Validator{
> scc-backend/dsl/validate/validator.go:42:var SemanticChecks = []Validator{
> ## examples in client
> scc-client/src/components/NewBrief.vue
> scc-client/src/components/EmailPreview.vue
> scc-client/src/components/NewBrief.vue-28-
> scc-client/src/components/NewBrief.vue-29-// Starting points; each shows a different kind of filter the data supports. A click sends it.
> scc-client/src/components/NewBrief.vue:30:const examples = [
> scc-client/src/components/NewBrief.vue-31-  "Son 30 günde sepetine ürün ekleyip alışveriş … [3740 more characters]


> tool: Bash — Check recorded answers cover the five example briefs

> result: 737 errors: 8
> Son 30 günde sepetine ürün ekleyip alışv {('read', 'exact', False, ''): 22, ('rule', 'exact', False, ''): 22, ('read', 'exact', True, ''): 12, ('message', 'exact', False, ''): 9, ('options', 'exact', False, ''): 2, ('options', 'exact', False, 'Make them shorter.'): 1, ('options', 'exact', False, 'Make them more urgen'): 1, ('options', 'exact', False, 'Make them friendlier'): 1}
> Ankara ve İzmir'deki 35 yaş ve üzeri kad {('read', 'exact', False, ''): 8, ('rule', 'exact', False, ''): 8, ('read', 'exact', True, ''): 3, ('message', 'exact', False, ''): 4, ('options', 'exact', False, ' … [1367 more characters]


> tool: Bash — Read-only GET checks of docs, overview, OpenAPI and published ports

> result: Exit code 7
> docs 200
> {"tenant":{"id":"loreal","name":"L'Oréal","sector":"cosmetics","currency":"TRY"},"contacts":10000,"sms_granted":7043,"email_granted":7972,"events":{"page_view":123730,"cart_add":36356,"purchase":21649}}
> 
> openapi 200
> 27 paths
> ['/api/b/{uid}', '/api/briefs', '/api/briefs/{id}', '/api/briefs/{id}/answers', '/api/briefs/{id}/campaign', '/api/briefs/{id}/dossier', '/api/briefs/{id}/folder', '/api/briefs/{id}/replan', '/api/briefs/{id}/undo', '/api/campaigns/{id}', '/api/campaigns/{id}/approve', '/api/campaigns/{id}/deliveries', '/api/campaigns/{id}/generate', '/api/campaigns/{i … [982 more characters]


> tool: Bash — Read sending worker and sending API handlers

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
>  23 │ // queued twice while its job exi … [11657 more characters]


> tool: Bash — Inspect log statements, panic recovery, error mapping, timeouts

> result: ./planning/attempt.go:90:			s.Log.Error("attempt", "brief", b.ID, "err", err)
> ./planning/attempt.go:117:		s.Log.Error("attempt failed", "brief", b.ID, "cause", causeText[f.cause], "err", f.err)
> ./planning/attempt.go:143:			s.Log.WarnContext(ctx, "brief not restated: shown with its answers instead", "brief", b.ID, "err", err)
> ./planning/attempt.go:167:	s.Log.Info("planned", "brief", b.ID, "version", b.Version, "status", o.Status(), "model", model, "ms", rec.DurationMS)
> ./planning/attempt.go:245:		s.Log.Warn("reading rejected", "attempt", attempt, "problems", in.Problems)
> ./planning/attempt.go:2 … [4349 more characters]


> tool: Bash — Check background goroutine handling and Launch

> result:      1	
>      2	// plan runs one planning attempt on the brief's latest version and records it. With Background
>      3	// set, it returns at once with the brief as it is ("planning", with its progress) and the attempt
>      4	// runs on; readers follow it by reading the brief.
>      5	func (s *Service) plan(ctx context.Context, b brief.Brief, known []knownRule) (View, error) {
>      6		audit := &auditLog{progress: AttemptProgress{Step: "reading"}}
>      7		s.running.Store(b.ID, audit) // this attempt holds the brief now; readers see its progress
>      8		if !s.Background {
>      9			defer s.running.C … [3656 more characters]


> tool: Bash — Check stale approval-enqueue comments, archive references, polling

> result: scc-backend/brief-service/campaign/service.go:48:	// OnApproved runs in the approval's transaction after the recipients are frozen: sending
> scc-backend/brief-service/campaign/service.go:50:	OnApproved func(ctx context.Context, tx pgx.Tx, campaignID int64) error
> scc-backend/brief-service/campaign/service.go:375:	if err := s.Store.Approve(ctx, id, a, r.recipients, s.OnApproved); err != nil {
> scc-backend/brief-service/sending/sender.go:199:// EnqueueTx is the approval hook (campaign.Service.OnApproved): in the approval's transaction, one
> scc-backend/brief-service/planning/attempt.go:97:	ctx, canc … [1332 more characters]


> tool: Bash — Get true git history statistics

> result: 156
>    1 2026-12-01
>   12 2026-12-02
>   13 2026-12-03
>    1 2026-12-04
>    4 2026-12-05
>  125 2026-12-06
>    6 [owner]
>  150 rsemihkoca
> 12-01 22:41 Initial commit
> 12-02 19:29 Walking skeleton: Go /api/health, Vue health page, compose for [paas]
> 12-02 19:48 DISCUSSION: [paas] app, tunnel domain, proxy blocker
> 12-02 19:53 DISCUSSION: tunnel live via Traefik on 8443
> 12-02 19:55 DISCUSSION: step 2 questions (data layer + seed)
> 12-02 20:26 SQLite data layer, migrations, deterministic seed for three brands, overview page
> 12-06 12:02 Huma: spend limit only on AI operations, health/readiness in the … [1652 more characters]


> tool: Bash — Inspect the plan-v7 eval commit

> result: [redacted: another project]


> tool: Bash — Read mock provider tests and DSL test scaffolding

> result: package tests
> 
> import (
> 	"bytes"
> 	"encoding/json"
> 	"fmt"
> 	"net/http"
> 	"net/http/httptest"
> 	"testing"
> 	"time"
> 
> 	"scc/mock-providers/provider"
> )
> 
> // The mock must behave like a provider the sender cannot trust, but never deliver twice.
> 
> // providers is one SMS and one email provider, as two services.
> type providers struct {
> 	sms, email *httptest.Server
> 	p          map[string]*provider.Provider
> }
> 
> func server(t *testing.T, cfg provider.Config, clock func() time.Time) (providers, *provider.Provider) {
> 	t.Helper()
> 	ps := providers{p: map[string]*provider.Provider{}}
> 	start := func(ch provider.Chann … [3109 more characters]


> tool: Bash — Check which endpoints and negative paths tests reach

> result: tests/acceptance_test.go:86:	require.Equal(t, 200, call(t, srv, "POST", "/api/campaigns/"+cid+"/start", "", nil))
> tests/brief_test.go:12:	"scc/brief-service/budget"
> tests/brief_test.go:152:// D25: the AI budget is counted in the database; the request after the limit is refused.
> tests/brief_test.go:157:	day := budget.New(db, 2, 50, time.UTC)
> tests/brief_test.go:160:	var over *budget.ExceededError
> tests/brief_test.go:163:	month := budget.New(db, 9, 3, time.UTC)
> ## message retry tests
> 22:var optionsJSON = `{"sms":["Son şans: sepetin %30 indirimle seni bekliyor!","{{first_name}}, %30 indirim bugün … [2205 more characters]


> tool: Bash — Verify client import and strictness claims; confirm repo untouched

> result: scc-client/tsconfig.app.json:11:    /* Strictness beyond "strict" (from @vue/tsconfig) */
> scc-client/tsconfig.app.json:12:    "noUncheckedIndexedAccess": true,
> scc-client/tsconfig.app.json:13:    "noImplicitOverride": true,
> scc-client/tsconfig.app.json:14:    "noPropertyAccessFromIndexSignature": true,
>        0
>  M scc-docs/ai-recordings/2026-12-06.jsonl


### Claude · 2026-12-06 16:02

All findings are from reading the tree at 3f0ca27 plus `gofmt -l`, `go vet` on the host and three read-only GETs; `make test` and `make eval` were not run, so nothing here is observed test behaviour.

One thing to know first: `scc-docs/ai-recordings/2026-12-06.jsonl` became modified (+2 lines) during my session. I wrote nothing to the repo; the running stack mounts that tracked file read-write (`docker-compose.yml:89`), so any AI call through the app dirties the git tree.

## (a) Test inventory
88 test functions plus 1 eval behind a build tag; no `t.Parallel`, no skips outside the eval.

| File | # | Layer | Proves |
|---|---|---|---|
| `dsl/tests/golden_test.go` | 4 | real CRM Postgres | 14 golden rules give known audiences; hash stability; operator semantics |
| `dsl/tests/pipeline_test.go` | 4 | unit | bad rules rejected at the right stage and code; all issues reported together |
| `dsl/tests/readonly_test.go` | 4 | unit + PG role | SELECT only with bound values; no jet `Raw`; role cannot write or read PII |
| `dsl/tests/snapshot_test.go`, `window_test.go` | 2, 3 | unit | LLM schema and wire snapshots; calendar windows, leap day |
| `mock-providers/tests/provider_test.go` | 6 | HTTP (httptest) | idempotency, deterministic faults, 429 + Retry-After, rate limit, lost answers |
| `brief-service/tests/api_test.go` | 4 | HTTP + PG | brief create/read, 400/404/405/422 table, health and readiness |
| `tests/acceptance_test.go` | 1 | HTTP + PG + mock providers | whole flow to `completed` |
| `tests/replay_test.go` | 3 | unit (temp dir) | record then replay for the exact call only; streamed replay; options per request |
| `tests/sending_test.go` | 17 | PG + River + mock providers | once-only, retries, 429, rate, consent recheck, pause/stop, restart, lost jobs |
| `tests/planning_test.go`, `concurrency_test.go` | 10, 5 | service + PG, scripted AI | clarify rounds, one retry on invalid rule, guard, busy lock, stale version |
| `tests/campaign_test.go` | 8 | unit + real CRM | 160/80 limits, GSM-7, variables, edit, duplicate approval, freeze |
| `tests/injection_test.go`, `brief_test.go`, `library_test.go` | 6, 10, 1 | unit / PG | guard, delimiter escape, lifecycle, budget, folders |
| `tests/eval/eval_test.go` | 1 | real model (`//go:build eval`) | 29 cases |
| `scc-db/crm/seed`, `scc-client` | 0, 0 | none | client gets only `vue-tsc` + build (`Makefile:50`) |

**Acceptance test, line by line** (`tests/acceptance_test.go:31-92`):
- It drives everything over HTTP with a scripted AI and no key: brief 201 `audience_ready` (:59), campaign (:65), SSE generate (:67), review (:73), approve (:81), start (:86), `completed` (:88).
- It asserts SSE event names only: a `text` event exists and the last is `done` (:68-69).
- It asserts consent-aware recipients, 3 SMS and 2 email (:74-75), zero provider requests before start (:85), 5 accepted and `MaxPerKey == 1` (:90-91).
- It skips message edit, options, pause/resume/stop, progress/deliveries/attempts, the SSE error path, rate, and the committed recordings.

**Replay tests** (`tests/replay_test.go`) record into `t.TempDir()` only. Nothing loads `scc-docs/ai-recordings`, so the README's keyless claim for the five examples is untested. Statically, all five example briefs (`scc-client/src/components/NewBrief.vue:30-36`) do have read, rule, message and options records at HEAD.

## (b) Prior findings

| Finding | Status | Evidence |
|---|---|---|
| No HTTP test for campaign/SSE/sending | Partly | happy path only, `acceptance_test.go:65-86`; no HTTP test for edit, options, pause, stop, deliveries |
| No keyless acceptance to `completed` | Partly | reaches `completed` with a scripted AI (`:44-46`), not by replaying a committed example |
| No frontend tests | Not fixed | `scc-client/package.json:6-10` has no test script |
| No CI | Not fixed | no `.github`, no `.gitlab-ci.yml`, no golangci or eslint config |
| Time-based assertions | Not fixed | `sending_test.go:315`, `:343`; sleeps at `:432-438`, `:456-468`, `:480` |
| Tests reset shared providers | Not fixed | `sending_test.go:79-88`, with the comment "shared with the running stack" |
| Failing eval case committed | Fixed | `eval-plan-v7.md:37` now 29/29 (commit 03197f6) |
| Eval grades only status and total | Not fixed | `eval_test.go:104` |

## (c) New findings
- **Medium — dead approval hook.** `campaign/service.go:48-50` still declares `OnApproved`, but `main.go:124-135` never sets it. Stale comments follow at `sending/sender.go:199-200` and `sending_test.go:124`, `:512`.
- **Medium — shared-provider race.** `acceptance_test.go:85` asserts zero provider requests, and `sending_test.go:298`, `:412`, `:423` assert exact counts, against the running stack's providers. A dev-stack send during `make test` breaks them.
- **Medium — replay key ignores prompt version and catalog** (`planner/replay.go:61-64`). plan-v5 and v6 answers replay under v7.
- **Medium — prompt changed without a version bump.** Commit 03197f6 edits `planner/prompt.go` and overwrites `eval-plan-v7.md`, against D13 (`DECISIONS.md:108`).
- **Medium — no `recover` anywhere.** The background planning goroutine (`planning/attempt.go:87`) runs DSL code that panics on "unreachable" branches (`dsl/compile/compile.go:117-205`); one panic would kill the service.
- **Low — late error check.** The `sending.New` error is checked after a gauge is registered (`main.go:152-163`).
- **Low — startup errors unwrapped** (`main.go:52-83`); 13 `%w` in the whole backend.
- **Low — clock bypassed.** `time.Now()` is used despite the injected clock (`sending/worker.go:99`, `:105`, `:122`).
- **Low — `require` inside a goroutine** (`concurrency_test.go:43`).
- **Low — formatting.** `gofmt -l` flags `scc-db/crm/seed/fixed.go` and `tenant.go`; imports are unsorted in `sending/worker.go:7` and `eval_test.go:16-21`; `config/config.go:22` is a 300-character line.
- **Low — generated code unchecked.** `api-types.ts` matches the live OpenAPI today (27/27 paths), but `make test` never verifies it or the jet tables.
- **Low — floating image tag** `nginx-unprivileged:alpine` (`scc-client/Dockerfile:15`).
- **Low — git hygiene.** 156 commits, 125 on the last day; median subject length 158 characters, max 502, bodies empty.
- **Untested paths.** AI over-length SMS retry (`campaign/service.go:182`), budget 429 over HTTP, concurrent approvals, double start.

## (d) Docs vs code

| Claim | Where | Code says |
|---|---|---|
| Jobs are queued in the approval's transaction | `DECISIONS.md:190` (D27) | queued at `POST /start` (`api/sending.go:30`, `sender.go:241`); D30 and D40 (`:218`, `:272`) are correct |
| All endpoints in one file `api/routes.go` | `DECISIONS.md:69` (D07) | four files: `routes.go`, `campaign.go:51`, `library.go:43`, `sending.go:27` |
| "Live status and LLM stream: Huma SSE" | `DECISIONS.md:90` (D11) | sending page polls (`SendPanel.vue:18`); D41 (`:278`) says so |
| No remote environments, [paas] unused | `DECISIONS.md:80` (D09) | D25 and D36 describe a hosted demo and deploy (`:175`, `:248`) |
| Test folder `scc-backend-brief/tests/` | `DECISIONS.md:48` | path is `scc-backend/brief-service/tests` |
| Budget counts planning attempts | `schema.sql:42`, `budget/budget.go:1` | also messages and options (`campaign/service.go:164`, `options.go:60`) |
| "Only the web UI is published" | `docker-compose.yml:2`, `CLAUDE.md:17` | Grafana on 3000 too (`docker-compose.yml:131`); README:28-29 is right |
| `BriefDatabaseURL` is "owner of the brief database" | `config/config.go:12` | it is `brief_app` (`docker-compose.yml:72`) |
| Provider env `TEST_PROVIDER_URL` | `sending_test.go:29` | `TEST_SMS_PROVIDER_URL` / `TEST_EMAIL_PROVIDER_URL` (`:70`) |
| Person "(masked)" | `README.md:48` | phone and email masked, full name and city shown (`crm/contacts.go:80`) |
| River UI as a reason for River | `DECISIONS.md:192` | not in compose, no `riverui` or `rivertest` anywhere |
| Structure list | `CLAUDE.md:16` | omits `dsl`, `mock-providers`, `scc-observe` |

**Fixed since last time:** D03 (`DECISIONS.md:30-38`), sankey gone, D11 feature packages (`:95`), D40 and D41 added, `sops` gone from CLAUDE.md, README budget wording (`README.md:25-27`), and the D25 split agrees across `config.go:25-26`, `docker-compose.yml:78-79` and `docker-compose.prod.yml:14-15`.

**Claims that hold:** five examples, 29 eval cases, 95/s (`sender.go:152`), 5 questions / 4 options / 2 rounds (`planner/planner.go:32-34`), one queue per campaign (`sender.go:155`), `X-User` (`observe/observe.go:64`), model id (`config.go:16`), 10,000 contacts, 8 attempts and 20 snoozes (`sender.go:58-59`).

**README gaps:**
- It still does not state the eval result (`README.md:33`, `:98` only link to the journal).
- "Not done" has two bullets (`README.md:102-103`): no login, no scheduling. It omits no CI, no frontend tests, the single-process limiter and channel hold, no lint, and the untested committed recordings.
- `ai-sessions/` is absent, but `README.md:105-114` already describes it as present.
- `.claude/` holds only a gitignored `worktrees/` directory: no settings, skills or hooks.

**DECISIONS.md as a decisions doc:** it is in Turkish, has no D31–D33, and superseded text is edited in place rather than marked.
- Strongest: D23 (TOCTOU with a worked example), D30 (the 95/s margin found by a test), D21 (Restate rejected with research).
- Weakest: D01 ("team preference"), D02 (no alternatives), D27 (contradicts D40, cites unused River UI).

## (e) Well done
1. "Never twice" and the rate limit are measured at the provider (`sending_test.go:240`, `:341`), with kill/restart and lost-job scenarios (`:475-510`).
2. Every delivery outcome is enumerated in one place and the final status commits with the job (`sending/worker.go:46-58`, `:152-159`).
3. Read-only is enforced in three tested layers, and PII is separated by column grants (`dsl/tests/readonly_test.go`, `scc-db/crm/init/03-roles.sql`).
4. Each test gets a fresh database built from the production schema file (`tests/testdb/testdb.go:33-76`); logs carry ids only, images are distroless non-root, no secrets in tree or history.

## (f) Score: 12/15
The backend suite is behaviour-first and now reaches `completed` over HTTP without a key, and the Go code is small, vetted and readable. It loses points for no CI or lint, no frontend tests, wall-clock assertions against providers shared with the running stack, and the unreplayed committed recordings.

## (g) Not verified
- Whether the suite passes or flakes, since I did not run it.
- That keyless replay of the five examples works at runtime (static key coverage only).
- The image sizes in D36.
- Whether `claude-haiku-5-5` is a valid API model id; it is consistent in code and recordings.
- The jet tables against the live schema.
- Client code quality beyond a typed-strictness spot check: no `any` or `@ts-ignore` outside generated types.
