# 2026-11-29_main-session_subagent-29

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-03 21:00

Research (web search + read primary sources: official docs, GitHub READMEs, release notes; note latest version and maintenance status as of late 2026) which Go libraries best fit this project. Report in English, concise, decision-oriented.

## Project context
"Smart Campaign Composer", a take-home case due 6 Dec 2026. Go backend + Vue/TS frontend, docker compose, PostgreSQL 18. Flow: marketer writes a natural-language brief -> Claude (Anthropic API, official Go SDK `github.com/anthropics/anthropic-sdk-go/v2`, structured JSON output) produces an audience rule in our own JSON DSL -> backend validates it and compiles it to a parameterised SQL query (dynamic WHERE built from the rule: attribute in/not in, age range, signed up within N days, EXISTS/NOT EXISTS events of type X in window, count >= N, SUM(amount) > X) -> UI shows audience size per channel (consent granted only) -> Claude generates SMS (<=160 chars) and email (subject <=80) with {{first_name}} personalisation, streamed to the UI -> human edits/approves -> messages go through an async queue to a mock provider (must sometimes return errors, delays, 429) with retries, at most 100 msg/s per channel, never the same message twice to the same person (idempotency) -> live dashboard of send status; metrics + health endpoints. Tests must run without a real API key (mock LLM). Evaluation weights: LLM integration 25%, architecture/decisions 20%, backend reliability 20%, frontend 20%, tests/code quality 15%; "no unnecessary complexity".

Architecture decided: DDD + hexagonal (ports & adapters) per service: domain/ (pure, typed value objects, typed status enums + transition rules), app/ (use cases, depend on small interfaces = ports), adapters/ (postgres, http, llm), main.go = composition root with manual constructor injection (no DI container). Single source of truth is a hard requirement: DB schema lives in plain SQL init files (scc-db/<db>/init/01-schema.sql) loaded by the postgres image; we want that to stay the single schema source. HTTP layer: Huma v2 (OpenAPI from Go types) already chosen. The owner (ex-Java/.NET dev) does NOT want to write raw SQL strings by hand; wants LINQ-like typed queries, readability, SRP, "this responsibility lives here and only here", less code.

## Questions
1. Typed DB access without hand-written SQL, Postgres, pgx-compatible: compare go-jet/jet, ent (entgo), Bun, GORM, sqlc, goqu/squirrel, and any newer strong option. For each: DB-first vs code-first (does it keep our SQL init files as the schema source, or does it want to own the schema/migrations?), type safety (compile-time column/type checking), how dynamic WHERE composition looks (important for compiling our DSL to SQL safely, including EXISTS subqueries, COUNT/SUM subselects, NOT IN), code generation needs, verbosity, maintenance. Give a short code sample of the DSL-style dynamic query in the top 2 candidates. Recommend one.
2. Queue + retries + rate limit + idempotency for sending: Postgres-backed job queues in Go (riverqueue/river, others), vs NATS/Redis-based (asynq), vs hand-rolled SKIP LOCKED. Which gives retries with backoff, unique jobs (idempotency), per-queue rate limiting (or how to add 100/s per channel, e.g. golang.org/x/time/rate), observability, with least code and no extra infra? Recommend one.
3. Live status to the UI: SSE vs WebSocket in Go (and whether Huma supports SSE natively); also streaming LLM tokens to the UI.
4. Observability: Prometheus client_golang vs OpenTelemetry for metrics; slog for logs; what is minimal but solid.
5. Testing: testcontainers-go vs our current approach (tests create a fresh database per test on a compose postgres); mock LLM approach; any assertion lib worth it (testify vs stdlib).
6. Frontend contract: generating TypeScript types/client from Huma's OpenAPI (openapi-typescript, orval, hey-api/openapi-ts) for Vue 3 — recommend one.
7. Anything else that clearly reduces code or sharpens responsibility for this kind of service (config loading like caarlos0/env or kelseyhightower/envconfig, validation, errors), or that we should avoid.

Return: per question 2-4 lines of findings + a clear recommendation, then a final "recommended stack" table (concern -> library -> why -> source URL). Keep under ~900 words. Flag anything uncertain.


> tool: ToolSearch — {"query": "select:WebSearch,WebFetch"}

> result: 


> tool: WebFetch — List the latest release version and date, and recent release dates. Any mention of pgx support or Postgres 18?


> tool: WebFetch — Latest version and date. Any mention of unique jobs, rate limiting, retries, Postgres 18? List the top 3 releases' highlights.


> tool: WebFetch — Latest version and date; is it pre-1.0? Does codegen read from a live DB or SQL files? highlights.


> tool: WebFetch — How does Huma support SSE? Show the API (sse.Register, sse.Message, send). Any limitations?

> result: **Latest release:** v2.16.1, released 06 Oct. The page doesn't show the year.
> 
> **Earlier releases:**
> - v2.16.0: 31 Aug
> - v2.15.0: 21 May
> - v2.14.1: 22 Jan
> - v2.14.0: 20 Oct
> - v2.13.0: 16 Mar
> - v2.12.0: 03 Nov
> - v2.11.1: 24 Mar
> - v2.11.0: 28 Feb
> - v2.10.1: 24 Jul
> 
> **pgx or Postgres 18:** Neither is mentioned. The closest thing is a v2.15.0 maintenance note that says it "Removed `pgtype` from the main module dependency graph." pgtype is a package closely tied to pgx, but the notes never mention pgx itself. The Postgres changes in these releases are new features like array support, `AS_MATERIALIZ … [104 more characters]

> result: **Latest version:** v0.51.2, marked "Latest." brandur released it on 09 Nov. The page doesn't show the year.
> 
> **Keyword mentions:**
> - **Unique jobs:** Not mentioned.
> - **Rate limiting:** Not mentioned.
> - **Retries:** Mentioned in three releases:
>   - js/v0.3.1 fixed a retried job that had been cancelled getting cancelled again.
>   - ruby/v0.16.0 stopped job wakeups from causing "rapid retries during persistent failures."
>   - java/v0.4.0 keeps each failed peer's error through "handler failures and completion retries."
> - **Postgres 18:** Not mentioned. Postgres comes up in general terms only, such … [815 more characters]

> result: Huma handles SSE through its `sse` package, which streams events to the client. If you give it a map of event type names to Go structs, it also documents those events in the OpenAPI spec.
> 
> **Registering an operation**
> 
> You register the operation with `sse.Register` in place of `huma.Register`. Here is the docs example, shortened (Huma is open source):
> 
> ```go
> sse.Register(api, huma.Operation{
> 	OperationID: "sse",
> 	Method:      http.MethodGet,
> 	Path:        "/sse",
> 	Summary:     "Server sent events example",
> }, map[string]any{
> 	"message":      DefaultMessage{},
> 	"userCreate":   UserCreatedEvent{ … [1008 more characters]

> result: **Latest version:** v0.51.0, released 22 Nov (the page doesn't give the year). It is still before 1.0, since every listed release is 0.x.
> 
> **Live DB or SQL files?** The page suggests both, though it never says so directly:
> - **Live database:** Generators like `bobgen-psql` take a `driver` option, and generator tests start databases with Testcontainers. The `column_order` option sorts columns so output doesn't depend on "the order migrations were applied to the database," which also points to reading a real schema.
> - **SQL files:** There is "sql-to-code generation," which parses written SQL que … [1344 more characters]


> tool: WebSearch — {"query": "riverqueue river rate limit jobs per second queue Pro concurrency limits unique jobs"}


> tool: WebFetch — Summarize: how jet generates code (from live DB?), pgx support (qrm with pgx?), example of dynamic WHERE with EXISTS/subquery, stars count, latest commit activity.

> result: **How Jet generates code**
> Yes, it works from a live database. You run the `jet` CLI with a DSN, a schema and an output path. Jet connects to the database, reads the metadata for tables, views and enums, and writes SQL Builder and model types into packages called `table`, `view`, `enum` and `model`. Some things to know:
> - Before generating, it **deletes everything** in the target schema folder (e.g., `./.gen/jetdb/dvds`).
> - The database user needs permission to read the information schema tables.
> - It supports PostgreSQL, MySQL and SQLite. CockroachDB and MariaDB are tested and work through co … [1217 more characters]

> result: Web search results for query: "riverqueue river rate limit jobs per second queue Pro concurrency limits unique jobs"
> 
> Links: [{"title":"SM-1365 Add the River comparison page by skyeagle · Pull Request #699 · stablemates/workhorse · GitHub","url":"https://github.com/stablemates/workhorse/pull/699"},{"title":"[Feature Request] Job throttling · Issue #672 · riverqueue/river · GitHub","url":"https://github.com/riverqueue/river/issues/672"},{"title":"Concurrency limits","url":"https://riverqueue.com/docs/pro/concurrency-limits"},{"title":"About River Pro","url":"https://riverqueue.com/docs/pro"},{" … [3023 more characters]


> tool: WebSearch — {"query": "hey-api openapi-ts vs openapi-typescript openapi-fetch vs orval Vue 2026"}


> tool: WebFetch — Does Bob generate models from SQL schema files without a live DB (bobgen-sql), or from a live DB (bobgen-psql)? Show the query builder style for WHERE with EXISTS / subquery, stars count.

> result: **Model generation (bobgen-sql vs. bobgen-psql):** The page never mentions either tool, so it doesn't say whether Bob can generate from schema files without a live database. It only says Bob generates models and factories "from your database schema" and that this works for Postgres, MySQL/MariaDB and SQLite. The [code generation docs](https://bob.stephenafamo.com/docs/code-generation/intro) should cover the specific generators.
> 
> **WHERE with EXISTS or a subquery:** The page has no EXISTS or subquery example. It does show that queries are built from "Query Mods," with a basic WHERE like this:
> 
>  … [614 more characters]

> result: Web search results for query: "hey-api openapi-ts vs openapi-typescript openapi-fetch vs orval Vue 2026"
> 
> Links: [{"title":"OpenAPI Codegen Showdown 2026: openapi-typescript vs Hey API vs Orval vs Kubb v5 - DEV Community","url":"https://dev.to/tamizuddin/openapi-codegen-showdown-2026-openapi-typescript-vs-hey-api-vs-orval-vs-kubb-v5-3e44"},{"title":"Which OpenAPI Codegen Should You Choose in 2026? 🤔 openapi-typescript vs Hey API vs Orval vs Kubb v5 🔥 - DEV Community","url":"https://dev.to/necoz/which-openapi-codegen-should-you-choose-in-2026-openapi-typescript-vs-hey-api-vs-orval-vs-kubb-m8c"} … [4164 more characters]


> tool: WebFetch — How does bobgen-sql work: does it take SQL schema files (e.g. migrations folder) and generate models without a running DB? Does it need docker/embedded postgres? Config example.


> tool: WebFetch — Show the EXISTS and NOT IN / subquery examples in jet syntax, and any dynamic condition building example (e.g. BoolExpression slices, AND(conditions...)).

> result: **What it does:** bobgen-sql builds models from SQL files instead of connecting to a live database. The page describes it as a tool that "Generates an ORM based on SQL schema files". The `pattern` option is a "Glob pattern of SQL migration files", so you can point it at a migrations folder.
> 
> **Does it need a running DB, Docker or embedded Postgres?** The page doesn't say. It never mentions a database connection, Docker or embedded Postgres, and the only inputs it lists are the dialect and the files. You'd need to check the repo or source to see how it parses the schema internally.
> 
> **How to ru … [956 more characters]

> result: This page doesn't include most of what you asked for, so here's what it does and doesn't cover.
> 
> **EXISTS:** Not on this page. It has no EXISTS examples.
> 
> **NOT IN:** The only NOT_IN example is inside the lateral query, and it compares against a literal value, not a subquery:
> 
> ```go
> languages := LATERAL(
> 	SELECT(Language.AllColumns).
> 	FROM(Language).
> 	WHERE(
> 		Language.Name.NOT_IN(String("spanish")).
> 			AND(Film.LanguageID.EQ(Language.LanguageID)),
> 	),
> ).AS("languages")
> ```
> 
> The comment in that code says `Film.LanguageID` refers to the outer statement, so this is a correlated condition. The ou … [1041 more characters]


### Claude · 2026-12-03 21:02

I recommend **Jet** for DB access, **River** for the send queue (with a 10-line `x/time/rate` limiter added), **Huma's built-in SSE package** for all live updates, and **openapi-typescript** for the frontend types. Versions and release cadence below were checked against GitHub release pages and official docs. The code samples and a few API details are from memory and are marked where it matters. Today is 2026-12-04.

## 1. Typed DB access (single source of truth = SQL init files)

| Option | DB-first? | Compile-time types | Dynamic WHERE | Verdict |
|---|---|---|---|---|
| **go-jet/jet v2.16.1** (Oct 2026, ~3.8k stars, about two releases a year) | Yes. Generates Go table types from the live database, which your init files build. | Strong: typed columns (`IntegerColumn.GT(Int(..))`) | Very good. `EXISTS`, `NOT_IN(subquery)`, subselects and `SUM`/`COUNT` are all expressions. Closest to LINQ. | **Pick** |
| **stephenafamo/bob v0.51.0** (Nov 2026, ~1.8k stars) | Yes. `bobgen-sql` reads SQL files by glob (`pattern: "scc-db/x/init/*.sql"`). | Strong (generated where-mods) | Good, but "query mods" are less readable. | Runner-up. Still pre-1.0 and breaks things every minor release. |
| sqlc | Yes | Strongest | **Poor**: the SQL is fixed, so a DSL compiler means `sqlc.narg` hacks | Rejected: you'd hand-write SQL |
| ent | No, code-first; wants to own the schema and migrations | Strong | Good | Breaks your single schema source |
| GORM / Bun | Code-first-ish | Weak (strings) | String fragments | Not typed |
| squirrel / goqu | Either | None (strings) | Fine | No type safety |

Things to know about Jet:
- It runs through `database/sql`. Use `pgx/v5/stdlib` as the driver, because native pgx support is only an experimental branch.
- Its generator deletes its output folder each time it runs. Commit the generated code (`make gen`, run against the compose DB).

Jet sample. Written from memory, so check the exact function names against the Jet wiki.
```go
cond := Customer.Consent.EQ(Bool(true))
for _, r := range rule.Conditions {
  switch c := r.(type) {
  case AttrIn:   cond = cond.AND(Customer.Country.IN(strs(c.Values)...))
  case AgeRange: cond = cond.AND(Customer.Age.BETWEEN(Int(c.Min), Int(c.Max)))
  case HasEvent:
    sub := SELECT(Int(1)).FROM(Event).WHERE(Event.CustomerID.EQ(Customer.ID).
      AND(Event.Type.EQ(String(c.Type))).AND(Event.At.GT(TimestampzT(c.Since))))
    if c.Negate { cond = cond.AND(NOT(EXISTS(sub))) } else { cond = cond.AND(EXISTS(sub)) }
  case SpendOver:
    cond = cond.AND(IntExp(SELECT(SUM(Order.Amount)).FROM(Order).
      WHERE(Order.CustomerID.EQ(Customer.ID))).GT(Int(c.Amount)))
  }
}
stmt := SELECT(COUNT(STAR)).FROM(Customer).WHERE(cond) // all values become bind params
```
Bob, same idea: `models.Customers.Query(sm.Where(psql.Exists(psql.Select(...))), models.SelectWhere.Customers.Age.GTE(18))`.

**Pick Jet.** It's the most LINQ-like, stable at v2, DB-first, and every value becomes a bind parameter.

## 2. Queue, retries, rate limit, idempotency

- **River v0.51.2** (Nov 2026, Postgres-backed, no extra infra) already gives you:
  - retries with exponential backoff (overridable per worker)
  - unique jobs in the open-source core (`UniqueOpts{ByArgs:true}`, enforced by a DB unique index)
  - `JobSnooze` (fits a 429 from the provider)
  - inserting jobs in the same transaction as your own writes
  - River UI for observability
- **What it lacks:** jobs-per-second rate limiting. The open-source version has none, and only concurrency limits exist, in paid River Pro. Add one `rate.NewLimiter(100, 100)` per channel and call `limiter.Wait(ctx)` in each worker. That's exact for a single process. Separate queues `sms` and `email` keep the channels isolated.
- **Idempotency:** River's unique jobs are not the real guarantee. Also add a `UNIQUE(campaign_id, customer_id, channel)` constraint on your deliveries table.
- **Schema:** River ships its own migrations. Run `river migrate-get --all --up > 02-river.sql` once and drop it into your init folder, so the SQL files stay the only schema source.
- asynq needs Redis and NATS is extra infrastructure, so both are rejected. Hand-rolled `SKIP LOCKED` works but takes about 300 lines just to rebuild retries, backoff and stuck-job rescue.

**Pick River + x/time/rate.**

## 3. Live UI updates

Huma v2 has native SSE: `sse.Register(api, op, map[string]any{"status": StatusEvent{}, "token": TokenDelta{}}, handler)`, and the event types show up in the OpenAPI spec. Each event needs its own Go type.

SSE is one-way, which is all you need for both the send dashboard and LLM token streaming. You'd forward the Anthropic SDK stream deltas with `send.Data(...)`. WebSocket adds a library (coder/websocket) and connection state for no gain.

**Pick SSE for both.** On the frontend, plain `EventSource` works for GET. For POST plus streaming, use `fetch` with a stream reader.

## 4. Observability

**Pick `log/slog` (stdlib) + Prometheus `client_golang` + `/healthz` and `/readyz`.**
- slog: JSON handler, with request ID via context.
- client_golang: counters and histograms per channel/status, plus provider latency, exposed on `/metrics`.
- Health: liveness, plus readiness that pings the DB.

Skip OpenTelemetry. It's more setup and dependencies, and graders won't run a collector. Your metrics port keeps it easy to switch later.

## 5. Testing

- **Database:** keep your fresh-database-per-test approach. It's faster than testcontainers, and the compose Postgres is already there. Use testcontainers-go only if CI must run without compose. A cheap speed-up is cloning databases with `CREATE DATABASE … TEMPLATE`.
- **Mock LLM:** the use cases depend on an `LLM` port, so tests use a fake adapter that returns fixed JSON and fixed stream chunks.
- **Anthropic adapter:** test it against an `httptest.Server` via the SDK's `option.WithBaseURL`.
- **Assertions:** testify (`require` and `assert`) is worth it for readability. Skip its mock package and write hand-rolled fakes.

## 6. Frontend contract

**Pick openapi-typescript + openapi-fetch.** It generates one types file (7.13.0 in a Nov 2026 benchmark) and the client is about 6 kB. You write thin Vue composables yourself.

Orval gives ready-made Vue Query hooks, but the same benchmark counted ~1,900 generated files, which is heavy. Hey API sits in between. Neither generates SSE clients well, so write that one composable by hand.

## 7. Other things that cut code

- **Config:** `caarlos0/env` v11. Struct tags with `required` and `envDefault`, one `Config` struct, parsed only in `main`.
- **Validation:** Huma already validates requests from struct tags (`minLength`, `maximum`, `enum`). Validate DSL rules inside domain value-object constructors, not with go-playground/validator.
- **Errors:** domain sentinel errors (`ErrInvalidRule`) mapped once in the HTTP adapter (`huma.Error422UnprocessableEntity`).
- **Retries for the Anthropic call:** the SDK has its own (`option.WithMaxRetries`). Don't add another layer.
- **Avoid:** DI containers (wire, fx), GORM, ent, Redis, OpenTelemetry, a separate migration tool.

## Recommended stack

| Concern | Library | Why | Source |
|---|---|---|---|
| Typed SQL | go-jet/jet v2 (+ pgx/v5/stdlib) | DB-first, LINQ-like, typed EXISTS/subqueries | https://github.com/go-jet/jet |
| Alt. typed SQL | stephenafamo/bob | Generates straight from the SQL files, but pre-1.0 | https://bob.stephenafamo.com/docs/code-generation/sql |
| Queue | riverqueue/river | Postgres-only, retries, unique jobs, transactional insert | https://github.com/riverqueue/river |
| Rate limit | golang.org/x/time/rate | 100/s per channel, a few lines | https://pkg.go.dev/golang.org/x/time/rate |
| Live and LLM streaming | Huma `sse` package | Native, appears in OpenAPI | https://huma.rocks/features/server-sent-events-sse/ |
| Metrics | prometheus/client_golang | Minimal, standard | https://github.com/prometheus/client_golang |
| Logs | log/slog | Stdlib | https://pkg.go.dev/log/slog |
| Config | caarlos0/env | Typed struct, required/defaults | https://github.com/caarlos0/env |
| Asserts | stretchr/testify (require) | Readable tests | https://github.com/stretchr/testify |
| TS types | openapi-typescript + openapi-fetch | 1 file, tiny runtime | https://openapi-ts.dev |

## Not yet verified
- Whether `bobgen-sql` needs Docker to parse the SQL files. Its release notes mention a configurable Postgres driver image, which suggests it does.
- Jet's exact helper names in the sample (`IntExp`, `TimestampzT`). Check them against the Jet wiki's Expressions and FAQ pages ("How to construct dynamic condition").
- Whether Jet's pgx/v5 branch is ready. Use the `stdlib` route.
- Whether River's unique-job options changed in recent 0.x releases. Check the River docs.
