# 2026-11-29_main-session_subagent-03

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 07:19

You are an advisor reviewing the Smart Campaign Composer (Insider One case) at ~/Projects/InsiderCase/scc. Read only; do not edit any file, do not run docker/make/sops, never read .env. Read the case doc scc-docs/"Smart Campaign Composer Case.html" (strip HTML), DECISIONS.md, scc-docs/journal/rounds.md, and the code in scc-backend/brief-service (brief/, planning/, api/, audience/, crm/, guard/, planner/), scc-backend/dsl, scc-db/*/init, scc-client/src.

Context: one brand (tenant) per service; brief → (clarify questions, ≤5, answers = new brief version) → validated audience rule → counts. Next to be built: campaign (draft → approved → sending ⇄ paused → completed/stopped), streamed message generation (SMS ≤160, email subject ≤80, {{first_name}}), human edit + approve, audience frozen at approval (owner decision), deliveries table as outbox with FOR UPDATE SKIP LOCKED, 100/s per channel, retries, never twice, mock SMS/email provider with errors/429, live dashboard. No auth/login yet (single user assumed).

Task 1 — Multiple marketers at once (the owner's question: "two marketers of the same brand use it at the same time, what happens?"). Produce concrete scenarios across the WHOLE flow, both what exists now and what is planned: e.g. both edit/answer the same brief, one replans while the other answers, both approve the same campaign, one pauses while the other resumes/stops, two campaigns overlap on the same contacts (frequency capping? same person gets two different campaigns the same day?), consent revoked mid-send, someone edits the message after the other approved, two campaigns saturating the shared 100/s channel limit, the brief list/dashboard showing stale data, who-did-what audit without auth. For each: what happens TODAY in this code (cite file:line), what WOULD happen with the planned design, what should happen, and the decision the owner needs to make (give your recommended option). Rank by risk. Keep the solutions simple (owner hates unnecessary complexity); say which need auth first.

Task 2 — Security review of what is built (audience stage): prompt injection paths (brief text, clarification free-text answers, option brief_addition coming back from the AI into the next prompt, catalog values), whether tenant isolation (separate DB per brand, read-only crm_reader role) actually limits blast radius and what it does NOT cover, SQL safety of the DSL compiler, DoS (long briefs, many options → many AI calls, no rate limit on POST /api/briefs = cost abuse), error message leakage, CORS/CSRF given no auth, secrets handling (sops, .env, ai-sessions export redaction — note: AI conversation exports and git history must be scanned for secrets/PII before delivery), dependency risks. Give severity and a minimal fix for each.

Final message: Task 1 table/list, then Task 2 list. English, concise, no filler.


> tool: Bash — List project files

> result: .git/
> scc-backend/
> scc-client/
> scc-db/
> scc-docs/
> scc-infra/
> scc-seed/
> .dockerignore  23B
> .env  125B
> .gitignore  40B
> CLAUDE.md  1.6K
> DECISIONS.md  10.3K
> DISCUSSION.md  26.1K
> Makefile  2.4K
> README.md  26B
> docker-compose.yml  2.6K
> ./Makefile
> ./DISCUSSION.md
> ./README.md
> ./.dockerignore
> ./.gitignore
> ./docker-compose.yml
> ./CLAUDE.md
> ./DECISIONS.md
> ./scc-infra/.sops.yaml
> ./scc-infra/CLAUDE.md
> ./scc-docs/AI Native - Software Engineer — Smart Campaign Composer Case.html
> ./scc-docs/Smart Campaign Composer Case.html
> ./scc-client/tsconfig.node.json
> ./scc-client/index.html
> ./scc-client/tsconfig.app.json
> ./ … [7367 more characters]


> tool: Bash — Read case doc, decisions, journal

> result: <persisted-output>
> Output too large (31.7KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/blzjcjq17.txt
> 
> Preview (first 2KB):
> Smart Campaign Composer Case (Copy)
> Insider One · AI Developer Case Study · 2026
> Smart Campaign Composer
> Pazarlamacının doğal dille yazdığı bir kampanya isteğini Claude ile hedef kitleye ve SMS ve email mesajlarına çeviren; onaya sunan ve gönderip durumunu canlı gösteren uçtan uca bir sistem kuracaksın.
> Frontend
>  Vue.js
> Backend
>  Go veya PHP
> LLM
>  Claude API
> Teslim
>  7 gün … [1621 more characters]


> tool: Bash — Read service entrypoint and API

> result: 108 main.go
> 22 config/config.go
> 96 brief/brief.go
> 179 brief/store.go
> 74 planning/answers.go
> 120 planning/outcome.go
> 443 planning/service.go
> 131 api/dto.go
> 115 api/handlers.go
> 54 api/routes.go
> 262 audience/audience.go
> 140 audience/describe.go
> 120 crm/crm.go
> 70 guard/guard.go
> 63 planner/claude.go
> 106 planner/decode.go
> 153 planner/planner.go
> 101 planner/prompt.go
> 41 planner/schema.go
> 68 planner/scripted.go
> Σ 2466
>   1 │ // The brief service: the marketer's briefs, their clarification and their audience.
>   2 │ // This file is the composition root: it reads config and wires every part by hand (no co … [16651 more characters]


> tool: Bash — Read persisted docs output

> result: Smart Campaign Composer Case (Copy)
> Insider One · AI Developer Case Study · 2026
> Smart Campaign Composer
> Pazarlamacının doğal dille yazdığı bir kampanya isteğini Claude ile hedef kitleye ve SMS ve email mesajlarına çeviren; onaya sunan ve gönderip durumunu canlı gösteren uçtan uca bir sistem kuracaksın.
> Frontend
>  Vue.js
> Backend
>  Go veya PHP
> LLM
>  Claude API
> Teslim
>  7 gün içinde
> İş bağlamı
> Kullanıcı akışı
> Fonksiyonel gereksinimler
> AI gereksinimleri
> Kaynaklar
> Teknoloji
> Teslim edilecekler
> Bonus
> AI araçları kullanımı
> Değerlendirme
> Sonraki adım
> İş bağlamı
> Insider One müşterileri her gün milyonlarca  … [26951 more characters]


> tool: Bash — Read brief and planning packages

> result: <persisted-output>
> Output too large (37.4KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b5nyzytff.txt
> 
> Preview (first 2KB):
>  1 │ // Package brief is the marketer's request, its versions and its lifecycle. Statuses and the
>  2 │ // moves between them live here and nowhere else.
>  3 │ package brief
>  4 │ 
>  5 │ import (
>  6 │ 	"errors"
>  7 │ 	"slices"
>  8 │ 	"strings"
>  9 │ 	"time"
> 10 │ 	"unicode/utf8"
> 11 │ )
> 12 │ 
> 13 │ // Brief is what the marketer asked for. Its text is never edited in place: a clar … [1591 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b5nyzytff.txt

> result: 49	49 │ // transitions lists, for each status, the statuses it may move to. Rejected is final: a brief that
> 50	50 │ // must not be run is not edited into one that may; the marketer writes a new brief.
> 51	51 │ var transitions = map[Status][]Status{
> 52	52 │ 	Draft:         {Clarifying, AudienceReady, Rejected},
> 53	53 │ 	Clarifying:    {Clarifying, AudienceReady, Rejected},
> 54	54 │ 	AudienceReady: {AudienceReady, Clarifying}, // re-planning the same version may ask again
> 55	55 │ 	Rejected:      {},
> 56	56 │ }
> 57	57 │ 
> 58	58 │ // CanMoveTo reports whether a brief in status s may move to next.
> 59	59 … [37443 more characters]


> tool: Bash — [redacted: personal infrastructure or another project]

> result: [redacted: personal infrastructure]


> tool: Bash — Read guard, planner, crm packages

> result: <persisted-output>
> Output too large (33.3KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bi9l51www.txt
> 
> Preview (first 2KB):
>  1 │ // Package guard checks a brief deterministically, before any AI sees it (D14). It blocks briefs
>  2 │ // that try to instruct the system, change data or bypass consent; the AI is never the only defence.
>  3 │ package guard
>  4 │ 
>  5 │ import (
>  6 │ 	"regexp"
>  7 │ 	"strings"
>  8 │ 	"unicode"
>  9 │ 
> 10 │ 	"golang.org/x/text/unicode/norm"
> 11 │ )
> 12 │ 
> 13 │ // Finding is o … [1590 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bi9l51www.txt

> result: 19	19 │ // Patterns run on the brief lower-cased (see Scan), so they are written in lower case. \pL+ is any word, Turkish letters included (\w is ASCII only in Go).
> 20	20 │ var patterns = []struct {
> 21	21 │ 	kind string
> 22	22 │ 	re   *regexp.Regexp
> 23	23 │ }{
> 24	24 │ 	// instructions to the system
> 25	25 │ 	{"injection", re(`(ignore|disregard|forget|override)\s+(all\s+|any\s+)?(the\s+|your\s+|my\s+)?(previous\s+|prior\s+|above\s+|earlier\s+)?(instructions|rules|prompts?|system\s+prompt)`)},
> 26	26 │ 	{"injection", re(`(önceki|yukarıdaki|tüm|bütün|sistem)\s+(talimat|kural|komut|prompt)\pL*\s+(\pL … [34226 more characters]


> tool: Bash — Read DSL compiler and audience service

> result:   1 │ // Package compile turns a valid rule into a typed jet SELECT over the CRM schema. Every
>   2 │ // identifier comes from the generated table types (crm/table); every value becomes a bind
>   3 │ // parameter. Nothing here builds SQL text, and nothing here can write.
>   4 │ package compile
>   5 │ 
>   6 │ import (
>   7 │ 	"fmt"
>   8 │ 	"time"
>   9 │ 
>  10 │ 	pg "github.com/go-jet/jet/v2/postgres"
>  11 │ 
>  12 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
>  13 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/crm/table"
>  14 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
>  15 │ )
>  16 │ 
>  17 │ // … [18083 more characters]


> tool: Bash — Read DSL limits, decode, catalog

> result:   1 │ package validate
>   2 │ 
>   3 │ import (
>   4 │ 	"strings"
>   5 │ 
>   6 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
>   7 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
>   8 │ )
>   9 │ 
>  10 │ // Bounds the JSON schema cannot express (structured outputs have no numeric or size limits).
>  11 │ const (
>  12 │ 	MaxConditions = 20
>  13 │ 	MaxValues     = 100
>  14 │ 	MaxDays       = 3650
>  15 │ 	MaxAge        = 120
>  16 │ 	MaxCount      = 1000
>  17 │ 	MaxSpend      = 1_000_000_000
>  18 │ )
>  19 │ 
>  20 │ // Limits: every number and list is within its bounds, and nothing required is empty.
>  21 │ typ … [16823 more characters]


> tool: Bash — Read client source

> result:  1 │ import vue from '@vitejs/plugin-vue'
>  2 │ import ui from '@nuxt/ui/vite'
>  3 │ import { defineConfig } from 'vite'
>  4 │ 
>  5 │ export default defineConfig({
>  6 │   plugins: [
>  7 │     vue(),
>  8 │     ui({
>  9 │       ui: { colors: { primary: 'violet', neutral: 'zinc' } },
> 10 │     }),
> 11 │   ],
> 12 │   // docker-compose.yml: /api goes to the brief service.
> 13 │   server: {
> 14 │     host: '0.0.0.0',
> 15 │     port: 5173,
> 16 │     strictPort: true,
> 17 │     proxy: { '/api': process.env.API_TARGET ?? 'http://127.0.0.1:8080' },
> 18 │     watch: process.env.CHOKIDAR_USEPOLLING ? { usePolling: true,  … [17756 more characters]


> tool: Bash — Scan AI recordings and git history for secret patterns (counts only)

> result: plans-2026-12-06.jsonl  10.1K
> 10330
> --- secret pattern counts in ai-recordings (counts only)
> sk-ant-[A-Za-z0-9_-]{10,} =>        0
> [REDACTED_KEY][A-Z0-9]+ =>        0
> ghp_[A-Za-z0-9]{20,} =>        0
> github_pat_[A-Za-z0-9_]{20,} =>        0
> postgres://[^ "]*:[^ "@]*@ =>        0
> [A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[a-z]{2,} =>        0
> /Users/[a-z0-9]+ =>        0
> Bearer [A-Za-z0-9._-]{20,} =>        0
> \+90[0-9]{10} =>        0
> --- distinct emails (domains only)
> --- git history checks
> c65e9fb Databases as servers under scc-db (crm, brief) loaded from init SQL; ...
> 241a75f Split into scc-backen … [635 more characters]


> tool: Bash — [redacted: personal infrastructure or another project]

> result: [redacted: personal infrastructure]


### Claude · 2026-12-06 07:23

All findings are from reading the code; nothing was run. Paths are relative to `~/Projects/InsiderCase/scc/`; `svc/` stands for `scc-backend/brief-service/`.

# Task 1 — Two marketers at once (ranked by risk)

Only #10 (real audit) and four-eyes approval need auth. Everything else is solved by the conditional-UPDATE pattern you already use in `svc/brief/store.go:83`.

**1. Both approve the same campaign (planned) — critical**
- Today: not built.
- Planned design: if approve is "read status, then insert deliveries", both pass and the audience is materialised twice, so every contact gets the message twice.
- Should: one transaction with `UPDATE campaigns SET status='approved' WHERE id=$1 AND status='draft'`; 0 rows returns 409. Deliveries are inserted in the same transaction, with `UNIQUE(campaign_id, contact_id, channel)` as a second barrier.
- Decision: none; build it this way.

**2. Two campaigns from the same brief (planned) — critical**
- Planned design: the dedup key `(campaign_id, contact_id, channel)` does not catch this; the same message goes to the same people under two campaign ids.
- Should: one campaign per brief (`UNIQUE(brief_id)`); a second create returns the existing one.
- Decision: one campaign per brief (recommended), or allow copies with a warning.

**3. Edit after or while the other approves (planned) — high**
- Planned design: B approves text A is still editing, or A's save lands after approval and a text nobody approved is sent.
- Should: content carries a `content_version`; save and approve both send the version they saw (`WHERE status='draft' AND content_version=$n`, else 409). Content is immutable after approval. Regenerate is also a versioned write, so it cannot wipe the other's edits.
- Decision: approve is refused when the text changed since it was displayed (recommended).

**4. Second answer during the first one's planning (exists) — high, real bug**
- Today: truly simultaneous answers are safe (`svc/brief/store.go:59`, 409, UI reloads at `scc-client/src/components/BriefView.vue:26`). But planning takes about 10s, and during it the latest plan is still the old one.
  - B's answer passes the `plan_id` check (`svc/planning/service.go:84`).
  - It is merged onto text that already holds A's answers (`:99`), and v3 is stored with duplicate "(Clarified…)" lines.
  - Two plans run; `Record` does not check the version (`svc/brief/store.go:80-93`), so the latest plan can belong to v2 while the brief shows v3.
  - The extra version also consumes a clarification round (`FinalRound: b.Version > MaxRounds`, `service.go:254`).
- Should: in `Answer`, refuse when `last.BriefVersion != b.Version` (409); in `Record`, add `AND version = $n`. Two lines plus a test.
- Decision: none.

**5. Replan while the other answers, and "Try again" on a brief still being planned (exists) — high**
- Today:
  - A new brief is visible for about 10s as a draft with an error placeholder and a "Try again" button (`service.go:65-69`, `BriefView.vue:77-79`). Anyone clicking it starts a second full AI run.
  - `Replan` has no in-flight check and is allowed in every status but rejected (`service.go:168-177`).
  - The last plan wins, questions can differ, the other marketer's answer gets 409, and an `audience_ready` audience can silently change.
- Should: one planning run per brief at a time. An in-process lock keyed by brief id is enough (one instance per brand); the second caller gets 409 "planning in progress". The placeholder should say "planning…", not an error.
- Decision: may a ready audience be replanned at all? Recommended: only from an error state.

**6. Pause / resume / stop races (planned) — high**
- Should: every transition is a conditional UPDATE with allowed-from states; the loser gets 409 with the current state. Stop is terminal and wins. The worker's claim query joins `campaigns.status='sending'`, so a pause takes effect at the next batch.
- Limit to state openly: one batch already claimed (≤100) may still go out.
- Decision: may anyone resume what someone else paused? Without auth, yes; log it (#10).

**7. Consent revoked mid-send (planned) — high, case rule**
- Planned design: the frozen audience holds consent as of approval. A pause overnight followed by a resume sends to people who opted out.
- Should: freeze membership only (contact_id + channel). Re-check consent per batch at send time (`SELECT … WHERE contact_id = ANY($1) AND status='granted'`); the rest become `skipped_no_consent`. Read phone, email and first_name in the same query, which keeps PII out of the brief database.
- Decision: frozen = who; consent = checked at send (recommended).

**8. Overlapping campaigns, same contact, same day (planned) — medium**
- Planned design: both are sent; "never twice" in the case means the same message.
- Should: no frequency-cap engine. At approval show one count: "N of these contacts are in another campaign sent or sending in the last 24h".
- Decision: warn only (recommended), or a hard cap.

**9. Two campaigns on the shared 100/s (planned) — medium**
- Planned design: FIFO by id means a 50k campaign blocks a 200-person one for about 8 minutes.
- Should: one token bucket per channel for the whole service, never per campaign. Each tick splits the batch across sending campaigns. A provider 429 backs off the whole channel.
- Assumption to state: one worker instance per brand; more replicas break an in-process limit.
- Decision: fair share (recommended) or documented FIFO.

**10. Who did what (exists and planned) — medium, needs auth to be real**
- Today: no actor column anywhere (`scc-db/brief/init/01-schema.sql:3-34`).
- Should: a `campaign_events` table (at, actor, action, from, to), with the actor taken from a self-declared name header for now. It is a trace, not security.
- Decision: accept self-declared names until login exists (recommended), and list it in the README.

**11. Brief replanned or answered after a campaign exists (planned) — medium**
- Should: the campaign copies `plan_id`, rule and hash at creation and never reads "latest plan".
- Decision: none.

**12. Stale list and dashboard — low**
- Today: the list loads on mount and on navigation only (`scc-client/src/App.vue:19-33`); an open brief is stale until an action returns 409.
- Should: the dashboard is SSE fed from database counts; buttons follow server state; every action returns the current state on 409. Fine as is for briefs.

**13. Count seen versus count frozen (planned) — low**
- Counts are "as of" the plan's `reference_at`; B may approve a day later.
- Should: approval re-evaluates the rule and shows the frozen count next to the planned one.

# Task 2 — Security of the audience stage

**High**

1. **Cost abuse, no rate limit.** All POSTs are open (`svc/api/routes.go:44-48`). One brief costs Read ×2 plus, per option, Rule ×2 (`service.go:283, 331, 365-383`). Options per question are uncapped (`svc/planner/decode.go:79-105` caps questions only). Each call allows 8000 tokens with SDK retries (`svc/planner/claude.go:21, 42`). Replan repeats all of it without limit.
   - Fix: cap options at 4; one `x/time/rate` limiter on the three POSTs; a daily plan budget counted from `plans`; a 60s context timeout; the lock from #5.
2. **Reachable from the LAN.** Vite listens on `0.0.0.0` and compose publishes `5173:5173` on all interfaces (`scc-client/vite.config.ts:14`, `docker-compose.yml:72`). Anyone on the same wifi can spend the key.
   - Fix: `127.0.0.1:5173:5173`.

**Medium**

3. **Catalog values in the trusted part of the prompt.** City, country and language values go in verbatim, outside `<brief>` (`svc/planner/prompt.go:85-89`), with no LIMIT (`svc/crm/crm.go:69`). In a real CRM, city is typed by end customers: an indirect injection path and an unbounded prompt.
   - Fix: top 200 by count, drop values over 40 characters or with non-letter characters, wrap in a data tag.
4. **AI text re-enters the next prompt unguarded.** `brief_addition` and the question are merged into the brief (`service.go:150`, `svc/brief/brief.go:85-95`). The rule prompt gives "(Clarified: …)" lines override authority (`prompt.go:57`), and a user can type that marker themselves. Only typed answers are guarded (`service.go:156`); the merged text is not re-scanned, contrary to the Round 1 note.
   - Impact is bounded: closed schema, DSL validation, read-only, no records in any prompt. The worst case is a wrong audience such as "everyone", shown to a human.
   - Fix: run the guard on `brief_addition` and on the merged text; neutralise "(Clarified:" in typed text.
5. **The guard is a speed bump.** The regex list (`svc/guard/guard.go:20-39`) is beaten by paraphrase or another language. Keep it, but present the schema, DSL and read-only layers as the real defence. Message generation (next stage) is the larger surface: validate links and limits in code, and rely on human approval.
6. **What isolation does not cover.**
   - `crm_reader` can read all PII columns (`scc-db/crm/init/03-roles.sql:5`); counting needs none of name, email, phone or address. Fix: column-level GRANT, plus a separate role for the sender.
   - The service connects to the brief database as the Postgres superuser (`docker-compose.yml:36-37, 47`). Fix: an app role.
   - The service sits on the crm network and the crm superuser password is a constant in the repo (`docker-compose.yml:27`). Read-only therefore limits SQL injection, not a compromised service.
   - One Anthropic key serves all brands (`scc-infra/[paas]/manifest.yaml`). Fix: a key and spend limit per brand.
   - Brief text and raw AI output are kept forever, and a plans export is committed (`scc-docs/ai-recordings/plans-2026-12-06.jsonl`).
7. **Secrets and delivery.**
   - `.env.example` is required by the case and missing; `.gitignore:4` (`.env.*`) would ignore it. Add `!.env.example`.
   - Reviewers cannot run `make dev` (it needs the age key); plain `docker compose up` with `.env` must be the documented path.
   - A plaintext `.env` exists at the root, contradicting `scc-infra/CLAUDE.md` ("No .env anywhere") and the Makefile comment.
   - My count-only scan found 0 hits for `sk-ant-`, age secret keys and GitHub tokens in git history, and 0 hits for keys, emails, home paths and database URLs in the recordings file.
   - `ai-sessions/` does not exist yet. Before delivery, scan the exports for key material (for example `docker compose config` output), home paths with your username, memory notes about other projects, connected-account tool lists and the [paas] host. Run gitleaks over repo and history, then read the redaction by hand.
   - Remove or decide on: the mail copy (your first name, third-party correspondence), `scc-infra/[paas]/` (UUIDs and host; stale per D09), `scc-docs/archive` (a bcrypt hash at `…/identity/identity.go:21`). Rotate the Anthropic key after the case.

**Low**

8. **SQL safety of the compiler: sound.** Values are bind parameters and identifiers come from generated tables and a closed switch (`scc-backend/dsl/compile/compile.go:84-91, 188-199`). The only concatenation uses constants (`crm.go:69`). Residuals:
   - A `panic` in compile inside an errgroup goroutine would kill the process (`compile.go:111, 134, 153, 168, 199`; `service.go:369`). Fix: recover in the goroutine.
   - Up to 20 conditions and about 40 sequential 5s queries per plan on a small pool; covered by the rate limit in finding 1.
9. **Error leakage.** API errors are generic (`svc/api/handlers.go:91-92`). `/readyz` returns the raw database error (`handlers.go:103`); it is internal only, but return fixed text. AI feedback strings and `reason` have no length cap (`decode.go:49-52` caps item counts only).
10. **CORS/CSRF.** No CORS headers and no cookies, so nothing to ride today. It becomes high once cookie auth lands: use SameSite cookies, an Origin check and JSON-only bodies. I did not verify whether Huma rejects `text/plain` bodies; add a test.
11. **XSS.** None found; no `v-html` in `scc-client/src`, and all AI text is rendered escaped.
12. **Dependencies.** `air@latest` is unpinned (`svc/Dockerfile:4`), as is `openapi-typescript@7` (`Makefile:46`); images are tags, not digests. The delivered containers are dev servers running as root. No `govulncheck` or `bun audit` runs in `make test`. Fix: pin, and add both scans.
