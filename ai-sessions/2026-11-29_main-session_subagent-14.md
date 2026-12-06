# 2026-11-29_main-session_subagent-14

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 17:23

You are helping a senior engineer evaluate a candidate's solution to a take-home case ("Smart Campaign Composer" for Insider One: Vue frontend, Go backend, Claude API; brief -> audience rule + SMS/email -> human approval -> queue -> mock providers -> live status). I am writing evaluation 4 at commit 1612348. Your part: **tests + code quality (15%), documentation, decisions consistency, case deliverables, AI-tooling guidance files**. Read code and docs, not commit messages; cite path:line for everything.

Hard rules: repository is at ~/Projects/InsiderCase/scc . READ-ONLY: do not modify, create, commit or push anything. NEVER read or print `.env` (you may read `.env.example`), never print environment variables. Do NOT run `make test`, `make eval`, `docker compose` or anything that changes state (I run `make test` myself). No POSTs to the running service. `go vet ./...` is NOT allowed if it writes caches into the repo — prefer pure reading; `git log`, `git show`, `git diff 3f0ca27..1612348`, grep, wc are fine. Use absolute paths.

The case's deliverables (the contract): GitHub repo; `docker compose up` one-command setup including seed data and mock provider; `make test`; README.md (setup + short architecture summary; "list what you could not finish in the README"); DECISIONS.md (important decisions, alternatives, reasons); `ai-sessions/` (Claude session exports, secrets/personal data removed) — NOTE: `ai-sessions/` is announced as "added at the very end" and login/users are announced as not done; report their state but they are known; `.env.example` with ANTHROPIC_API_KEY. Tests must run without a real API key using a mock LLM. Bonus (optional): scheduled sending, A/B variants, content by user's language, CI pipeline. The mail also asks: project structure understandable by another developer or AI coding agent; README/docs current and correct; AI-tool guidance (CLAUDE.md, rules, skills, hooks) project-specific and really supporting the project; documented commands actually work; out-of-scope items and known limits stated transparently.

Read first:
- ~/Projects/InsiderCase/scc/scc-docs/reviews/evaluations/2026-12-06-3-fable-5.2.md and 2026-12-06-3-gpt-6.2-sol.md (evaluation 3 at commit 3f0ca27). Main job: check ITEM BY ITEM whether each tests/docs/deliverables TODO and finding was really fixed at HEAD.
- README.md, DECISIONS.md (all ~304 lines: list every decision id and flag any that contradict the code or each other; especially D27, D30, D40, D41, D44, D45 and anything numbered above D41), DISCUSSION.md (skim; flag items marked open that matter), scc-docs/journal/rounds.md (work log: skim the latest rounds and "decisions taken without asking"), scc-docs/reviews/README.md and round folders (were earlier review findings recorded as fixed really fixed? spot-check 5), CLAUDE.md, .claude/ contents, Makefile, docker-compose.yml, docker-compose.prod.yml, Dockerfiles, .env.example, .gitignore, .dockerignore, LICENSE, .github/ (CI?), all test files under scc-backend/brief-service/tests/, scc-backend/dsl/tests/, scc-backend/mock-providers/tests/, and any client tests.

Evaluation-3 items to verify (fixed / partly / not fixed, with evidence):
1. `make test` exit 2 at the client typed build — read Makefile + the client files named in eval 3 and say whether it looks fixed (I run it myself). Does `make test` use `-count=1` or can results be cached? Does it need Docker/the running stack? What exactly does it run?
2. README "Not done" incomplete (no CI, no client tests, single-process limiter, no manual retry, stopped campaign final) and eval result not stated; "person (masked)" overstated — now? Is every README claim true at HEAD? Check each row of the "What it does" table and "Run it" claims against code (e.g. model id `claude-haiku-5-5` matches config; 13 email variables; the README "AI sessions" section describes `ai-sessions/` as present — does the folder exist?). List every false or stale statement.
3. D27 stale (jobs queued in the approval's transaction; River UI) — fixed?
4. Test that replays the five committed example recordings end to end (tests/replay_test.go) — exists? What does it assert? Is the prompt version in the replay key?
5. No CI (.github/workflows?).
6. Client unit tests.
7. Wall-clock assertions in tests against providers shared with the running stack (tests/sending_test.go) — still? Any flaky patterns (sleep-based waits, shared global state, test order dependence)?
8. CLAUDE.md thin (26 lines), structure line omits dsl / mock-providers / scc-observe; `.claude/` has no settings/skills/hooks — now?
9. Acceptance test (tests/acceptance_test.go): what does it cover, does it include an edit step, negative paths?
10. docker compose first start: default images compile at start (estimated 4–8 min cold)? healthchecks, depends_on conditions, seed loading, migrations (Atlas), does `docker compose up` work with NO .env file at all (env_file required? variable interpolation defaults?) — reason from the compose file. Ports published. Does anything in compose write into the repo (e.g. ai-recordings bind mount making a tracked file dirty)?
11. Stack weight for a 7-day case (Atlas, LGTM, dossier, per-delivery traces) vs "avoid unnecessary complexity".

Also assess: test inventory (count tests per suite, what behaviours are covered: consent, limits 160/80, idempotency, rate limit, retries, 429, concurrency/duplicate requests, invalid LLM output, repair round, SQL-injection/hostile rule input, negative scenarios), what important behaviour has NO test (e.g. D44 saturation pause, D45 cross-campaign dedup, Claude HTTP adapter, guard, shutdown), code quality (ignored errors `_ =`, TODO/FIXME, dead code, naming, package boundaries/import direction, generated code committed, file sizes, comments quality, archive folder in repo), secrets hygiene in the git tree (grep tracked files for things that look like API keys `sk-ant-`, tokens, real emails/phones in scc-docs/ai-recordings — report presence only, never print a secret value), and whether the 249 tracked files include junk.

Report back (Markdown, concise but complete): (a) table of the 11 items: status + path:line evidence; (b) table of every case deliverable + mail point 4/5/6 expectation: done/partial/missing/contradicts with evidence; (c) list of false/stale statements in README/DECISIONS/CLAUDE.md with path:line; (d) test inventory + gaps; (e) new findings with severity and path:line; (f) decisions worth crediting ("good, because ...") and questionable ones ("why this and not X?"), 5-8 total, covering D-entries not about sending internals (architecture, DB split, DSL, Atlas, observability, polling vs SSE, budget); (g) suggested score for tests+code quality out of 15 (evaluation 3 gave 10) and a view on architecture-and-decisions out of 20 (eval 3: 17), short justification; (h) what you could not verify. Do not write any files; your final message is the report.


> tool: Bash — Show recent commits and tracked file list

> result: 1612348 README: the eval's current result (29/30 with plan-v8, the open case ...
> 6c23bdd The same message never reaches a person twice across campaigns (the c...
> 33df556 429: a saturated channel waits 1, 5, 10 minutes, then sending pauses ...
> 4ab6a35 Evaluation 3 fixes (Fable 79, GPT 84 saved)
> b500d2f Evaluation 3 (Fable 5.2, deep review at 3f0ca27): 79/100; recordings ...
> 0377320 Fixes from three parallel reviews (security, UI, scale/case-fit)
> 3f0ca27 Keyless path complete: every example brief recorded end to end with t...
> b70a4a9 Replay keys include what options were asked for and the messag … [9993 more characters]


> tool: Bash — List tracked docs files and evaluation sizes

> result: "scc-docs/AI Native - Software Engineer \342\200\224 Smart Campaign Composer Case.html"
> scc-docs/Smart Campaign Composer Case.html
> scc-docs/ai-recordings/2026-12-06.jsonl
> scc-docs/ai-recordings/plans-2026-12-06.jsonl
> scc-docs/archive/README.md
> scc-docs/archive/scc-backend/cmd/gateway/main.go
> scc-docs/archive/scc-backend/cmd/server/main.go
> scc-docs/archive/scc-backend/cmd/server/main_test.go
> scc-docs/archive/scc-backend/go.mod
> scc-docs/archive/scc-backend/go.sum
> scc-docs/archive/scc-backend/internal/api/campaigns.go
> scc-docs/archive/scc-backend/internal/api/campaigns_test.go
> scc-docs/archive/sc … [4100 more characters]


> tool: Bash — Read evaluation 3 (Fable)

> result: [redacted: another project]


> tool: Bash — Read evaluation 3 (GPT)

> result: <persisted-output>
> Output too large (41.9KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bf2amnkpt.txt
> 
> Preview (first 2KB):
> # Smart Campaign Composer — Evaluation 3
> 
> **6 December 2026 · Commit `3f0ca27` · 84/100**  
> Previous evaluations: **78/100** at `f24d918`, **50/100** at `9a7addb`.
> 
> **Verdict: advance to the technical interview.** This is now a credible end-to-end submission, with a substantially better keyless reviewer path. I would not sign off on three stronger claims: that the marke … [1608 more characters]


> tool: Bash — Extract tests/docs findings from GPT evaluation 3

> result: 1:# Smart Campaign Composer — Evaluation 3
> 8:**Verification.** I read both case documents, the active source, the work log, the earlier evaluations and the review tables. An offline Node check matched all five start-screen examples to recorded message paths, including the loyalty example’s **first** answer, and found all 20 quick-action fixture keys for those paths. I also verified **10,000 contacts, 181,735 events, and 20,000 consent rows** in the compressed seed. This was a fixture check, not a run of the app. An offline frozen Bun install in a scratch copy failed because required packages w … [17178 more characters]


> tool: Bash — Read README, CLAUDE.md, Makefile, check folders

> result:   1 │ # Smart Campaign Composer
>   2 │ 
>   3 │ A marketer writes what they want in plain words. Claude turns it into an audience rule (never SQL),
>   4 │ the system counts who it reaches on each channel, writes one SMS and one email, a human approves, and
>   5 │ the messages go out through a queue to mock SMS and email providers while the screen shows every
>   6 │ delivery live. Insider One case.
>   7 │ 
>   8 │ The product idea (D00): the marketer makes as few decisions as possible. The system builds the funnel,
>   9 │ the messages, the opt-out lines, the pace and the retries; it asks only what only a … [17293 more characters]


> tool: Bash — Read compose files, env example, ignore files

> result:   1 │ # The whole system on this machine: `docker compose up` (or `make dev`).
>   2 │ # Only the web UI is published: http://localhost:5173
>   3 │ #
>   4 │ #   client --/api--> brief-service --owns-----------> brief-db (PostgreSQL)
>   5 │ #                                  --reads (crm_reader)--> crm-db (PostgreSQL)
>   6 │ #
>   7 │ # Each database loads its scc-db/<db>/init/*.sql once, when its volume is empty.
>   8 │ # The CRM data (scc-db/crm/init/02-data.sql.gz) is generated by scc-db/crm/seed: `make crm-data`.
>   9 │ # Hot reload: saving a .go file rebuilds brief-service in seconds; the web page u … [9799 more characters]


> tool: Bash — Read Dockerfiles, tsconfig, package.json, license

> result:  1 │ # Built from scc-backend (the Go workspace: brief-service + dsl). Two targets:
>  2 │ #   dev  — Go toolchain + air; the source is bind-mounted and rebuilt on change (docker compose).
>  3 │ #   prod — the service binary alone on a distroless, non-root base (deploy).
>  4 │ 
>  5 │ # air, built once in its own stage: its module and build caches stay out of the dev image.
>  6 │ FROM golang:1.27-alpine AS air
>  7 │ RUN go install github.com/air-verse/air@v1.67.4
>  8 │ 
>  9 │ FROM golang:1.27-alpine AS dev
> 10 │ COPY --from=air /go/bin/air /usr/local/bin/air
> 11 │ WORKDIR /src/brief-service
> 12 │ CMD ["air … [5863 more characters]


> tool: Bash — Check client build fixes and diff stat since eval 3

> result:   queryFn: ({ pageParam }) => api.deliveries(props.campaignId, filter, pageParam),
>   initialPageParam: 0,
>   getNextPageParam: (last) => (last.next > 0 ? last.next : undefined),
>   refetchInterval: () => (props.live ? 2000 : false),
> })
> const rows = computed(() => list.data.value?.pages.flatMap((p) => p.rows) ?? [])
> 
> // The next page loads by itself when the list is scrolled near its end (no "More" to click).
> const scroller = ref<HTMLElement>()
> useInfiniteScroll(scroller, async () => { await list.fetchNextPage() }, {
>   distance: 200,
>   canLoadMore: () => !!list.hasNextPage.value && !list.isFetchi … [5728 more characters]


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
>  13 │ ## D00 · Pazarlamacı az karar verir, funnel kendiliğinden kurulur … [18055 more characters]


> tool: Bash — Read DECISIONS.md second half

> result: 170 │ - Karar: CRM müşterinindir. Ona yalnızca okuma yetkisiyle bağlanırız; index, tablo, view ya da başka bir şema değişikliği yapmayız ve sorgularımızın belirli index'lere güvenmesini varsaymayız. Seed'deki index'ler yalnızca bizim yerel kopyamız içindir.
> 171 │ - Sonuç: Performans gerektiğinde çözüm bizim tarafımızdadır (sorgu sayısını azaltmak, tek okuma anında toplamak, sonuçları kendi veritabanımızda tutmak), müşterinin şemasında değil.
> 172 │ 
> 173 │ ## D25 · AI çağrı bütçesi
> 174 │ Kullanıcının kararı (6 Aralık).
> 175 │ - Karar: Yayındaki demo (sahibinin anahtarı, `docker-compose.prod.yml`) … [20379 more characters]


> tool: Bash — List test functions and file sizes

> result: 112 brief-service/tests/acceptance_test.go
> 183 brief-service/tests/api_test.go
> 165 brief-service/tests/brief_test.go
> 202 brief-service/tests/campaign_test.go
> 143 brief-service/tests/concurrency_test.go
> 12 brief-service/tests/db_test.go
> 92 brief-service/tests/examples_test.go
> 92 brief-service/tests/injection_test.go
> 65 brief-service/tests/library_test.go
> 320 brief-service/tests/planning_test.go
> 101 brief-service/tests/replay_test.go
> 673 brief-service/tests/sending_test.go
> 132 brief-service/tests/eval/eval_test.go
> 119 brief-service/tests/testdb/testdb.go
> 74 dsl/tests/crm_test.go
> 92 dsl/tests/gol … [9414 more characters]


> tool: Bash — Read sending tests part 1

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
>  13 │ 	"slices"
>  14 │ 	"testing"
>  15 │ 	"time"
>  16 │ 
>  17 │ 	"github.com/jackc/pgx/v5"
>  18 │ 	"github.com/jackc/pgx/v5/pgxpool"
>  19 │ 	"github.com/riverqueue/river"
>  20 │ 	"github.com/riverqueue/river/riverdriver/riverpgxv5"
>  21 │ 	"github.com/stretchr/testify/require"
>  22 │ 
>  23 │ 	"scc/brief-service/campaign"
>  24 │ 	"scc/brief-service/crm"
>  25 │ 	"scc/brief-service/sending"
>  26 │ 	"scc/brief-service/tests/testd … [19630 more characters]


> tool: Bash — Read sending tests part 2, acceptance, examples, replay tests

> result: 400 │ 	require.NoError(t, s.Start(ctx))
> 401 │ 	t.Cleanup(func() { s.Kill(ctx) })
> 402 │ 	p := e.waitFinal(s, id, 10*time.Second)
> 403 │ 	require.Equal(t, 5, p.SMS.SkippedNoConsent)
> 404 │ 	require.Equal(t, 15, p.SMS.Sent)
> 405 │ 	require.Equal(t, 20, p.Email.Sent, "the email consent was kept")
> 406 │ 	st := e.stats()
> 407 │ 	for _, d := range e.deliveryIDs(id, sending.SkippedNoConsent) {
> 408 │ 		require.Zero(t, st.DeliveredPerKey[key(id, d)], "delivery %d reached the provider", d)
> 409 │ 	}
> 410 │ }
> 411 │ 
> 412 │ func TestUnusableAddressesAreSkipped(t *testing.T) {
> 413 │ 	e := newSendEnv(t, reliable, n … [27261 more characters]


> tool: Bash — File sizes and read worker.go

> result: Σ 9554
> 9 briefdb/any.go
> 12 tests/db_test.go
> 27 planner/schema.go
> 33 config/config.go
> 50 planner/restate.go
> 52 planner/measured.go
> 59 planner/plannertest/scripted.go
> 62 planning/audit.go
> 64 budget/budget.go
> 65 briefdb/briefdb.go
> 65 tests/library_test.go
> 70 planner/message.go
> 77 api/sending.go
> 78 planner/claude.go
> 79 planning/answers.go
> 87 guard/guard.go
> 87 planner/recording.go
> 88 planner/options.go
> 92 tests/examples_test.go
> 92 tests/injection_test.go
> 94 api/library.go
> 96 sending/provider.go
> 97 campaign/campaign.go
> 99 api/dto.go
> 100 planner/decode.go
> 101 tests/replay_test.go
> 109 campaign/options … [12002 more characters]


> tool: Bash — Read sender.go

> result:   1 │ // Package sending messages a campaign's frozen recipients (D17) through the SMS/email provider.
>   2 │ //
>   3 │ // Every delivery row is one River job (D27): River queues, retries, snoozes and rescues; what River
>   4 │ // cannot guarantee is ours and lives here:
>   5 │ //   - never twice: UNIQUE(campaign, contact, channel) on the rows, the delivery id as the provider's
>   6 │ //     idempotency key, the row marked sent and the job completed in one transaction, and a job whose
>   7 │ //     row is already final does nothing;
>   8 │ //   - at most RatePerSecond messages per channel, for all ca … [22777 more characters]


> tool: Bash — Read main.go and config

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
>  20 │  … [14021 more characters]


> tool: Bash — Read replay, recording, prompt version, delivery store

> result:   1 │ package planner
>   2 │ 
>   3 │ import (
>   4 │ 	"bufio"
>   5 │ 	"context"
>   6 │ 	"encoding/json"
>   7 │ 	"fmt"
>   8 │ 	"os"
>   9 │ 	"path/filepath"
>  10 │ 	"slices"
>  11 │ 	"strings"
>  12 │ 	"time"
>  13 │ )
>  14 │ 
>  15 │ // Replay answers from recorded model answers (D18) instead of calling the model: without an API key,
>  16 │ // `docker compose up` still plans every brief that was ever recorded (the start screen's examples,
>  17 │ // the eval cases) with the model's real answers. A brief never recorded is "AI unavailable".
>  18 │ // Answers are matched on the exact call: kind, brief text, final round … [14086 more characters]


> tool: Bash — Summarize recordings by call and prompt version

> result:  M scc-docs/ai-recordings/2026-12-06.jsonl
> scc-docs/ai-recordings/2026-12-06.jsonl 964 lines, bad 0 ['at', 'brief', 'call', 'current', 'duration_ms', 'error', 'final_round', 'model', 'problems', 'prompt_version', 'raw', 'request']
>    ('message', 'plan-v6', 'claude-haiku-5-5') 12
>    ('message', 'plan-v7', 'claude-haiku-5-5') 10
>    ('message', 'plan-v8', 'claude-haiku-5-5') 9
>    ('options', 'plan-v6', 'claude-haiku-5-5') 1
>    ('options', 'plan-v7', 'claude-haiku-5-5') 23
>    ('options', 'plan-v8', 'claude-haiku-5-5') 29
>    ('read', 'plan-v5', 'claude-haiku-5-5') 41
>    ('read', 'plan-v6', 'claude- … [1037 more characters]


> tool: Bash — Scan tracked files for secret-like patterns (counts only)

> result: --- key-like patterns (file:count only)
> --- sk-ant mentions
> --- emails in ai-recordings (domains only)
> --- phones in ai-recordings
> scc-docs/ai-recordings/2026-12-06.jsonl:0
> scc-docs/ai-recordings/plans-2026-12-06.jsonl:0
> --- emails across tracked non-seed text (domains)
>    3 @example.com
> --- tracked env-like / junk
> .env.example
> scc-client/src/assets/tenant-logo.png
> scc-db/crm/init/02-data.sql.gz
> scc-docs/journal/round4-sankey.jpg
> --- password/token assignments outside compose


> tool: Bash — Check key mentions, TODO markers, ignored errors

> result: .env.example:1
> DISCUSSION.md:1
> Makefile:1
> README.md:2
> docker-compose.yml:1
> scc-backend/brief-service/api/handlers.go:1
> scc-backend/brief-service/config/config.go:1
> scc-backend/brief-service/main.go:2
> scc-backend/brief-service/planner/planner.go:1
> scc-backend/brief-service/planning/attempt.go:1
> scc-backend/brief-service/tests/campaign_test.go:2
> scc-backend/brief-service/tests/eval/eval_test.go:3
> scc-db/crm/seed/loreal/tenant.json:1
> scc-docs/Smart Campaign Composer Case.html:1
> scc-docs/archive/scc-backend/cmd/server/main.go:2
> scc-docs/archive/scc-backend/internal/planner/planner.go:1
> scc-docs/ar … [2339 more characters]


> tool: Bash — Check options guard, recover, sending API, eval cases

> result: [redacted: another project]


> tool: Bash — Check recover, guard in options, 404 mapping, masking, X-User

> result: scc-backend/brief-service/planning/attempt.go:91:			if p := recover(); p != nil {
> 	Text     string   `json:"text" doc:"in standard SMS characters, as it would be stored"`
> 	Problems []string `json:"problems" doc:"what approval would refuse (too long…); empty when it is fine"`
> }
> 
> type EmailAlternative struct {
> 	Subject  string   `json:"subject"`
> 	Body     string   `json:"body"`
> 	Problems []string `json:"problems"`
> }
> 
> // Alternatives asks the AI for options that follow request ("" asks for fresh ones).
> func (s *Service) Alternatives(ctx context.Context, id int64, request string) (alt Alternatives … [4254 more characters]


> tool: Bash — Skim DISCUSSION.md open items

> result: 262 DISCUSSION.md
> 238 scc-docs/journal/rounds.md
> 28 scc-docs/reviews/README.md
> 37 scc-docs/reviews/2026-12-06-audience-qa/README.md
> 18 scc-docs/reviews/2026-12-06-code-simplicity/README.md
> 19 scc-docs/reviews/2026-12-06-round3/README.md
> 46 scc-docs/reviews/evaluator.md
> 9 scc-db/README.md
> 9 scc-docs/archive/README.md
> Σ 666
> 5:✅ anlaştık, kilitlenebilir · 🟡 tartışılıyor / yorum bekliyor · ⏳ bekliyor / sonraya · ❌ elendi · 🔒 kilitlendi · ❓ cevap bekleyen soru
> 18:- ✅ **CI sadece kalite kapısı:** CI deploy yapmaz. (h28)
> 25:- ✅ Frontend Vue (case şartı) + TypeScript + Bun. UI bileşenleri Nuxt UI (Vue … [5954 more characters]


> tool: Bash — Skim work log headings and latest rounds

> result: 13 matches in 1 files:
> 
> scc-docs/journal/rounds.md:1:# Rounds after v0
> scc-docs/journal/rounds.md:7:## Setup (before round 1)
> scc-docs/journal/rounds.md:14:## Round 1 — prompt-injection defences, UI clipping
> scc-docs/journal/rounds.md:30:## Round 2 — no nulls: a typed DSL and closed unions end to end
> scc-docs/journal/rounds.md:69:## Round 3 — planning flow and guard (Fable's review)
> scc-docs/journal/rounds.md:85:## Round 4 — sankey with the filters as stages (owner's request)
> scc-docs/journal/rounds.md:104:## Round 5 — prompt regression against the real model (D13, second loop)
> scc-docs/journa … [8851 more characters]


> tool: Bash — Check journal freshness and reviews README

> result: b3a9d49 12-06 12:55 Sending: River queue per campaign, one rate limiter per channel (95/s), consent and address read ...
> 614ba30 12-06 12:41 D34 Jet everywhere: generated brief-db tables (make brief-gen), briefdb runner, brief/campaign/bu...
> 9199e65 12-06 12:29 Message stage UI: streamed generation into SMS/email previews, CodeMirror editor (· ¶, placeholde...
> 163
> 1612348 12-06 19:40
> 90
> # Review rounds
> 
> Every round: who reviewed, what they were given, what they found, what was fixed. Reports stay as
> written by the reviewer; the round's README holds the status of each finding.
> 
> | Round | Date | … [3596 more characters]


> tool: Bash — Spot-check B10 and audience QA findings table

> result: [redacted: another project]


> tool: Bash — Find sleep/timing patterns in tests; read test DB helper

> result: brief-service/tests/campaign_test.go:22:var optionsJSON = `{"sms":["Son şans: sepetin %30 indirimle seni bekliyor!","{{first_name}}, %30 indirim bugün bitiyor.","` + strings.Repeat("uzun ", 40) + `"],
> brief-service/tests/concurrency_test.go:139:	require.Eventually(t, func() bool {
> brief-service/tests/examples_test.go:27:var examples = []string{
> brief-service/tests/examples_test.go:35:var optionButtons = []string{"", "Make them shorter.", "Make them more urgent.", "Make them friendlier and warmer."}
> brief-service/tests/planning_test.go:173:var vipRules = rules(when("5.000 TL üzeri", spend5000), … [4378 more characters]


> tool: Bash — Check provider reset semantics and provider tests

> result: 22:// PORT. Unset values take Default. Tests change it at runtime with POST /reset.
> 23-func config() Config {
> 24-	cfg := Default
> 25-	num(&cfg.FailRate, "FAIL_RATE")
> 26-	num(&cfg.ThrottleRate, "THROTTLE_RATE")
> 27-	num(&cfg.TimeoutRate, "TIMEOUT_RATE")
> 28-	dur(&cfg.RetryAfter, "RETRY_AFTER")
> 29-	dur(&cfg.MaxLatency, "MAX_LATENCY")
> 30-	dur(&cfg.TimeoutDelay, "TIMEOUT_DELAY")
> 31-	if v, err := strconv.Atoi(os.Getenv("RATE_LIMIT")); err == nil {
> 32-		cfg.RateLimit = v
> 33-	}
> 34-	if v, err := strconv.ParseUint(os.Getenv("SEED"), 10, 64); err == nil {
> 35-		cfg.Seed = v
> 36-	}
>  56 │ 	json.NewDecoder(res. … [4272 more characters]


> tool: Bash — Read provider limits and planning/concurrency/campaign tests

> result: scc-backend/mock-providers/provider/channels.go:34:	if n := septets(r.Text); n > 160 || !gsm7Only(r.Text) {
> scc-backend/mock-providers/provider/channels.go:35:		return "", errors.New("one SMS only: at most 160 standard (GSM-7) characters")
> scc-backend/mock-providers/provider/channels.go:40:const gsm7 = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?" +
> scc-backend/mock-providers/provider/channels.go:43:// septets: € ^ { } [ ] ~ | \ take two of an SMS's 160.
> scc-backend/mock-providers/provider/channels.go:44:func septets(s string) int {
> scc-backend/mock-providers/provider/ch … [9755 more characters]


> tool: Bash — Check claim/release code, options guard tests, planning recover

> result: scc-backend/brief-service/tests/concurrency_test.go:23:	entered, release chan struct{}
> scc-backend/brief-service/tests/concurrency_test.go:36:	g := gate{Model: ai, entered: make(chan struct{}), release: make(chan struct{})}
> scc-backend/brief-service/tests/concurrency_test.go:121:	g := gate{Model: ai, entered: make(chan struct{}), release: make(chan struct{})}
> scc-backend/brief-service/planning/service.go:52:// starts takes the claim over (plan), so a release only frees a claim that started nothing.
> scc-backend/brief-service/planning/service.go:59:func (s *Service) release(id int64, l *auditLog … [7391 more characters]


> tool: Bash — Check client size, tests, polling, conflict handling, examples

> result: 83 library.ts
> 96 components/DeliveryList.vue
> 99 api.ts
> 101 components/Questions.vue
> 107 queries.ts
> 128 components/BriefLibrary.vue
> 129 components/SendPanel.vue
> 148 components/ReviewPanel.vue
> 155 components/TextEditor.vue
> 166 components/BriefView.vue
> 436 components/CampaignPanel.vue
> 2158 api-types.ts
> src/queries.ts:25:    refetchInterval: (q) => (q.state.data?.kind === 'some' && q.state.data.value.campaign.status === 'draft' ? 5000 : false),
> src/queries.ts:57:      if (e instanceof ApiError && e.status === 409) {
> src/queries.ts:87:    refetchInterval: (q) => (q.state.data?.plan.outcome.status = … [2369 more characters]


> tool: Bash — Count message variables, check routes, sub-READMEs, sizes

> result: 19:{{first_name}}
> 5 matches in 1 files:
> 
> scc-backend/brief-service/campaign/text.go:75:// BodyVariables are the email body's variables, in the order the editor offe...
> scc-backend/brief-service/campaign/text.go:78:var BodyVariables = []struct {
> scc-backend/brief-service/campaign/text.go:138:out := make([]string, len(BodyVariables))
> scc-backend/brief-service/campaign/text.go:139:for i, v := range BodyVariables {
> scc-backend/brief-service/campaign/text.go:173:for _, v := range BodyVariables {
> 5 matches in 1 files:
> 
> scc-backend/brief-service/api/routes.go:19:"scc/brief-service/dossier"
> scc-backen … [1463 more characters]


> tool: Bash — Check archived credentials presence, body variables, DSL safety tests

> result: scc-docs/archive/scc-backend/internal/identity/identity.go:2
> DISCUSSION.md:2
> scc-docs/archive/scc-backend/internal/gateway/gateway_test.go:1
> scc-docs/archive/scc-backend/internal/identity/identity.go:1
> scc-docs/archive/scc-backend/internal/identity/identity_test.go:2
> // BodyVariables are the email body's variables, in the order the editor offers them: one table for
> // what each is called and how it is written (dates and money as a Turkish reader writes them). A
> // value the person does not have (never bought) is written as an empty text.
> var BodyVariables = []struct {
> 	Name  string
> 	Value func … [7792 more characters]


> tool: Bash — Check decision gaps, route files, raw SQL, package import direction

> result: ./scc-client/node_modules/typescript/lib/lib.dom.d.ts:38977:    readonly MAX_TEXTURE_SIZE: 0x0D33;
> ./scc-client/node_modules/typescript/lib/lib.dom.d.ts:39904:    readonly MAX_TEXTURE_SIZE: 0x0D33;
> ./scc-client/node_modules/typescript/lib/lib.dom.d.ts:40484:    readonly MAX_TEXTURE_SIZE: 0x0D33;
> ./scc-client/node_modules/typescript/lib/lib.webworker.d.ts:11640:    readonly MAX_TEXTURE_SIZE: 0x0D33;
> ./scc-client/node_modules/typescript/lib/lib.webworker.d.ts:12567:    readonly MAX_TEXTURE_SIZE: 0x0D33;
> ./scc-client/node_modules/typescript/lib/lib.webworker.d.ts:13145:    readonly MAX_TEXTURE_SI … [845 more characters]


> tool: Bash — Check git history for secret files and branches

> result: * main
>   + worktree-agent-aaff63db9b119484a
>   remote-only (1):
>     sending
> origin	https://github.com/rsemihkoca/scc.git (fetch)
> origin	https://github.com/rsemihkoca/scc.git (push)
> agent-aaff63db9b119484a/
> .gitignore:7:.claude/worktrees/	.claude/worktrees


> tool: Bash — Re-run history check with raw git output

> result: .env.example
> scc-infra/.sops.yaml
> scc-infra/[paas]/manifest.yaml
> scc-infra/[paas]/production/cells/loreal.env
> scc-infra/[paas]/production/gateway/config.env
> scc-infra/[paas]/production/scc/config.env
> scc-infra/[paas]/production/scc/secrets.env
> exit=0
>        0
>  M scc-docs/ai-recordings/2026-12-06.jsonl
>      309


> tool: Bash — [redacted: personal infrastructure or another project]

> result: [redacted: personal infrastructure]


> tool: Bash — Tracked file breakdown and generated-code header

> result:   82 scc-backend/brief-service
>   60 scc-docs/archive
>   39 scc-client/src
>   38 scc-backend/dsl
>   18 scc-docs/reviews
>   13 scc-db/crm
>    9 scc-backend/mock-providers
>    8 scc-docs/journal
>    3 scc-db/brief
>    2 scc-docs/research
>    2 scc-docs/ai-recordings
>    1 scc-observe/scc-dashboards.yaml
>    1 scc-observe/dashboards
>    1 scc-docs/Smart Campaign Composer Case.html
>    1 scc-db/README.md
>    1 scc-client/vite.config.ts
>    1 scc-client/tsconfig.node.json
>    1 scc-client/tsconfig.json
>    1 scc-client/tsconfig.app.json
>    1 scc-client/public
>    1 scc-client/package.json
>    1 scc-client/nginx.conf.t … [2501 more characters]


### Claude · 2026-12-06 17:29

# Evaluation 4 input: tests, code quality, docs, deliverables, AI guidance (HEAD `1612348`)

Everything below is from reading only; I ran no tests, builds or compose commands. Paths are relative to `~/Projects/InsiderCase/scc/`; `bs/` means `scc-backend/brief-service/`.

Two facts to know first:
- **Tracked files:** there are 309 at HEAD, not 249; 60 of them are `scc-docs/archive/`.
- **Dirty tree:** the working tree has `M scc-docs/ai-recordings/2026-12-06.jsonl` (+17 lines), written by the running stack.

## (a) The 11 evaluation-3 items

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | `make test` exits 2 at the client build | **Looks fixed (not run)** | The three causes are gone: `scc-client/tsconfig.app.json:22` now includes `auto-imports.d.ts` and `components.d.ts`; `sectionNotes` no longer exists in `scc-client/src`; `scc-client/src/components/DeliveryList.vue:34` wraps `fetchNextPage()`. About 100 client lines changed since, so only a run proves it. |
| 1b | Cached results | **Not fixed** | `Makefile:42,43,45` run `go test ./...` with no `-count=1`. The `gocache` volume (`docker-compose.yml:93`) persists for the DSL and service suites, so `(cached)` is possible again. Only `eval` has `-count=1` (`Makefile:60`). |
| 1c | What it runs and needs | — | Docker only, nothing on the host. It starts `crm-db`, `brief-db` and both mock providers, then runs the DSL tests, the provider tests, the service tests, and `bun install --frozen-lockfile && bun run build` (`Makefile:41-46`). It uses the dev stack's own containers: tests reset the shared providers. |
| 2 | README "Not done" incomplete, eval result missing, "masked" overstated | **Fixed** | No CI or client tests `README.md:106`; no manual retry and stopped is final `:110-111`; eval 29/30 and what it grades `:112-114`; one sender process `:118-121`; "name and city; the address masked" `:48`. Remaining false statements are in (c). |
| 3 | D27 stale | **Fixed** | `DECISIONS.md:190` now says jobs are queued in the transaction that moves the campaign to `sending`; `:192` says River UI is not in the stack. Leftover code comments: `bs/sending/sender.go:336-337` ("approval hook … in the approval's transaction") and `:117`. |
| 4 | Replay test over the committed recordings; prompt version in the key | **Fixed, narrower than asked** | `bs/tests/examples_test.go:37-92` loads `scc-docs/ai-recordings`, plans all five examples, answers every option of the clarifying one, generates messages and calls the four option buttons. It asserts `AudienceReady` and no error only: no review, approval or send, not over HTTP, no content assertions. Prompt version is in the key (`bs/planner/replay.go:49,68-71,75`). |
| 5 | No CI | **Not fixed, declared** | No `.github/`; `README.md:106`. |
| 6 | Client unit tests | **Not fixed, declared** | No test, lint or vitest file under `scc-client`; `README.md:106`. |
| 7 | Wall-clock assertions against shared providers | **Not fixed; one more added** | See the flaky-pattern list in (d). |
| 8 | `CLAUDE.md` thin, `.claude/` empty | **Not fixed** | `CLAUDE.md` is unchanged: 26 lines, structure line `:16` still omits `dsl`, `mock-providers`, `scc-observe`. `.claude/` holds only the git-ignored `worktrees/`; no settings, skills, hooks, commands or rules are tracked. |
| 9 | Acceptance test | **Unchanged** | `bs/tests/acceptance_test.go:31-92`: happy path over HTTP with a scripted model. It asserts consent-based recipients (3 SMS, 2 email, `:74-75`), that approval sends nothing (`:85`), 5 accepted and max one per key (`:90-91`). No edit step, no negative path, SSE checked by event names only (`:68-69`), final state read from the sender, not `GET /progress` (`:87`). |
| 10 | First start | **Partly, unchanged** | Details below the table. |
| 11 | Stack weight | **Unchanged** | Eight services by default: two Postgres, Atlas, the service, two mocks, `grafana/otel-lgtm`, the client. LGTM is not behind a compose profile (`docker-compose.yml:130-139`). |

**Item 10 in detail (reasoned from the compose file):**
- **No `.env` needed:** there is no `env_file`, and the key defaults to empty (`docker-compose.yml:76`), so the service replays recordings.
- **Still compiles at start:** the dev image runs `air` and builds the service on first start (`bs/Dockerfile:12-15`); the mocks use `go run` (`scc-backend/mock-providers/Dockerfile:11`); the client runs `bun install` (`scc-client/Dockerfile:6`). The 4–8 minute cold estimate still holds.
- **Health budget:** the service healthcheck allows about 6 minutes (`docker-compose.yml:66-71`). On a slow machine it can go unhealthy and the client's `service_healthy` dependency fails (`:153`).
- **Ordering:** databases have healthchecks (`:14-18`); Atlas must complete before the service (`:97`); the mocks are only `service_started` (`:98-99`).
- **Seed:** loaded from init SQL on an empty volume (`:30`).
- **Ports:** only `127.0.0.1:5173` and `127.0.0.1:3000` (`:133,150`).
- **Writes into the repo:**
  - `./scc-docs/ai-recordings` is mounted read-write (`:91`); with a key every AI answer is appended to a tracked file. This is what dirtied the tree.
  - `./scc-client:/app` (`:147`): `make test` writes `dist/` (ignored).
  - `./scc-docs/journal` (`:90`): written by `make eval` only.

## (b) Deliverables and mail points

| Deliverable or expectation | Status | Evidence |
|---|---|---|
| GitHub repo | Done | `origin` is set; 163 commits. |
| `docker compose up` with seed and mocks | Done in configuration; slow first start | Item 10. |
| `make test` | Looks fixed; not run by me | Item 1. Needs Docker and network. |
| Tests without a key, mock LLM | Done | `bs/planner/plannertest/scripted.go`; replay in `examples_test.go`; the eval is behind a build tag (`Makefile:60`). |
| README: setup, architecture, not done | Done, with stale spots | (c). |
| DECISIONS.md | Done; D27 fixed, new drift | 42 entries; (c). |
| `ai-sessions/` | **Missing (announced)**; README and LICENSE describe it as present | No folder. `README.md:130-139`, `LICENSE:3,13,17`, `DISCUSSION.md:249` (pending). Not listed under "Not done". |
| `.env.example` with `ANTHROPIC_API_KEY` | Done | `.env.example:3`; `.gitignore:3-5`. |
| Bonus: scheduling, A/B, per-language | Missing, declared | `README.md:128`. |
| Bonus: CI | Missing, declared | `README.md:106`. |
| Structure understandable by a developer or agent | Done | Path table `README.md:77-86`; feature packages; acyclic imports (`api` → features → `briefdb`/`observe`; `dsl` imports nothing from the service). |
| Docs current and correct | Partial | Work log stops at round 10b (`scc-docs/journal/rounds.md:228`), 90 commits behind HEAD. `scc-docs/reviews/README.md:17-20` lists evaluations 1 and 2 only. |
| AI guidance project-specific and supporting | **Partial, weakest point** | Item 8. `CLAUDE.md` has no make targets beyond dev/test, no test convention (D05), no prompt-version rule and no generated-code rule; those rules live only in code comments (`bs/planner/planner.go:26-27`). |
| Documented commands work | Unverified | `make test`, `make eval`, `make api-types` and `make prod` all exist in the `Makefile`. |
| Out-of-scope and limits transparent | Done | `README.md:100-128`. |

## (c) False or stale statements

**README.md**
- `:130-139` — describes `ai-sessions/` exports as present and redacted; the folder does not exist.
- `:21-23` — "its first answer is recorded"; the test now replays every offered answer (`bs/tests/examples_test.go:32,83`). It understates.
- `:41` — "Up to 5 questions in one round" reads as a single round; the code allows two (`bs/planner/planner.go:33-35`, `DECISIONS.md:118`).
- `:46` — "the delivery id is the provider's idempotency key"; the key is `scc:c<campaign>:d<delivery>` (`bs/sending/worker.go:225-227`). Same wording at `DECISIONS.md:221`.
- `:96` — "the work log" has no entry for D40–D45, the security review or the evaluation-3 fixes.
- `:97` — "evaluations, with what was fixed"; evaluation 3 is not in the reviews table.

**DECISIONS.md**
- D05 `:48` — path `scc-backend-brief/tests/` does not exist.
- D06 `:57` — schema "in its own `init/`"; the brief schema is `scc-db/brief/schema.sql` via Atlas (D35). Same stale text at `scc-db/README.md:3` and `bs/tests/testdb/testdb.go:20`.
- D07 `:69` — "all endpoints in one file (`api/routes.go`)"; routes are registered in four files (`routes.go`, `campaign.go`, `library.go`, `sending.go`).
- D09 `:80` — "single environment, this Mac; [paas] and remote environments not used" contradicts D25 `:175` (hosted demo), D36 `:248` (deploy on [host] with [tunnel]) and D42 `:285`.
- D11 `:90` — "live status and LLM stream: Huma SSE" contradicts D41 `:279` (live status is polled).
- D20 `:145` — "never twice" by campaign + contact + channel is superseded by D45 `:300` without a note.
- D21 `:150-151` — still speaks of an outbox; D27 `:190` says none is written.
- D29 `:213` — "exact versions"; `scc-client/package.json:15-31` has ten `^` or `~` ranges.
- D40 `:276` — "on a 429 the channel waits" is superseded by D44 `:293` (a single 429 holds only its own message).
- D31–D33 do not exist and nothing explains the gap.
- D27, D30, D41, D44 and D45 match the code:
  - D44: `bs/sending/sender.go:62,155,182-205`.
  - D45: `bs/sending/delivery.go:125-135` and `bs/sending/worker.go:124-131`.
  - D41: `scc-client/src/components/SendPanel.vue:18` and `DeliveryList.vue:28`.

**CLAUDE.md**
- `:16` — structure omits `dsl`, `mock-providers`, `scc-observe`.
- `:17` — "only localhost:5173 is open"; Grafana on 3000 is published too. Same in the compose header (`docker-compose.yml:2`).
- `:8` — points to `../.private/`, outside the repo.

**Code comments and review tables**
- `bs/sending/worker.go:53-54`, `bs/sending/sender.go:82` and the name and comment of `TestA429HoldsTheWholeChannel` (`bs/tests/sending_test.go:367-369`) describe the pre-D44 hold.
- `bs/config/config.go:12` — "owner of the brief database"; compose passes `brief_app` (`docker-compose.yml:73`).
- `bs/tests/sending_test.go:30` names `TEST_PROVIDER_URL`; `:536` says "the approval's transaction".
- `scc-docs/reviews/2026-12-06-round3/README.md` — B11 (shutdown) is still marked open, but it is fixed (`bs/main.go:172-184`).
- `scc-docs/reviews/2026-12-06-audience-qa/README.md` — #21 is still open but fixed (`TestARejectedAnswerCanBeUndone`, `bs/tests/planning_test.go:293`); #24 is fixed (pins at `bs/Dockerfile:7`, `Makefile:63`).
- `DISCUSSION.md` — largely pre-rewind (gateway, login, three tenants); many items marked open are decided in DECISIONS. Line `:250` ("only reviewed AI recordings stay") is still open and matters: 964 raw lines are committed.

**Spot-check of five findings recorded as fixed — all hold:**
- B1: `TestLostJobsComeBackWhenTheSenderStarts` (`bs/tests/sending_test.go:520`).
- B4: no address in the detail (`bs/sending/worker.go:119-121`).
- B5: pause and queue in one transaction (`bs/sending/sender.go:390-394`).
- B9: per-delivery linked trace (`bs/sending/worker.go:60`).
- QA #9: `TestRuleRoleCannotReadPersonalData` (`scc-backend/dsl/tests/readonly_test.go:67`).

## (d) Test inventory and gaps

**94 top-level tests** (71 service, 17 DSL, 6 mock provider), plus one tagged eval with 30 cases. About 3,070 test lines against about 6,500 service lines.

| Suite | Tests | Covers |
|---|---|---|
| `bs/tests/sending_test.go` | 22 | Once per recipient; retries and lost answers; duplicate jobs; 429 and Retry-After; snooze cap; ≤100/s across campaigns; consent withdrawn (two variants, D23 and D43); bad addresses; provider down; pause, resume, stop; restart; lost jobs; rollback; lifecycle; queue sweep; random 429s (D44); saturation auto-pause (D44); cross-campaign dedup (D45). |
| `planning_test.go`, `concurrency_test.go`, `injection_test.go` | 10 + 5 + 6 | Guard blocks before the AI; clarify then answer; invalid rule sent back once (repair); AI keeps failing; two rounds; no key; answer validation and undo; single attempt per brief; stale plan; startup recovery; forged clarifications; delimiter escape; oversized text; status and field mismatch. |
| `campaign_test.go` | 8 | 160 and 80 limits; GSM-7 and extension characters; opt-out line; variables; brief to approval with edit, stale edit, double approval and unacknowledged warnings. |
| `brief_test.go`, `api_test.go`, `library_test.go` | 10 + 4 + 1 | Lifecycle; versions; AI budget; bad requests; health; folders. |
| `replay_test.go`, `examples_test.go`, `acceptance_test.go` | 3 + 1 + 1 | Replay keying; chunked stream; the committed examples; HTTP end to end. |
| `scc-backend/dsl/tests` | 17 | About 30 rejected-rule cases including SQL text, a `sql` field, identifier injection and a `raw_sql` kind (`pipeline_test.go:33-60`); goldens against the seed; SELECT-only with bound values; no `Raw` in source; role cannot write or read personal data; windows and leap day; schema snapshots. |
| `scc-backend/mock-providers/tests` | 6 | Idempotent key; deterministic faults; Retry-After; rate limit; bad addresses; late answer. |

**No test for:**
- The Claude HTTP adapter (`bs/planner/claude.go`), `Recording` write failures, and `ReplayFirst`.
- The options guard refusal (`bs/campaign/options.go:42-44`).
- Release of a claim when a delivery fails (`bs/sending/delivery.go:99-105`).
- D44's quiet-period reset and the cross-campaign effect of `holds.reset()`.
- Graceful shutdown (`bs/main.go:177-184`) and the panic `recover` (`bs/planning/attempt.go:90-94`).
- Cross-origin protection (D42), the dossier, the Atlas path, and the per-minute AI limiter.
- HTTP negative paths for approve, start and edit (covered at service level only).
- The mock's 160/GSM-7 refusal (`scc-backend/mock-providers/provider/channels.go:34`).
- Truly concurrent approvals or starts.
- The whole client: stream parser, autosave conflict, API-types drift.

**Flaky patterns:**
- **Shared providers:** tests reset the running stack's mocks (`bs/tests/sending_test.go:80-89`).
- **Lower-bound timings:** `:336` (≥1 s) and `:364` (≥2 s).
- **Upper-bound timing (new, the riskiest on a loaded machine):** `:623` (<5 s).
- **Rate window:** peak window between 50 and 100 (`:362-363`).
- **Sleep-then-assert:** `:456-464`, `:480-493`, `:504-507`.
- **Tuned bound:** `:386` ("Measured: 3 to 12", limit 20).
- **Shared state:** package global `nextContact` (`:123`); there is no `t.Parallel`, so order is stable.
- **Seed-dependent counts:** hard-coded 628, 448, 507 and 7043 (`bs/tests/campaign_test.go:161-163`, `bs/tests/planning_test.go:110`).

## (e) New findings

| Severity | Where | Finding |
|---|---|---|
| Medium | `Makefile:44-45`, `bs/tests/sending_test.go:80-89` | `make test` resets the dev stack's mock providers. Run beside a live send, it wipes the mocks' idempotency memory and fault settings, and its own counters are polluted by the live traffic. |
| Medium | `docker-compose.yml:91`, `bs/tests/examples_test.go:38-42` | The replay fixtures are also the live write target. The file the test guards changes with use; the tree is dirty now. After the UTC day changes, new untracked `<day>.jsonl` files appear. |
| Medium | git history, commit `241a75f` | `scc-infra/[paas]/production/scc/secrets.env` is in history with a SOPS/age-encrypted `ANTHROPIC_API_KEY`. It is ciphertext, not plaintext; rotate the key before the repo goes public. No key-like plaintext is in the tracked tree or in history, and the recordings hold no emails or phones. |
| Medium | `scc-docs/journal/rounds.md:228` | The work log ends 90 commits before HEAD; "decisions taken without asking" for D40–D45 are not logged. |
| Low | `bs/sending/sender.go:403-405,208-214` | Resuming any campaign clears the holds of every channel, and the auto-pause reason is deleted before the move succeeds. |
| Low | `bs/sending/sender.go:83` | The auto-pause reason lives in memory; after a restart the campaign is paused with no explanation. D44 mentions only the counter. |
| Low | `bs/planning/attempt.go:90-94` | The `recover` only logs; whether the plan row is failed afterwards I did not trace. |
| Low | `bs/main.go:166,182,199` | Ignored errors: the pending gauge reports 0 on a database error; `Kill` and `Shutdown` results are dropped. |
| Low | `docker-compose.yml:82`, `bs/config/config.go:19` | The owner database URL is still in the running service's environment (open since evaluation 3). |
| Low | `bs/tests/examples_test.go:27-33`, `scc-client/src/components/NewBrief.vue:30-36` | The example briefs are listed twice; a change in the client is not caught by the test. |
| Low | `DISCUSSION.md:27,102`, `scc-docs/archive/scc-backend/internal/identity/identity.go` | A plaintext demo password and its bcrypt hash for the removed login are tracked. |
| Low | `scc-docs/archive/` | 60 files of dead code (old backend, client, second `bun.lock`) are a fifth of the tracked files. |
| Low | `scc-docs/*.html` | Both case documents are committed; check that publishing them is acceptable. |
| Low | `bs/tests/campaign_test.go:122` | Dead `_ = ai`. |
| Info | Code hygiene | No TODO or FIXME; no hand-written SQL outside tests; generated code is marked and has make targets (`brief-gen`, `dsl-gen`, `api-types`) but no drift check. Largest files: `bs/sending/sender.go` 493 lines, `scc-client/src/components/CampaignPanel.vue` 436. |

## (f) Decisions

- **D04/D12, typed rule language with staged validation — good, because** three independent layers are each tested: compiler output (`readonly_test.go:20`), a source ban on `Raw` (`:39`), and the database role (`:56,67`).
- **D06/D24, two Postgres servers by data owner with column-level grants — good, because** the count role cannot read names or addresses, and a test proves it. **Questionable:** the service still holds the owner URL at runtime.
- **D18, recordings as the keyless model — good, because** the reviewer's first click is now guarded by a test and the prompt version is in the key. **Why** is the fixture directory also the production write target, rather than a reviewed fixture file plus an ignored runtime directory?
- **D35, Atlas declarative schema — questionable for seven days:** one more image and a dev database for a schema that changed a handful of times. It did catch the River-table drop (`DECISIONS.md:240`). Why not a single `schema.sql` in init, which the tests already load?
- **D37, LGTM, dossier and per-delivery traces — questionable, not wrong:** real and wired, but always on and the heaviest image. Why not a compose profile, and a CI job first?
- **D41, polling instead of SSE — good, because** it states when SSE would win and removes reconnect handling.
- **D25, budget split of 200 local and 5 hosted — good, because** it removes reviewer friction and persists in the database. It still counts requests, not model calls or tokens.
- **D05, tests in separate folders against public behaviour — good, because** the suites read as scenarios. **Cost:** adapters with no public scenario (Claude HTTP, guard internals) stay untested.

## (g) Scores

- **Tests and code quality: 12/15 if your `make test` run is green and fresh; 10 if it fails; 11 if it passes only from cache.**
  - **Up from 10:** the build fix; a replay test over the committed examples; tests for both new behaviours (D44, D45); the D43 case; graceful shutdown; `recover`; logged recording failures; guarded options.
  - **Held back by:** no CI; no client test; no `-count=1`; providers shared with the running stack; a new upper-bound timing assertion; untested adapters; stale comments.
- **Architecture and decisions: 17/20 (unchanged).**
  - **Plus:** D27 corrected; D44 and D45 are well argued, match the code and are tested; boundaries stay clean.
  - **Minus:** new decision drift (D09 against D25/D36, D11 against D41, D07, D21); `CLAUDE.md` and `.claude/` untouched; the journal 90 commits behind; stack weight unchanged.
  - **Path to 18:** an hour of doc sync plus a real `CLAUDE.md`.

## (h) Not verified

- That `make test`, `make prod` or the client build actually pass.
- Cold `docker compose up` timing and whether the health budget is enough.
- The Atlas run on a fresh volume, and the image sizes in D36.
- Whether the Vite plugin rewrites the tracked `auto-imports.d.ts` and `components.d.ts` at runtime (they are clean now).
- Whether the five examples replay at runtime; I only read the test and counted recordings (plan-v8: 69 read, 94 rule, 9 message, 29 options, 3 restate).
- That the encrypted key in history is safe; I confirmed only that it is ciphertext.
- Contents of the `sending` remote branch and the local worktree branch.
