# 2026-11-29_main-session_subagent-04

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-05 22:15

You are a senior reviewer and advisor. Read-only: do not edit files, commit, or run docker.
Repo: ~/Projects/InsiderCase/scc. Round log: scc-docs/journal/rounds.md (rounds 1-5 after tag v0); decisions: DECISIONS.md.

Part 1 — review the changes since tag v0 (`git -C ~/Projects/InsiderCase/scc diff v0..HEAD -- scc-backend scc-client/src`), focusing on rounds 2-5: the typed DSL without nulls (scc-backend/dsl: rule/unions.go, rule/interval.go, validate/*, compile/compile.go, pipeline/decode.go, llmschema), the two-call planner and planning flow (scc-backend/brief-service/planner, planning), audience stages for the sankey (audience/audience.go), and the client (scc-client/src). Report correctness bugs and edge cases (file:line, scenario -> wrong result), simplification opportunities (owner prefers simple, explicit, Java-like readable code with design patterns, proven libraries over own code), places where null/optional still leaks, and UI bugs. Max ~500 words, prioritized, no praise.

Part 2 — read /private/tmp/claude-503/s/013429697154/scratchpad/advisory.md and answer its questions A-E as an advisor (max ~600 words). If something you find on the web (proven Go libraries/patterns, e.g. for outbox, job queues, SSE, GSM-7/UCS-2 SMS segment counting) would clearly help, name it with a link.


> tool: Bash — Read advisory questions, diff stat and round log

> result: # Advisory request: design of the remaining case features (be concise, decision-oriented)
> 
> Repo: ~/Projects/InsiderCase/scc on the owner's Mac (if you cannot read it, use this summary).
> Take-home "Smart Campaign Composer" (Insider One). Go backend, Vue+TS (Nuxt UI), PostgreSQL, docker compose, one tenant (L'Oréal).
> Built: brief -> guard -> AI reading (ready/clarify/reject) -> AI rule (typed JSON DSL, no nulls) -> DSL pipeline (decode/schema/semantic/normalize) -> go-jet read-only SELECT -> audience counts (total, sms, email consented) + sankey. Clarification questions become br … [15082 more characters]


> tool: Bash — Read DSL rule package

> result: 78 rule/interval.go
> 74 rule/normalize.go
> 116 rule/rule.go
> 212 rule/unions.go
> 30 rule/visitor.go
> 124 validate/contradictions.go
> 120 validate/limits.go
> 128 validate/schema_validators.go
> 48 validate/tautology.go
> 95 validate/validator.go
> 32 validate/values_exist.go
> 43 validate/windows.go
> 200 compile/compile.go
> 197 pipeline/decode.go
> 90 pipeline/pipeline.go
> 73 pipeline/stages.go
> 132 llmschema/llmschema.go
> Σ 1792
>   1 │ package rule
>   2 │ 
>   3 │ import (
>   4 │ 	"encoding/json"
>   5 │ 	"time"
>   6 │ )
>   7 │ 
>   8 │ // ---- Window: which period a condition looks at ---------------------------------------- … [16385 more characters]


> tool: Bash — Read decoder and compiler

> result:   1 │ package pipeline
>   2 │ 
>   3 │ import (
>   4 │ 	"bytes"
>   5 │ 	"encoding/json"
>   6 │ 	"fmt"
>   7 │ 	"io"
>   8 │ 
>   9 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
>  10 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
>  11 │ )
>  12 │ 
>  13 │ // MaxInputBytes bounds what the decoder reads. A real rule is a few hundred bytes.
>  14 │ const MaxInputBytes = 16 << 10
>  15 │ 
>  16 │ // wireRule is the rule as it arrives; conditions stay raw until their kind is known.
>  17 │ type wireRule struct {
>  18 │ 	Conditions []json.RawMessage `json:"conditions"`
>  19 │ 	Channels   []rule.Channel    `json:"cha … [15501 more characters]


> tool: Bash — Read validators, pipeline, llmschema

> result: <persisted-output>
> Output too large (34.7KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b7j06gzn6.txt
> 
> Preview (first 2KB):
>   1 │ package validate
>   2 │ 
>   3 │ import (
>   4 │ 	"slices"
>   5 │ 
>   6 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
>   7 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
>   8 │ )
>   9 │ 
>  10 │ // AttributeContradiction: "city in [A]" with "city not_in [A]" can never both hold.
>  11 │ type AttributeContradiction struct{}
>  12 │ 
>  13 │ func (AttributeContradiction) … [1628 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b7j06gzn6.txt

> result: 50	 50 │ func (EventContradiction) Stage() issue.Stage { return issue.StageSemantic }
> 51	 51 │ 
> 52	 52 │ // happened is a requirement that at least one event of a type (and category) occurred.
> 53	 53 │ type happened struct {
> 54	 54 │ 	i        int
> 55	 55 │ 	event    rule.EventType
> 56	 56 │ 	category rule.Category
> 57	 57 │ 	window   rule.Window
> 58	 58 │ }
> 59	 59 │ 
> 60	 60 │ func (EventContradiction) Validate(r rule.Rule, c Context) []issue.Issue {
> 61	 61 │ 	var required, never []happened
> 62	 62 │ 	for i, cond := range r.Conditions {
> 63	 63 │ 		switch e := cond.(type) {
> 64	 64 │ 		case rule.Even … [34585 more characters]


> tool: Bash — Read planning package

> result: 151 api/handlers.go
> 36 api/routes.go
> 249 audience/audience.go
> 140 audience/describe.go
> 96 brief/brief.go
> 149 brief/store.go
> 22 config/config.go
> 120 crm/crm.go
> 70 guard/guard.go
> 63 planner/claude.go
> 106 planner/decode.go
> 148 planner/planner.go
> 101 planner/prompt.go
> 41 planner/schema.go
> 68 planner/scripted.go
> 74 planning/answers.go
> 113 planning/outcome.go
> 378 planning/service.go
> 172 tests/api_test.go
> 121 tests/brief_test.go
> 81 tests/db_test.go
> 66 tests/injection_test.go
> 291 tests/planning_test.go
> Σ 2856
>   1 │ // Package planning is the use case: brief -> guard -> AI plan -> checked, counted outc … [21404 more characters]


> tool: Bash — Read store, handlers, planner

> result: <persisted-output>
> Output too large (29.4KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bc0ddqkpa.txt
> 
> Preview (first 2KB):
>   1 │ package brief
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"encoding/json"
>   6 │ 	"errors"
>   7 │ 	"fmt"
>   8 │ 	"time"
>   9 │ 
>  10 │ 	"github.com/jackc/pgx/v5"
>  11 │ 	"github.com/jackc/pgx/v5/pgxpool"
>  12 │ )
>  13 │ 
>  14 │ var ErrNotFound = errors.New("brief not found")
>  15 │ 
>  16 │ // Store keeps briefs, their versions and their plans. Schema: scc-db/brief/init/01- … [1631 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bc0ddqkpa.txt

> result: 44	 44 │ func (s *Store) AddVersion(ctx context.Context, id int64, text string, source Source, now time.Time) (Brief, error) {
> 45	 45 │ 	text, err := CleanText(text)
> 46	 46 │ 	if err != nil {
> 47	 47 │ 		return Brief{}, err
> 48	 48 │ 	}
> 49	 49 │ 	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
> 50	 50 │ 		var v int
> 51	 51 │ 		if err := tx.QueryRow(ctx, `UPDATE briefs SET text = $2, version = version + 1 WHERE id = $1 RETURNING version`,
> 52	 52 │ 			id, text).Scan(&v); err != nil {
> 53	 53 │ 			return err
> 54	 54 │ 		}
> 55	 55 │ 		_, err := tx.Exec(ctx, `INSERT INTO brief_versions (brief_id, v … [29338 more characters]


> tool: Bash — Read audience, crm, prompt

> result:   1 │ // Package audience evaluates a rule against the tenant's CRM: validate (DSL pipeline), count, and
>   2 │ // break the audience down stage by stage for the sankey.
>   3 │ package audience
>   4 │ 
>   5 │ import (
>   6 │ 	"cmp"
>   7 │ 	"context"
>   8 │ 	"encoding/json"
>   9 │ 	"fmt"
>  10 │ 	"slices"
>  11 │ 	"strings"
>  12 │ 	"time"
>  13 │ 
>  14 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
>  15 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
>  16 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/pipeline"
>  17 │ 	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
>  18 │ )
>  19 │ 
>  20 │ // Query is … [26109 more characters]


> tool: Bash — Check DB schema nullability and jet date literals

> result: scc-backend/
> scc-client/
> scc-db/
> scc-docs/
> scc-infra/
> scc-seed/
> .dockerignore  23B
> .gitignore  40B
> CLAUDE.md  1.6K
> DECISIONS.md  10.3K
> DISCUSSION.md  26.1K
> Makefile  2.3K
> README.md  26B
> docker-compose.yml  2.6K
> brief/
> crm/
> README.md  432B
> (eval):1: no matches found: --include=*.sql
> v2@v2.16.1/
> ~/go/pkg/mod/github.com/go-jet/jet/v2@v2.16.1/internal/jet/literal_expression.go:147:func TimestampzT(t time.Time) TimestampzExpression {
> ~/go/pkg/mod/github.com/go-jet/jet/v2@v2.16.1/internal/jet/literal_expression.go-148-	return TimestampzExp(Literal(t))
> ~ … [2090 more characters]


> tool: Bash — Read DB schemas

> result: scc-db/README.md
> scc-db/crm/init/03-roles.sql
> scc-db/crm/init/01-schema.sql
> scc-db/crm/init/02-data.sql.gz
> scc-db/brief/init/01-schema.sql
> -- Briefs: what the marketer asked for. Owned by the brief service.
> -- Statuses are defined in Go (brief/brief.go), the single place for them.
> CREATE TABLE briefs (
>   id         bigserial PRIMARY KEY,
>   text       text NOT NULL,              -- the latest version's text
>   version    int NOT NULL DEFAULT 1,     -- the latest version number
>   status     text NOT NULL,
>   created_at timestamptz NOT NULL
> );
> 
> -- Every version of a brief. Never updated: a clarific … [2112 more characters]


> tool: Bash — Read client core files

> result: 94 api.ts
> 20 main.ts
> 103 App.vue
> 41 components/AudiencePanel.vue
> 80 components/BriefView.vue
> 31 components/FeedbackPanel.vue
> 46 components/NewBrief.vue
> 66 components/Questions.vue
> 80 components/Sankey.vue
> Σ 561
>  1 │ // Types mirror the Go structs of scc-backend/brief-service. Keep them in step.
>  2 │ 
>  3 │ export type Tenant = { id: string; name: string; sector: string; currency: string }
>  4 │ 
>  5 │ export type Overview = {
>  6 │   tenant: Tenant
>  7 │   contacts: number
>  8 │   sms_granted: number
>  9 │   email_granted: number
> 10 │   events: { page_view: number; cart_add: number; purchase: number  … [16492 more characters]


> tool: Bash — Read remaining client components, guard, go.mod

> result:  1 │ <script setup lang="ts">
>  2 │ // The audience as a sankey. One column per filter, in funnel order, then consent. Every column has
>  3 │ // the same height: it is 100% of the people who reached that filter, split into segments (e.g.
>  4 │ // İstanbul / Ankara / İzmir / other cities). The kept segments (coloured) flow on to the next
>  5 │ // column; the dropped ones (grey) stop.
>  6 │ import { computed } from 'vue'
>  7 │ import { fmt, type Stage } from '../api'
>  8 │ 
>  9 │ const props = defineProps<{ stages: Stage[] }>()
> 10 │ 
> 11 │ const H = 260 // column height
> 12 │ const colW = 16
> 13 │ const ga … [15147 more characters]


### Claude · 2026-12-05 22:19

Nothing was run; every finding below is from reading the code. Paths are relative to `~/Projects/InsiderCase/scc/scc-backend` (B) and `~/Projects/InsiderCase/scc/scc-client/src` (C).

## Part 1: Review

**Correctness bugs, in priority order**

1. **Replan can corrupt state.** `B/brief-service/planning/service.go:202-208` writes the plan, then `SetStatus`. Replanning an `audience_ready` brief where the AI now says clarify or reject stores the plan, the transition is refused (`brief/brief.go:54`), and the API returns 409. GET then shows questions under an `audience_ready` badge. Check the transition first and do both writes in one transaction.
2. **Concurrent answers both pass.** `service.go:71-97` checks `plan_id`, but `brief/store.go:51` bumps the version unconditionally and the new plan only lands about 10s later. Two tabs or a real double-submit give two versions and two plans. Add `AND version = $expected`.
3. **`reference_at` is not the moment used.** `service.go:184` resolves windows with one `Clock()` call; `:199` stores a second one. "Counts as of" is off by the AI latency.
4. **Channels are ignored in the consent stage.** In `audience/audience.go:131-136`, an "SMS only" rule still draws "Email only" as kept.
5. **Missing fields decode as zero.** In `dsl/pipeline/decode.go:140-169`:
   - `{}` is accepted as "everyone".
   - `{"kind":"more_than"}` or `"value":null` becomes "more than 0".
   - Age `at_most` without `years` becomes 0.
   - In `planning/answers.go:44-55`, `{"kind":"option"}` selects option 0 and a missing `question` means question 0.
6. **Contradictions missed** (`dsl/validate/contradictions.go`):
   - Two disjoint `in` conditions on one field (city in [İstanbul] and city in [Ankara]) pass.
   - `fewer_than 1` is not treated as `never`.
   - `at_least 3` with `fewer_than 2` in the same window passes.
7. **Option counting is fragile** (`service.go:324-362`). Every option of every question starts an AI call at once, up to two attempts each. One 429 fails the whole plan and the rest are not cancelled. The option's validated rule is thrown away and rewritten by the AI after the answer, so the final count can differ from the one shown.
8. **Leap day.** `dsl/compile/compile.go:98`: on 29 Feb, `AddDate(-N,0,0)` rolls to 1 Mar, so someone turning N the next day already counts.

**UI bugs**

- `C/components/Sankey.vue:23,66`: an empty stage shows a total of "1" (`|| 1` is also displayed).
- `Sankey.vue:72`: segments under 11px get no label, which usually hides the kept segment of a narrow funnel.
- `C/App.vue:44-50`: `show()` sets the view, pushes the route, and the watcher sets "Loading…" and refetches.
- `App.vue` / `NewBrief.vue`: navigating away during the ~10s create or answer most likely drops the emit (Vue ignores emits from unmounted components), so the sidebar stays stale.
- `C/components/BriefView.vue`: a 409 "stale" shows the error but does not reload.
- `C/api.ts:74-76`: a non-JSON 200 becomes `{}` cast to `T`, with no runtime check of the union.

**Null/optional still leaking**

- `store.go:139` returns a nil `*PlanRecord`; `service.go:174-177` then fabricates a plan with id 0 and zero times, which the UI renders as year 1. This should be `NotPlanned | Planned`.
- `Rule.Channels` uses empty for "both" (`dsl/rule/rule.go:11`).
- `Interval.From` uses zero for "unbounded" (`dsl/rule/interval.go:8`).
- `nextStatus` returns `("", false)`.
- `Audience.Stages` is empty for counts-only, so one type has two shapes.
- `Outcome` and `Reading` are not sealed (`planning/outcome.go:15`, `planner/planner.go:71`).

**Simplifications**

- Kind strings live in three places (`rule/unions.go`, `pipeline/decode.go:81-105`, `llmschema/llmschema.go:22-43`). One table per union should feed the factory, the schema and the marshalling; that also removes 14 `MarshalJSON` methods and the map round-trips in `withKind` and `strictInto`.
- `errgroup` with `SetLimit` (already in `go.sum`) replaces the WaitGroup, channel and service-level mutex at `service.go:39`.
- `keptStage` (`audience.go:188-200`) runs two consent-joined counts per stage, and "before" equals the previous "after". Carry the total forward.
- Field labels, order and plurals are spread over `compile.go:188`, `audience.go:209,247` and `describe.go:65,124`. Move them to the catalog.
- `SetStatus` (`store.go:69-78`) is read-then-write; one `UPDATE … WHERE status = ANY($allowed)` does it.
- `kindsOf` (`decode.go:131`) puts kinds in random map order into the text sent back to the AI.
- TS types are hand-mirrored (`api.ts:1`); generate them from an OpenAPI spec.

## Part 2: Advisory

Library links are from memory, not checked live.

**A. Campaign aggregate.** Recommendation: a new `campaign` aggregate in the same binary, in new packages (`campaign`, `message`, `delivery`), not a new service.
- The brief ends at `audience_ready`; the campaign references `plan_id`.
- States: `draft → approved → sending ⇄ paused → completed | stopped`. "Messages ready" is not a state; it is "has a valid message version".
- Frozen at approval, in one transaction: rule hash, message version id, and the recipient snapshot as `deliveries` rows (contact_id, channel).
- Re-evaluate the rule at approval and show the delta against the planned count.
- The CRM is a separate database, so copy ids with pgx `CopyFrom`. Read address, first_name and consent fresh at send time.

**B. Sending.** Recommendation: the `deliveries` table is the outbox and the queue; skip River.
- Add `UNIQUE (campaign_id, contact_id, channel)`.
- One dispatcher per channel claims with `FOR UPDATE SKIP LOCKED` plus a lease (`locked_until`), and never holds a transaction during HTTP.
- River ([riverqueue/river](https://github.com/riverqueue/river)) would add a second state store (`river_job`) beside the domain rows. As far as I recall its pause is per queue, not per campaign, and the open-source version has no rate limit; verify before relying on that.
- Never twice: send the delivery id as `Idempotency-Key`; a retry after a timeout reuses it and the provider deduplicates.
- Pause and stop: the claim query joins `campaign.status = 'sending'`, so resume needs no extra code.
- Rate: [`x/time/rate`](https://pkg.go.dev/golang.org/x/time/rate), one limiter per channel at 100/s, single sender instance (write that in DECISIONS).
- Retry: [cenkalti/backoff](https://github.com/cenkalti/backoff) with exponential backoff and jitter, 5 attempts. A 429 honours `Retry-After` and does not use an attempt. A 4xx goes straight to `dead`.
- Row statuses: `pending | sending | sent | skipped(reason) | dead`.

**C. Message generation.** Recommendation: one structured streaming call with fields in the order `sms, email_subject, email_body`.
- Forward the JSON text deltas over SSE (plain `net/http` with `Flusher`, or [tmaxmax/go-sse](https://github.com/tmaxmax/go-sse)).
- The client reads the POST stream with [fetch-event-source](https://github.com/Azure/fetch-event-source) and renders with a partial-JSON parser.
- On stream end, code validates: only `{{first_name}}` as a placeholder, SMS ≤160 and subject ≤80 after substituting the longest first_name in the snapshot. On failure, retry once with the problems, then show it flagged for the human.
- Hard limit is 160 characters, as the case says. Show encoding and segments as information: ş, ğ, ı, İ, ç force UCS-2 at 70 per segment, so a 160-character Turkish SMS is 3 segments. [warthog618/sms](https://github.com/warthog618/sms) does the counting. Skip the Turkish shift tables.
- Edits: each save is a new `message_versions` row (source `ai | human`) through the same validator. Approval pins a version; nothing is editable after approval.

**D. Mock provider.** Recommendation: a separate container with a real HTTP boundary.
- `POST /{channel}/messages` with `Idempotency-Key`.
- Failure model, seeded and set by env: 5% 500s, 429 with `Retry-After` above about 110 requests/s plus random ones, latency p50 50ms and p99 2s, 1% timeout after accepting, 400 for a malformed address.
- `GET /stats` returns accepts per key and the peak per-second rate per channel. Tests assert at most 1 per key and at most 100/s.

**E. Risks and cuts.**
- No API key on the grader's machine: `docker compose up` must work with scripted generation.
- Consent revoked after approval: re-check at send time.
- The seed has malformed emails and phones on purpose: validate with [nyaruka/phonenumbers](https://github.com/nyaruka/phonenumbers) and `net/mail`, and mark `skipped`.
- Killing the sender mid-run must not produce duplicates; test it against `/stats`.
- Empty first_name needs a fallback.
- Pause must take effect within about a second.
- `README.md` is 26 bytes today; `.env.example` and the ai-sessions export are still to do.
- Metrics: [prometheus/client_golang](https://github.com/prometheus/client_golang).
- Cut: River, extra services, more sankey polish, scheduling, parallel option counting beyond a limit of 3.
- Fix first: Part 1 items 1-3.
