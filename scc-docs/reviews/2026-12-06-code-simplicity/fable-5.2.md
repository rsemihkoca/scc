# Code review: less code, more readable — Fable 5.2 (6 Dec 2026, commit 46c7b5f)

Read-only; nothing compiled. Line estimates are the reviewer's.

## Top 10 proposals (by (readability + lines removed) / effort)

1. **TanStack Vue Query** for load / poll / refresh + a typed `ApiError{status, detail}`
   (`App.vue:12-62`, `BriefView.vue:25-72`, `NewBrief.vue`, `api.ts`). Removes `Load<T>`, request counter,
   hand-written polling, and the regex on English error text for 409s. ≈ −80/+40. Risk low.
2. **One planner port method** (`Complete(ctx, Call, Input)`) instead of Read/Rule on five adapters
   (Claude, Replay, Scripted, Recording, Unconfigured); decoding once in a wrapper. Message generation then
   adds a `Call`, not a method on five types. ≈ −60/+25. Open/closed.
3. **Outcome and Choice defined once**: a registry `planning.Outcomes` drives `UnmarshalOutcome` and the
   Huma `oneOf`; no mirror structs in `api/dto.go`; no JSON round trip in `toDomain`. ≈ −75/+30. Risk
   medium (OpenAPI must stay identical — diff `api-types.ts`).
4. **Lifecycle as one typed transition table keyed by event** (`AudienceFound`, `QuestionsAsked`,
   `BriefRejected`, `AnswerRejected` → `Move{From, To}`), applied by the store as a conditional UPDATE.
   Removes `nextStatus`' dummy return, the override in `record`, `allowedFrom`. Reuse for the campaign.
   `qmuntal/stateless` only if guards/nesting appear (its state lives in callbacks; ours must be an
   UPDATE in the same transaction as River's inserts). ≈ −25/+20.
5. **DSL: one table per union** drives decode, marshal and the LLM schema (kinds are spelled in 3–4
   places, 16 identical `MarshalJSON`). ≈ −190/+110. Risk medium (reflection in the core; add a
   byte-identical schema snapshot test first).
6. **Pass `pipeline.Env`; return errors, not "Outcome as error"**; one generic `retryOnce`; a
   `cause → message` table; split the 551-line `planning/service.go` (use cases / attempt / audit). ≈ −45/+20.
7. **Use Huma for what is hand-rolled**: operation-level middleware for the AI spend limit on the three
   AI operations only (undo is limited today and should not be), `huma.WriteErr`, health/readiness via
   Huma. ≈ −25/+15.
8. **Brief store**: `pgx.RowToStructByName` + one `planColumns` now (positional scan silently depends on
   field order); **sqlc** over `scc-db/brief/init/*.sql` when campaign tables arrive (schema stays SSOT;
   composes with River transactions). Jet stays for the dynamic DSL.
9. **One schema builder**: `planner/schema.go` re-implements `llmschema` and its `required` order comes
   from map iteration (non-deterministic) and `status` marshals last; use `llmschema.Ordered` (needs a
   prompt version bump + eval). `slices.Sorted(maps.Keys(m))` for three hand-written sorts. `samber/lo`
   not needed.
10. **One test-database helper package** (`tests/testdb`: `Fresh`, `CRM`); eval uses `errgroup.SetLimit`.
    testcontainers: no (tests run inside compose; the seed would reload per run).

## Delete
- `pipeline.RunRule`, `schemaChecks` (no callers); `Stage.Name()`; the Stage/State chain itself
  (five fixed steps → a straight `Run`, 163 → ~70 lines).
- `Validator.Stage()` ×14, `ForStage`, per-call `All()` → two slices; `Validator.Name()` unless used in messages.
- JSON tags on `planning.View` / `brief.PlanRecord` (never on the wire).
- `planner.Scripted` → `planner/plannertest`; `RuleSchema` one-line wrapper.
- Client `?? []` on non-null generated fields; duplicate `SET LOCAL statement_timeout` (role default
  exists); `Audience.Hash` if unused.

## Readability
- Comments that lie: `routes.go:57` ("every POST" calls the AI), Scripted described as the no-key
  adapter, "says the AI is not available" (it replays), schema comment omits `planning`, "four objects",
  `within_days`, "one Validator per file".
- Names: `NotLess`/`NotMore` vs wire `at_least`/`at_most`; `Scripted1`; `hi2`, `li`; `GetFeedback`.
- Nulls in our own state: `[][]*OptionView` nil = dropped; `known map` with at most one entry.
- Mixed responsibilities: AI budget lives in `brief.Store`; two limiters with different failure shapes.
- Undeclared timeout: orphaned "planning" decided by the browser clock (3 min) vs server 2 min →
  a startup sweeper turning stale `planning` into `Failed` (server fact).
- Two clocks (`time.Now()` beside `s.Clock`); duplicated constants (2000/300 max lengths, time zone,
  the "available data" sentence, enum tags as strings, channel label ternary ×3).
- Channels not open/closed (`Counts{SMS, Email, Both}`, `on()`, label map).

## Next stages
| Stage | Use |
|---|---|
| Campaign state | the typed event table (#4) as a conditional UPDATE; API returns allowed `actions` |
| Persistence | sqlc over the init SQL |
| Approval | one transaction: recount (D19), freeze recipients `INSERT … SELECT` (D17), move state, River `InsertManyTx` |
| Queue | River OSS + `x/time/rate` per channel; `UNIQUE(campaign, contact, channel)` |
| Stream, server | `anthropic-sdk-go` streaming + Huma `sse.Register`; draft persisted, stream is a view (no go-sse needed) |
| Stream, client | `useEventSource` (@vueuse/core) on a GET stream |
| `{{first_name}}` + limits | no template library: a channel spec table (sms 160, subject 80), a closed placeholder set, `strings.NewReplacer`, unknown `{{…}}` rejected; count runes |
| Editor (· ¶) | CodeMirror 6 `highlightWhitespace()` + a newline marker widget + placeholder chips |
| Mock provider | small Go `net/http` service; failures chosen by a hash of the idempotency key (deterministic) |
| Dashboard | `GROUP BY status` over deliveries, vue-query `refetchInterval: 1000`; SSE only if needed |
| Metrics | `prometheus/client_golang` `/metrics` |
| Client validation | none now; later `UForm` + valibot with limits served by the API |

Decision for the owner: check length on the text rendered with the longest `first_name` in the frozen
audience (safe reading of "SMS ≤160"), or on the template.

## Keep
Three independent read-only layers; sealed unions + Visitor; small validators reporting all issues;
`Record`/`AddVersion` transactions with optimistic versioning; `Recording` decorator + `Replay`; the
guard before any AI call; condition text from the rule (D22); generated TS types; tests on real Postgres
from the init SQL; committed eval results; `main.go` as a plain composition root.

Unverified: exact latest versions (vue-query, sqlc, stateless, VueUse, go-sse), `encoding/json/v2` in
Go 1.27, Huma schema mutation (#3), CodeMirror newline marker, effect of property order in `ReadSchema`.
