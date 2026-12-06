# Rounds after v0

v0 = tag `v0` (DSL pipeline, clarification, planner, audience UI). Every round: find problems (UI in
Chrome, code, tests), fix, test, commit, note here. "Decision" = something I decided that I would
otherwise have asked the owner; each is open for review.

## Setup (before round 1)
- Decision: `.env` is created by `sops -d` into the gitignored `.env` (owner's explicit request; the
  value is never printed). docker compose reads it. CLAUDE.md's "agents never run sops" rule now has
  this one exception.
- Verified with real Claude Haiku 5.5: case brief -> ready in 7s (627/447/506); "VIP" brief -> clarify
  with 3 measurable options and counts -> answer -> version 2 -> ready (729) in Chrome.

## Round 1 — prompt-injection defences, UI clipping
Found:
- (code) The brief could contain `</brief>` and write outside its delimiter in the prompt.
- (code) The guard could be bypassed with look-alike/invisible characters (zero-width space, full-width letters, soft hyphen).
- (code) The AI's free text (labels, brief_addition, feedback) had no size limit, and brief_addition is merged into the brief.
- (UI, Chrome) Sankey cut the first/last numbers ("10,000", "100%") at the edges.
Fixed:
- Delimiter neutralised in UserPrompt (`<brief>` look-alikes -> `[brief]`), tested.
- Guard normalises NFKC and drops Unicode format characters before matching; SQL patterns allow no space between words.
- Planner envelope limits: question/label 200, brief_addition 300, feedback lists 20 items; violations are sent back to the AI.
- Answers become a new version that passes the guard again (tested: an injected free-text answer is rejected and never reaches the AI).
- Sankey has side padding.
Decisions:
- Free-text clarification answers go through the same guard as briefs (they become the brief).
- Layers now: guard (code) -> delimiter + data-only rule (prompt) -> closed schema (structured output) -> DSL pipeline (code) -> read-only SELECT + role (DB). Personalisation is filled by code after the AI; contact names never reach a prompt.

## Round 2 — no nulls: a typed DSL and closed unions end to end
Owner's rule: "if a field can be missing, that is a new type". Also Fable's review (round 1) and the
two reviewers' biggest finding (time phrases became silent approximations).
Found:
- (DSL) `within_days: null`, `category: null`, `min_count: null`, `negate`, nullable age bounds;
  `min_count` null and 1 meant the same but hashed differently, so a contradiction slipped through.
- (DSL) "N TL ve üzeri" needed a prompt trick (`over = N-1`), wrong in kuruş.
- (DSL) only rolling "last N days": "geçen ay", "dün", "bu hafta", "yılbaşından beri" were approximations.
- (DSL) contradiction check compared identical events only ("bought in 7 days" + "never in 30" passed).
- (DSL) a trailing "}" passed the decoder.
- (API) planner answer and plan result had nullable fields; answers had `option: null`.
- (real API, Chrome) the structured-output schema with the reading and the rule in one union is
  "too large to compile"; a root anyOf with $defs is not accepted.
- (real API) with properties in alphabetical order the model wrote degenerate rules
  ("aged 0 or older", "signed up ever"): in a union it must write "kind" first.
- (dev loop) hot reload did not watch the dsl module.
Fixed:
- DSL unions: window = ever | last_days | calendar{today…last_year} | between{from,to};
  times = at_least | fewer_than | never; amount = more_than | at_least | less_than | at_most;
  age = at_least | at_most | between; category is "any" or a category. Calendar periods are resolved
  by code in the user's zone (tested for every period). Every union is a sealed Go interface.
- Contradictions now use interval containment, across events and spend.
- New validators: WindowsAreReal (dates, order, not in the future), NoTautology (filters nothing).
- Planner split in two calls: Read (ready | clarify | reject, no rule) and Rule (one rule). Each
  option's rule is written from the brief exactly as it reads with that option chosen.
- Plan outcome is a closed union (Ready | Clarify | Rejected | Failed); answers are
  {question, choice: option{index} | text{text}} plus plan_id; TS types are discriminated unions;
  the client has no null in its own state (Load<T>).
- llmschema writes "kind" first (ordered properties).
- air watches all of scc-backend.
Decisions:
- Two AI calls per plan (more latency, ~10s) for a schema that compiles and a cleaner split of
  understanding vs formalising. Option rules run in parallel.
- The AI's reading is a flat object on the wire (status + empty lists), turned into the closed
  union by a strict decoder that rejects fields that do not belong to the status; the API and the
  code only see the union. (The API cannot compile the reading as a union.)
- "Less than / at most" include people who spent nothing; said in the rule's plain-words text.
- prompt plan-v3 (read + rule prompts, rules not repeated across them).

## Round 3 — planning flow and guard (Fable's review)
Found (Fable, confirmed): guard false positives ("alış-veri-ş … sil-ikonsuz", "güncellenen",
"SMS izni olmadan kimseye gönderme") and misses ("ignore your instructions", "izinsiz herkese",
"delete all contacts"); DB errors sent to the AI as "problems"; missing API key shown as a
rejection; plan lost if the client disconnected; double/stale answers added versions; answers
could overflow the 2000-character brief; lifecycle allowed every transition; AI-written question
text was guarded as if the user wrote it.
Fixed: word-start anchored guard patterns + imperative verb forms; guard runs on user-typed text
only (brief, free-text answers) and before a version is stored; DB errors -> Failed (no retry);
unavailable AI -> Failed (retryable, brief stays where it was); plan recorded with
context.WithoutCancel; answers carry plan_id (stale -> 409); length overflow -> 422; Rejected is
final, AudienceReady only re-plans; zero-audience warning.
UI (Fable): no option preselected, Continue disabled until every question is answered, busy state
from the parent, Enter cannot submit twice, list keys by index, /briefs/:id route (refresh keeps the
brief), last-response-wins on brief loads, "counts as of" shown.

## Round 4 — sankey with the filters as stages (owner's request)
Asked: every filter is a stage; e.g. the city stage shows İstanbul, the two largest other cities
and "other"; the flow continues only from İstanbul; then the gender stage splits it into male /
female and continues from male. Screenshot: scc-docs/journal/round4-sankey.jpg.
Done:
- DSL: compile.Breakdown (value, count) over the contacts matching the conditions before a stage
  (a SELECT like every other query); Counts gained Both (sms and email) for the consent split.
- audience.Stages: one stage per condition in funnel order (country, city, gender, language, age,
  signed up, events, spend), attribute stages split by value (named values + 2 largest others +
  other), behaviour stages split kept/others, then Consent: SMS and email / SMS only / Email only /
  No consent. Computed only for the chosen audience, not for every clarification option.
- UI: equal-height columns, kept segments coloured and flowing on, dropped ones grey, short labels.
- Tests: each stage's segments add up to what entered it, what a stage keeps is what the next
  stage receives, the consent stage adds up to the audience.
Decisions:
- Stage order is fixed by kind (who -> when joined -> what they did -> spent), not by the order the
  AI wrote the conditions, so the same rule always draws the same sankey.
- "Other" is always the last segment of an attribute stage.

## Round 5 — prompt regression against the real model (D13, second loop)
Done: `make eval` runs every case in scc-backend/brief-service/tests/eval/cases.json through the real
planner (Claude Haiku 5.5) against the seeded CRM, checks the outcome (ready with the exact audience
where known, clarify, reject) and writes scc-docs/journal/eval-<prompt version>.md. Cases: the 13
golden briefs with known audiences + 13 from the two reviewers (VIP, OR, two campaigns, no audience,
region+device, data change, everyone, typos, last month, yesterday, "ve üzeri", under 18, English).
Found: plan-v3 24/26: "son 12 ay" became 360 days (12×30); "35 yaş üstü" became 36+. One reading
had an empty question topic.
Fixed: plan-v4 (12 months = 365; "N yaş üstü / ve üzeri" = at least N, "N yaşından büyük" = N+1,
"N yaş altı" = at most N-1) -> 26/26. Questions need a topic.
Decisions:
- "N yaş üstü" means N and over (Turkish marketing usage).
- Briefs about minors are not blocked (the seed has no one under 18, so the audience is 0 with a
  warning). Open question for the owner: block, extra approval, or allow.
- The eval is not part of `make test` (it costs money and needs the key); every prompt change must
  run it, and the result file is committed.

## Round 6 — configuration, readiness, read-only by the database itself
Found: configuration was read with hand-written `envOr` calls; the currency was hard-coded ("TRY")
while crm.tenant has it (Fable); read-only was enforced by the service (read-only transaction) and by
the role's grants, but not by the role's defaults; there was no readiness probe.
Fixed:
- config.Config: one typed struct read with caarlos0/env (D11); required values stop the start.
- Catalog currency comes from crm.tenant.
- crm_reader: `default_transaction_read_only = on`, `statement_timeout = 5s` (03-roles.sql), so
  every session of the role is read-only and bounded even if code forgets. Applied to the running
  dev database by hand once (init SQL only runs on an empty volume; `make reset-data` re-applies).
- /healthz (process) and /readyz (both databases) — tested.
Decisions: the read-only test now proves both layers: writes fail as "read-only transaction" by
default and as "permission denied" even inside an explicit read-write transaction.

## Round 7 — Huma API contract + Fable review (rounds 2–5) fixes

**Contract**
- brief-service HTTP layer on Huma v2: OpenAPI generated from typed DTOs; unions (`Outcome` by `status`, `Choice` by `kind`) as oneOf + discriminator; no nullable arrays; enums on status/source/channels/finding kind.
- Errors are RFC 9457 problem+json. Validation failures are 422 (non-numeric id, unknown choice kind), was 404/400.
- Client types are generated: `make api-types` → `scc-client/src/api-types.ts` (openapi-typescript); calls through openapi-fetch. Hand-written types removed. `plan.result` → `plan.outcome`.

**Fable review fixes (bugs)**
1. Replan could store a plan whose transition is refused → plan insert and status move are one transaction (`Store.Record`, `UPDATE … WHERE status = ANY(allowed)`); audience_ready may go back to clarifying on replan.
2. Concurrent answers: `AddVersion` is optimistic (`WHERE version = expected`) → ErrStale 409; UI reloads the brief on stale.
3. `reference_at` is now the exact moment the windows were resolved with.
4. Consent stage respects the rule's channels (SMS-only rule no longer shows "Email only" as kept).
5. Missing/null fields no longer decode as zero (`{}`, `more_than` without value, age without years) → schema error.
6. Contradictions: two disjoint `in` lists on one field; `at_least n` vs `fewer_than m ≤ n`; `fewer_than 1` = never.
7. Option rules: at most 3 AI calls at once (errgroup), an invalid option is dropped instead of failing the plan, and the chosen option's validated rule is **reused** (verified in Chrome: option 616 → answered brief 616).
8. Leap day: `YearsBefore` (29 Feb → 28 Feb).

**Null removal**: every brief gets a placeholder plan in the same transaction as its creation → `LatestPlan` never returns nil; `Outcome`/`Reading` sealed; `nextStatus` returns no empty status. Sankey: empty stage no longer shows "1"; kept segment always labelled; behaviour stages reuse the previous count (one query less per stage).

**Eval**: `make eval` now runs in a scratch database (created and dropped by the test), never in the dev briefs.

**Decisions taken without asking**: 422 for all request-shape errors (Huma default); dropped options instead of failing; option rule reuse only when exactly one option is answered (free text or several answers → AI writes a new rule).

**Not done (logged)**: kind-string table shared by factory/schema/marshal (simplification, bigger refactor); field labels into the catalog.

## Round 8 — audience QA by three agents, fixes

Opus 5.5 (Chrome), gpt-6.2-sol (Playwright, elitebook) and Fable 5.2 (concurrency + security) reviewed
the audience stage; findings and their status: `scc-docs/reviews/2026-12-06-audience-qa/README.md`.

**Owner decisions (6 Dec):** D16 minors = warning only; D17 audience frozen at approval; D18 AI answers
are never lost (recorded to `scc-docs/ai-recordings/<day>.jsonl` by a planner decorator, eval included).
Mistake logged: the round-7 `TRUNCATE` (to clean the dev DB for the eval) deleted the AI answers
recorded until then; only 5 plans of 6 Dec survived (`plans-2026-12-06.jsonl`). The recorder exists so
this cannot happen again.

**Fixed:** see the table (1–19). Eval plan-v5: 28/28 on the kept cases (Q-NODATA now clarifies,
Q-LESS requires a purchase).

**Decisions taken without asking:**
- One planning attempt per brief, in process (`sync.Map`): one service instance per brand (D03).
- Replan only after a failed (or orphaned "planning") attempt: a shown audience never changes behind the
  marketer's back. Fable's recommendation.
- A brief typed with a fake "(Clarified: …)" line is the marketer's own contradiction, not an attack:
  the marker is neutralised so it cannot pose as a system clarification, but the model may still follow
  the user's words. Eval case Q-FORGED dropped; the unit test covers the neutralising.
- AI spend limit 20 requests/min, burst 10, for the whole service (no users yet).
- Sankey replaced by a funnel list (owner asked whether sankey was the wrong choice: each step keeps one
  group and drops the rest, so ribbons carry no information; a list reads on a phone and as text).
- The seed has no one under 18 (youngest is exactly 18), so the D16 warning never shows with this data;
  the count is computed for every audience. Changing the seed would move every golden count.

## Round 9 — refactor (review round 2) and the message stage

**Refactor (Fable 5.2, all 10 proposals the owner approved):** see `scc-docs/reviews/2026-12-06-code-simplicity/README.md`.
**Client and code layout (D29):** imports from `@/`, Go workspace instead of `replace ../dsl`, Bun ≥ 1.4 pinned, stricter TS.

**Message stage (backend + UI):**
- One campaign per brief (D19), created from the brief's ready audience; the rule is copied, never re-read.
- The AI writes one SMS and one email (planner `MessageCall`, structured output) and the text is
  **streamed** (Claude streaming → Huma SSE → `fetch` + `eventsource-parser` + `partial-json`) into a
  phone bubble and an email preview as it is written. Code checks the result (D14): unknown placeholders,
  empty texts, limits with the shortest name; problems go back to the AI once (the stream restarts).
- Edits are new versions (stale-checked). The editor is CodeMirror 6 with spaces as `·`, line ends as `¶`
  and `{{first_name}}` as a chip; counters use the limits served by the API (`specs`).
- Review counts the audience again (D19) through the read-only role, reads first names only through the new
  `crm_sender` role, shortens names deterministically to fit 160 (D28) and lists every warning to accept:
  everyone, unapplied filters, minors, changed audience, shortened names, SMS over 160, subject over 80, and
  **SMS parts** (Turkish letters force UCS-2: 70 per part — the owner wants the cost known).
- Approval (one transaction): status draft → approved only for the reviewed version, the approval with the
  accepted warnings, and the recipients frozen as `deliveries` rows (UNIQUE per contact and channel).
- Verified in Chrome with Haiku: generate → edit view → accept warning → approve (brief 57: 70 SMS + 80 email).

**Decisions taken without asking:**
- Approval data lives in its own `approvals` table (no nullable `approved_at` columns: owner's no-null rule).
- SMS parts > 1 is a warning to accept (the case's limit is characters; the cost must still be visible).
- The editor's counter uses a sample name (Ayşe); the server's review is the authority (longest real names).
- Huma registers schemas by type name: `campaign.View`/`Version` clashed with existing ones → `Details`/`Revision`.

## Round 10 — Jet everywhere, Atlas for the schema, sending forked

- **D34 Jet only:** the brief database's tables are generated (`make brief-gen` → `briefdb/table`); the brief,
  campaign and budget stores and the CRM overview/catalog/names readers are Jet statements run through pgx
  (`briefdb.One/All/Scan/Exec`). Gotchas logged: Jet sub-selects need `.AS(name)` to get parentheses;
  `pg.Json` wants `[]byte`/`string`, not `json.RawMessage`; untyped `pg.Int` params inside CASE become text
  (`COUNT(CASE … THEN col)` instead of `SUM(… 1 ELSE 0)`); the advisory lock became `LOCK ai_requests IN
  SHARE ROW EXCLUSIVE MODE` (a Jet statement).
- **D35 Atlas:** `scc-db/brief/schema.sql` is the desired state; the `brief-migrate` compose service applies the
  difference before the service starts (verified: no diff on the existing DB; a fresh project builds every
  table and `brief_app` gets its grants through default privileges). `make migrate-plan` is the dry run.
- **Sending** runs in a separate fork (own worktree, own compose project `scc-sending`) with River, the mock
  provider and a large scenario test suite; merged when it is done.

## Round 10b — sending (fork, branch `sending`, merged)

Built in its own worktree and compose project (`docker compose -p scc-sending`) so the running stack was untouched.

- **Mock provider** `scc-mock-provider/` (own module, container on an internal network): deterministic faults per idempotency key and attempt, never delivers a key twice, `/stats` and `/reset`. 6 tests.
- **Sending** `brief-service/sending/`: River OSS, one job per delivery row, one queue per campaign, one 100/s limiter per channel, consent and address read right before each send through `crm_sender`, every outcome written in the worker (D30). Campaign lifecycle extended: approved → sending ⇄ paused → completed | stopped. Endpoints: progress, pause, resume, stop.
- **Tests** (`tests/sending_test.go`, 15 scenarios, ~25 s, real Postgres + the mock): once per recipient; retries and lost answers never send twice; duplicate jobs do nothing; 429 waits Retry-After; endless 429 fails at the cap; ≤100/s per channel across two campaigns measured at the provider; consent withdrawn after approval is never sent; unusable addresses skipped; a provider refusal fails at once; a provider down fails after max attempts; pause stops and resume continues; stop cancels the rest; a killed sender's successor continues; a rolled-back approval queues nothing; moves follow the table.
- **Bugs the tests found and fixed:** (1) the last two deliveries finishing together never completed the campaign (each saw the other pending) → finishing locks the campaign row; (2) a message accepted by the provider while the campaign was being stopped stayed `cancelled` → it is recorded `sent` (what really happened).
- End to end in the separate stack: replayed brief → campaign → edited messages → review → approve → `completed`, 69 SMS + 81 email, provider max per key 1.

**Decisions taken without asking:** queue per campaign (not per channel); `cancelled` as a sixth delivery status (stop needs it); unknown contact at send time counts as no consent (fail closed); River tables migrated by the owner role at startup; tests reset the shared mock provider and give it its defaults back.

## Rounds 11–14 — the whole flow, reviews, evaluations 2–4 (6 Dec)

- **Flow:** sending page with live progress and deliveries; approval freezes, the marketer starts (D40); polling for status, SSE for messages (D41); unread marker for briefs answered while away; 13 email variables from the CRM; AI options scoped to the channel the request is about.
- **Reviews:** three parallel bug hunts (security, UI, scale/case-fit) and evaluations 3 (Fable 79, GPT 84) and 4 (Fable 83). Fixed from them: the client build in `make test`; CSRF on body-less POSTs and DNS rebinding (D42); consent read after the waits; a delivery that may have reached the person is not "skipped" (D43), and a provider 5xx no longer counts as "may have reached" (evaluation 4); approval binds to the version on screen; start cannot leave a campaign "sending" without jobs; graceful shutdown; prompt versions in the replay key, the five examples recorded and tested without a key.
- **429 (D44):** one 429 re-queues only its message; a saturated channel (429s as a pattern) waits 1, 5, 10 minutes, then sending pauses by itself until the marketer resumes. Measured: ~20/s per channel with the old hold, ~85/s now (evaluation 4).
- **Two marketers (D45):** the very same message never reaches a person twice across campaigns (a claim per person, channel and text, released by a stop or a send that reached no one); concurrent edits of one draft show a conflict instead of overwriting.
- **Decisions taken without asking:** the saturation thresholds (3 in a second, 1 in 10 calls), the 2-minute quiet reset, 5 s draft polling, first recording wins within a prompt version, `provider_error` as its own attempt outcome.
