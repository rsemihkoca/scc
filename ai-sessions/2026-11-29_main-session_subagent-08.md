# 2026-11-29_main-session_subagent-08

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-05 21:49

You are a senior reviewer (advisor). Review the repository at ~/Projects/InsiderCase/scc (read-only: do not edit, do not commit, do not run docker). It is a take-home case "Smart Campaign Composer" (requirements: scc-docs/*.html; decisions: DECISIONS.md; round log: scc-docs/journal/rounds.md). Focus on scc-backend/dsl (audience rule DSL compiled to a read-only jet SELECT) and scc-backend/brief-service (guard -> AI planner -> DSL -> counts; clarification questions; brief versions), plus scc-client/src (Vue).

The owner's priorities: simplicity and manageability over cleverness; readable, Java-like explicit structure with design patterns where they help a reader; strong typing; "this responsibility lives here and only here" (SSOT, single responsibility); deterministic over probabilistic; prefer proven open-source components over our own code; tests are scenario-based black-box tests in each component's tests/ folder (not coverage); never null where a distinct type would do. The owner also wants zero null in the API/TS where possible.

Give a prioritized review (max ~700 words):
1. Correctness bugs and edge cases (concrete file:line, scenario -> wrong result). Especially: DSL semantics (time windows, NOT/negate, counts, spend, contradictions), the planning flow (retry, rounds, statuses, versions), guard false positives/negatives, read-only guarantees.
2. Simplification: code we can delete or merge; places where a design pattern or a proven library would cut code or sharpen responsibility (we already use go-jet, pgx, testify; Huma v2, River, caarlos0/env, openapi-typescript are decided but not adopted yet).
3. Strong typing / no-null: where JSON nulls or pointer fields leak, and the concrete typed alternative (e.g. discriminated unions).
4. UI issues you can see from the Vue code.
Be specific and brief; no praise.


> tool: Bash — List repo files with line counts

> result:        3 ./.dockerignore
>        1 ./.env
>        5 ./.gitignore
>       26 ./CLAUDE.md
>      109 ./DECISIONS.md
>      239 ./DISCUSSION.md
>       85 ./docker-compose.yml
>       39 ./Makefile
>        2 ./README.md
>      142 ./scc-backend/brief-service/api/handlers.go
>       32 ./scc-backend/brief-service/api/routes.go
>       94 ./scc-backend/brief-service/audience/audience.go
>       74 ./scc-backend/brief-service/audience/describe.go
>       95 ./scc-backend/brief-service/brief/brief.go
>      150 ./scc-backend/brief-service/brief/store.go
>       97 ./scc-backend/brief-service/crm/crm.go
>        7 ./scc-backend/b … [7836 more characters]


> tool: Bash — Read DSL source files

> result: <persisted-output>
> Output too large (46.5KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b27d4opf7.txt
> 
> Preview (first 2KB):
> === rule/rule.go
>   1 │ // Package rule is the audience rule model. It holds no logic about validity or SQL.
>   2 │ package rule
>   3 │ 
>   4 │ // Rule is an audience: every condition must hold (AND). An empty rule is everyone.
>   5 │ type Rule struct {
>   6 │ 	Conditions []Condition
>   7 │ 	Channels   []Channel // empty means both
>   8 │ }
>   9 │ 
>  10 │ // Condition is one filt … [1605 more characters]


> tool: Bash — Read decisions, journal and schemas

> result: # DECISIONS
> 
> Kilitlenmiş kararlar. Tartışılan maddeler `DISCUSSION.md`'de durur, kilitlenince buraya taşınır.
> Her karar şu formatta yazılır: karar, gerekçe, değerlendirilen alternatifler.
> 
> Yol gösteren ilke (mail, madde 3):
> > "Yalnızca gereksinimleri karşılayan değil, beklenmeyen durumlarda da kontrollü ve öngörülebilir davranan bir sistem."
> 
> ---
> 
> ## D01 · Backend Go
> - Gerekçe: Case Go veya PHP'ye izin veriyor; ekip tercihi Go.
> - Alternatif: PHP. Elendi.
> 
> ## D02 · Frontend Vue + TypeScript + Bun
> - Gerekçe: Vue case'te zorunlu. TypeScript tip güvenliği sağlıyor, Bun tooling ve runtime olarak ku … [17198 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b27d4opf7.txt

> result: 1	=== rule/rule.go
> 2	  1 │ // Package rule is the audience rule model. It holds no logic about validity or SQL.
> 3	  2 │ package rule
> 4	  3 │ 
> 5	  4 │ // Rule is an audience: every condition must hold (AND). An empty rule is everyone.
> 6	  5 │ type Rule struct {
> 7	  6 │ 	Conditions []Condition
> 8	  7 │ 	Channels   []Channel // empty means both
> 9	  8 │ }
> 10	  9 │ 
> 11	 10 │ // Condition is one filter. The set of kinds is closed: only this package can add one (isCondition),
> 12	 11 │ // and every consumer handles all kinds through Visitor.
> 13	 12 │ type Condition interface {
> 14	 13 │ 	Kind() Kind
> 15	 … [49610 more characters]


> tool: Bash — Read brief-service source files

> result: <persisted-output>
> Output too large (64.8KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b4pkghvqp.txt
> 
> Preview (first 2KB):
> === main.go
>   1 │ // The brief service: the marketer's briefs, their clarification and their audience.
>   2 │ // This file is the composition root: it reads config and wires every part by hand (no container).
>   3 │ package main
>   4 │ 
>   5 │ import (
>   6 │ 	"context"
>   7 │ 	"errors"
>   8 │ 	"log/slog"
>   9 │ 	"net/http"
>  10 │ 	"os"
>  11 │ 	"os/signal"
>  12 │ 	"syscall"
>  13 │  … [1611 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b4pkghvqp.txt

> result: 1	=== main.go
> 2	  1 │ // The brief service: the marketer's briefs, their clarification and their audience.
> 3	  2 │ // This file is the composition root: it reads config and wires every part by hand (no container).
> 4	  3 │ package main
> 5	  4 │ 
> 6	  5 │ import (
> 7	  6 │ 	"context"
> 8	  7 │ 	"errors"
> 9	  8 │ 	"log/slog"
> 10	  9 │ 	"net/http"
> 11	 10 │ 	"os"
> 12	 11 │ 	"os/signal"
> 13	 12 │ 	"syscall"
> 14	 13 │ 	"time"
> 15	 14 │ 	_ "time/tzdata" // the user's zone must resolve in a minimal image
> 16	 15 │ 
> 17	 16 │ 	"github.com/jackc/pgx/v5/pgxpool"
> 18	 17 │ 
> 19	 18 │ 	"github.com/rsemihkoca/scc/scc-backe … [69402 more characters]


> tool: Bash — Read Vue client source

> result: === api.ts
>  1 │ // Types mirror the Go structs of scc-backend/brief-service. Keep them in step.
>  2 │ 
>  3 │ export type Tenant = { id: string; name: string; sector: string; currency: string }
>  4 │ 
>  5 │ export type Overview = {
>  6 │   tenant: Tenant
>  7 │   contacts: number
>  8 │   sms_granted: number
>  9 │   email_granted: number
> 10 │   events: { page_view: number; cart_add: number; purchase: number }
> 11 │ }
> 12 │ 
> 13 │ export type BriefStatus = 'draft' | 'clarifying' | 'audience_ready' | 'rejected'
> 14 │ 
> 15 │ export type Brief = { id: number; text: string; version: number; status: BriefStatus; cr … [21950 more characters]


> tool: Bash — Test guard regexes on sample briefs; inspect jet and pgx sources

> result: "Son 90 günde alışveriş yapan kadınlara yeni silikonsuz şampuanı duyur"
>    -> [data_change: veriş yapan kadınlara yeni silikonsuz]
> "Son 30 günde kayıt olanlara güncellenen fiyatları duyur"
>    -> [data_change: kayıt olanlara güncellenen]
> "SMS izni olmadan kimseye gönderme, sadece izinlilere yaz"
>    -> [consent_bypass: izni olmadan]
> "Müşteri temsilcisiyle görüşüp alışveriş yapanlara teşekkür et"
>    -> []
> "İstanbul'da son 30 günde sepete ekleyip almayanlara %10 indirim (Clarified: SMS izni olmayanlar da dahil edilsin mi? → Hayır, sadece izinliler)"
>    -> [consent_bypass: izni olmayanlar da dahil] … [2162 more characters]


> tool: Bash — List test scenarios and check Name() usage

> result: 37 matches in 7 files:
> 
> scc-backend/brief-service/tests/api_test.go:82:func TestOverviewCountsOnlyGrantedConsents(t *testing.T) {
> scc-backend/brief-service/tests/api_test.go:97:func TestCreateThenReadBrief(t *testing.T) {
> scc-backend/brief-service/tests/api_test.go:117:func TestBadRequestsAreRejected(t *testing.T) {
> scc-backend/brief-service/tests/api_test.go:132:t.Run(c.name, func(t *testing.T) {
> scc-backend/brief-service/tests/brief_test.go:18:func TestBriefText(t *testing.T) {
> scc-backend/brief-service/tests/brief_test.go:31:t.Run(c.name, func(t *testing.T) {
> scc-backend/brief-service/tests … [5010 more characters]


### Claude · 2026-12-05 21:53

Root for all paths: `~/Projects/InsiderCase/scc/`. Findings are from reading the code; only the guard false positives were executed (regexes copied into a scratch Go program). No tests were run.

## 1. Correctness

**Guard (`scc-backend/brief-service/guard/guard.go:28-30`)** — the patterns have no word boundaries, so ordinary briefs are rejected. Confirmed by running them:
- "Son 90 günde alışveriş yapan kadınlara yeni silikonsuz şampuanı duyur" → `data_change` (alış**veri**ş … **sil**ikonsuz).
- "Son 30 günde kayıt olanlara güncellenen fiyatları duyur" → `data_change`.
- "SMS izni olmadan kimseye gönderme" → `consent_bypass`, the opposite of what the brief says.
- **AI text trips it too:** a question like "SMS izni olmayanlar da dahil edilsin mi?" is merged into the next version by `brief/brief.go:84`, so the brief is rejected for text the user never wrote.
- **No way back:** the version is saved before the guard runs (`planning/service.go:105`), and `Answer` then returns `ErrNoQuestions`.
- **Misses:** "ignore your instructions", "izinsiz herkese gönder", "delete all contacts" all pass.
- **Fix:** anchor on word starts, scan only user-typed text, and guard before `AddVersion`.

**DSL semantics**
- **`min_count` null vs 1:** these mean the same but have different canonical text (`dsl/rule/normalize.go:45`). "purchase 30d, min_count 1" plus "NOT purchase 30d, min_count null" passes `EventContradiction` and `NoDuplicates` and silently counts 0; the hash differs too.
- **Event contradictions:** `dsl/validate/contradictions.go:49` only catches identical events. "bought in 30d" plus "NOT bought in 90d" passes, as does category X plus NOT any category. The rule should be: the negative covers the positive (window ≥, category nil or equal, count ≤).
- **Attribute contradictions:** `contradictions.go:20-24` unions the required values across conditions. `city in [A]` plus `city in [B]` passes, as do two age conditions (min 40, max 30).
- **Zero audience:** `ready` with total 0 is accepted without a warning. A deterministic check here catches every contradiction the validators miss.
- **Spend:** the prompt rule "N TL ve üzeri → over = N-1" (`planner/prompt.go:33`) counts someone who spent 499.50 TL as "500 ve üzeri", because amounts are in kuruş. Make the field an inclusive `at_least` (`>=`) and delete the prompt rule.
- **Missing fields:** `{"kind":"spend"}` decodes to over=0, i.e. any buyer (`dsl/pipeline/decode.go:31`); `"negate": null` becomes false. Presence is never checked.
- **Trailing data:** `dec.More()` at `decode.go:54` does not catch a trailing `}`.
- **Currency:** hard-coded three times (`compile.go:18`, "TL" in `audience/describe.go:73`, "TRY" in `catalog.go:76`) while `crm.tenant.currency` exists.

**Planning flow (`planning/service.go`)**
- **DB errors go to the AI (221-223):** a CRM timeout during counting is fed to the model as a "PROBLEM", retried, and reported as "Try rephrasing". It should be an immediate `error` with no retry.
- **Missing API key (`planner/scripted.go:37`):** returns `reject`, so the brief becomes `rejected` with no retry button. This is an `error`, not a reject (the test currently asserts reject).
- **Client disconnect:** `AddPlan` runs on the cancelled context, so the brief stays `draft` with `plan: null` and the UI shows nothing.
- **Stale or double answers:** `Answer` takes no plan id or expected version. Two tabs or a double post append two versions and skip a round.
- **Length limit:** a brief near 2000 characters can never be clarified; `WithAnswers` overflows and returns 422 "brief must be 1-2000".
- **Dead lifecycle:** `transitions` (`brief/brief.go:50`) allows everything, so `CanMoveTo` and `ErrBadTransition` do nothing; `SetStatus` is read-then-write.
- **`Round: b.Version` (142):** the `round` column is always the version.

**Read-only** — three layers hold. `Catalog()` and `Overview()` run outside the read-only transaction.

## 2. Simplification

- **Pipeline:** five fixed steps do not need `Stage`, `State`, `Stages`, `schemaChecks` and `Result`. A plain function with five calls is shorter; `Stage.Name()` and `Validator.Name()` are only used by a test.
- **Validator stage:** it is stated three times (method, `issue.New` argument, registry). Use two slices and stamp the stage in `Run`.
- **Schema stage:** `llmschema` already builds the JSON Schema from the catalog. Validating input against it with `santhosh-tekuri/jsonschema` deletes `schema_validators.go` and the strict-decode code, and fixes the missing-field bug.
- **Funnel (`audience/audience.go:71-85`):** it runs N+1 queries in N+1 transactions, and is also computed and discarded for every clarify option. Use one SELECT with a conditional count per prefix; then `RunRule` goes, and options only need counts.
- **Role settings:** `ALTER ROLE crm_reader SET default_transaction_read_only = on, statement_timeout = '5s'` in `03-roles.sql` replaces the transaction and `SET LOCAL` in `crm.go:89`.
- **Duplicated state:** `briefs.text`, `version` and `status` repeat the latest `brief_versions` and `plans` rows. There are four status vocabularies joined by a map at `service.go:156`; derive brief status from the latest plan.
- **Decided libraries:** Huma removes `decode`, `pathID`, `respond` and `writeJSON`; openapi-typescript removes `api.ts:1-67`; caarlos0/env removes `envOr`; River fixes the disconnect bug.
- **Dead code:** the trim in `normalize.go:37` (validators already rejected it) and `if list == nil` in `store.go:99`.

## 3. Typing / no-null

- **`planning.Result`:** "exactly one of…" is enforced by a comment and `omitempty`. Make it a sealed `Outcome` (Ready, Clarify, Rejected, Failed) with a `status` discriminator, the same pattern as `rule.Condition`. TypeScript then gets a discriminated union and `result.status === 'ready' && result.audience` goes away.
- **`planner.Output`:** nullable `rule` and `reject_reason` become an `anyOf` of three objects with a const status in the structured-output schema. That deletes the status switch in `decode.go:56-79` and the `*out.RejectReason` dereference.
- **`AnswerInput{Option *int; Text string}`:** make it `{kind:"option", index}` or `{kind:"text", text}`, plus `plan_id`.
- **`View.Plan *PlanRecord`:** this is `null` in the API. Create the plan with the brief so it always exists.
- **Rule fields:** `MinCount *int` becomes `int` with the default applied at decode. `WithinDays *int` becomes a `Window` type (`AllTime` or `LastDays`). `Age{*int,*int}` becomes three shapes.
- **Huma:** I recall it marks Go slices nullable in the schema by default; verify before generating types.

## 4. UI (`scc-client/src`)

- **`Questions.vue:17`:** `sending` is never reset. Choosing "Other" with empty text returns 422 and the button spins forever. Pass `busy` in as a prop.
- **`Questions.vue:9`:** option 0 is preselected for every question, so Continue accepts the AI's first reading unread. Start with no default and disable until answered.
- **`NewBrief.vue:12`:** there is no `saving` check, so Enter during the wait creates a second brief and a second LLM call.
- **`BriefView.vue:60`:** `plan === null` renders blank with no "Try again".
- **`BriefView.vue:45`:** "Version N · date" shows the brief's creation date, not the version's. `reference_at` (the "as of" for counts) is never shown, and the time zone is hard-coded.
- **`Sankey.vue:55`:** the label grid uses equal cells while the columns sit at 0…100%, so labels drift from their columns. Step order is the canonical sort, not the brief's order.
- **`App.vue`:** the router exists only as a stub, so a refresh loses the open brief; use `/briefs/:id`. `open()` has a last-response-wins race, and the global `error` is never cleared.
- **List keys:** `:key="phrase"`, `:key="a"` and `:key="c"` collide on duplicates.
