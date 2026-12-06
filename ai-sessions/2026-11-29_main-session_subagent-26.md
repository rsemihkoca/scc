# 2026-11-29_main-session_subagent-26

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-03 21:15

Research (web search + read primary sources: GitHub READMEs, docs, blog posts, talks; note version/maintenance status as of Dec 2026) how people design a JSON rule/filter DSL and compile it to SQL safely, with Go focus. Report in English, decision-oriented, under ~1000 words.

## Context
Go backend, PostgreSQL 18. An LLM (Claude, structured JSON output with a JSON Schema) turns a marketer's brief ("users in Istanbul who added to cart in the last 30 days but did not buy") into an audience rule in our own JSON DSL. Backend must validate the rule and compile it into a parameterised SQL query over tables crm.contacts (city, country, gender, language, birth_date, signup_at), crm.events (contact_id, type page_view|cart_add|purchase, occurred_at, category, amount_minor), crm.consents (contact_id, channel sms|email, status granted|denied). Needed operators: attribute in / not in, age range, signed up within N days, has / has-not event of type X (optional category) within N days, count of events >= N, SUM(amount) > X within N days; AND of conditions (maybe OR/nesting later). Output: COUNT total and per channel with granted consent. LLM output must never run as raw SQL. Owner wants no hand-written raw SQL strings; we are considering go-jet/jet (typed DB-first query builder) for the compilation target. A previous prototype had a flat list of typed conditions (kind=attribute|age|signed_up|event|spend), validated by whitelists, compiled with string building + `?` params.

## Questions
1. Existing libraries/standards for exactly this (rule/filter/segment DSL -> SQL), in Go or language-agnostic specs with Go implementations. Evaluate e.g.: Google CEL (cel-go) + cel2sql / cel-go to SQL converters (e.g. github.com/spandigital/cel2sql), JsonLogic (json-logic-go) and json-logic-to-SQL converters, react-querybuilder JSON format and its SQL formatters, OData $filter / RSQL / FIQL parsers in Go, Hasura/PostgREST-style boolean expression JSON (`{"_and":[{"city":{"_eq":"X"}}]}`), Mongo-style filter JSON to SQL (e.g. `mongo-to-sql`), expr-lang/expr, gval, Segment/Customer.io/Braze/Insider segmentation rule JSON shapes, Cube.js / semantic-layer filter JSON. For each: fit for LLM generation (JSON Schema-able? small surface?), support for temporal/event (EXISTS subquery, aggregates) predicates — most generic filter DSLs only handle column comparisons, check this explicitly — safety (whitelisting fields), Go maturity. Is any of them a ready-made fit, or is a small custom typed DSL still the norm for event-based segmentation?
2. Design patterns people use for DSL -> SQL compilers: AST of typed nodes + visitor/compiler, interpreter, Specification pattern (DDD), builder pattern, "query object", parse-don't-validate (parse raw JSON into a validated typed AST once), whitelisted field registry / column mapping (logical field -> physical column), parameter binding, normalisation/canonicalisation (sort, dedupe) for caching/idempotency, depth/size limits, SQL generation through a query builder vs templates. Which combination is the happy path? Give the recommended pipeline (stages) and responsibilities per stage.
3. LLM-specific: designing the DSL for structured output (discriminated unions / anyOf with const discriminator, enums, closed objects, flat vs nested, avoiding recursion since structured outputs may not support recursive schemas), returning "unmapped/assumptions" feedback, relative time windows vs absolute timestamps, timezone handling, evaluation (golden briefs with expected rule/counts).
4. Pitfalls people report: SQL injection via identifiers, NULL semantics in NOT IN, NOT EXISTS vs LEFT JOIN performance, time window boundaries (>= vs >), timezone/DST, age calculation, empty rules = everyone, huge IN lists, Turkish case folding (İ/i) in comparisons, index usage, testing strategies (golden tests: rule -> SQL snapshot; rule -> count on seeded data; property/fuzz tests).
5. Compilation target: is go-jet/jet a good fit for compiling such an AST (dynamic EXISTS subqueries, scalar subselects with COUNT/SUM, NOT IN, BETWEEN on dates, AND/OR composition)? Show a short realistic sketch. Compare with stephenafamo/bob, squirrel/goqu (untyped), and writing a tiny internal SQL emitter. What do mature projects do?

End with: recommended DSL shape (brief JSON example), recommended Go package structure for a `dsl` package (types, parse/validate, compile, test layout), recommended library choices, and a short list of "rules to follow". Mark anything unverified.


> tool: ToolSearch — {"query": "select:WebSearch,WebFetch"}

> result: 


> tool: WebFetch — Summarize: what it does, supported dialects (PostgreSQL?), parameterized output support, field whitelisting / schema, support for subqueries/EXISTS/aggregates/comprehensions, latest version and last release date, maintenance status.


> tool: WebFetch — Summarize: latest release version and date, supported features: EXISTS, NOT EXISTS, subqueries in WHERE, IN with subquery, BETWEEN, dynamic condition composition (AND with slice), raw expression escape hatches, parameterized output (Sql() returns args), PostgreSQL support. Maintenance status.


> tool: WebSearch — {"query": "json logic to SQL Go library jsonlogic postgres converter"}


> tool: WebSearch — {"query": "Claude structured outputs JSON schema limitations recursive schemas anyOf supported"}

> result: # go-jet/jet: what the README shows
> 
> **Latest release version and date:** The page doesn't show them. The Releases section is empty. The only version mentioned is `v2.13.0`, which introduced `SELECT_JSON`. That doesn't mean it's the newest release.
> 
> **Features you asked about:**
> 
> | Feature | What the page says |
> |---|---|
> | EXISTS / NOT EXISTS | Not mentioned |
> | Subqueries in WHERE | Partly. "sub-queries" are listed under SELECT, but WHERE isn't named specifically. |
> | IN with subquery | Not mentioned |
> | BETWEEN | Not mentioned |
> | Dynamic condition composition (AND with a slice) | Partly. ` … [929 more characters]

> result: Web search results for query: "json logic to SQL Go library jsonlogic postgres converter"
> 
> Links: [{"title":"jsonlogic2sql package - github.com/h22rana/jsonlogic2sql - Go Packages","url":"https://pkg.go.dev/github.com/h22rana/jsonlogic2sql"},{"title":"jsonlogic · GitHub Topics · GitHub","url":"https://github.com/topics/jsonlogic?o=desc&s=stars"},{"title":"JsonLogic to SQL Converter (Free, Online) · qnot","url":"https://coss.com/qnot/tools/jsonlogic-to-sql"},{"title":"jsonlogic package - github.com/filinvadim/jsonlogic - Go Packages","url":"https://pkg.go.dev/github.com/filinvadim/jsonlogic"},{ … [2485 more characters]

> result: Web search results for query: "Claude structured outputs JSON schema limitations recursive schemas anyOf supported"
> 
> Links: [{"title":"Structured outputs for Anthropic Claude models on Amazon Bedrock","url":"https://aws.amazon.com/blogs/machine-learning/structured-outputs-for-anthropic-claude-models-on-amazon-bedrock/"},{"title":"Structured outputs - Claude Platform Docs","url":"https://platform.claude.com/docs/en/build-with-claude/structured-outputs"},{"title":"Structured output from LLMs: JSON mode, schemas and what still breaks","url":"https://www.honeyhive.ai/learn/structured-output-llm"}, … [3576 more characters]

> result: # cel2sql (SPANDigital): summary
> 
> **What it does**
> It's a Go library that turns CEL (Common Expression Language) expressions into SQL `WHERE` conditions. You write a typed filter such as `user.age >= 18 && user.active`. `cel2sql.Convert(ast)` then returns a SQL fragment you can add to your own query, e.g. `user.age >= 18 AND user.active IS TRUE`. You install it with `go get github.com/spandigital/cel2sql/v3`.
> 
> **Supported dialects**
> - **PostgreSQL is the default.** The others are chosen with `WithDialect(...)`: MySQL, SQLite, DuckDB, BigQuery, Apache Spark SQL and OpenSearch SQL. That's 7 in t … [3169 more characters]


> tool: WebFetch — List exact JSON schema limitations: supported/unsupported features (recursive schemas, anyOf, oneOf, discriminator, const, enum, additionalProperties, minItems/maxItems, pattern, minimum/maximum, string formats), and any limits on number of optional params / anyOf / complexity.


> tool: WebFetch — Summarize: version, publish date, dialects, parameterized output?, field whitelisting/schema validation, operators supported, any subquery/EXISTS/aggregate support, custom operators.


> tool: WebSearch — {"query": "go-jet postgres EXISTS subquery WHERE example COUNT scalar subquery"}


> tool: WebSearch — {"query": "stephenafamo/bob release 2026 query builder postgres"}

> result: Web search results for query: "stephenafamo/bob release 2026 query builder postgres"
> 
> Links: [{"title":"Releases · stephenafamo/bob · GitHub","url":"https://github.com/stephenafamo/bob/releases"},{"title":"Bob: Go SQL Query Builder & ORM Code Generation","url":"https://dev.co/databases/open-source/bob"},{"title":"bob package - github.com/stephenafamo/bob - Go Packages","url":"https://pkg.go.dev/github.com/stephenafamo/bob"},{"title":"bob/CHANGELOG.md at main · stephenafamo/bob · GitHub","url":"https://github.com/stephenafamo/bob/blob/main/CHANGELOG.md"},{"title":"GitHub - stephenafamo/bob: SQL … [2676 more characters]

> result: Web search results for query: "go-jet postgres EXISTS subquery WHERE example COUNT scalar subquery"
> 
> Links: [{"title":"Subqueries and performance in PostgreSQL","url":"https://www.cybertec-postgresql.com/en/subqueries-and-performance-in-postgresql/"},{"title":"PostgreSQL Subquery - A Complete Guide","url":"https://airbyte.com/data-engineering-resources/postgresql-subquery"},{"title":"Understanding Subqueries in SQL and Building JSON Directly in PostgreSQL - DEV Community","url":"https://dev.to/og_wunderkind/understanding-subqueries-in-sql-and-building-json-directly-in-postgresql-56d3"},{"title … [2831 more characters]

> result: Here are the JSON Schema limitations listed on this page. They apply to both JSON outputs (`output_config.format`) and strict tool use (`strict: true`).
> 
> ## Supported
> 
> - **Types:** object, array, string, integer, number and boolean are all supported, and so is `null`.
> - **`enum` and `const`:** values must be strings, numbers, booleans or nulls. Complex types inside enums aren't allowed. The page links to a "capitalization caveat" under *Invalid outputs*, but that section was cut off.
> - **`anyOf` and `allOf`:** supported, except for the cases listed under "Not supported" below.
> - **References:* … [3895 more characters]

> result: # jsonlogic2sql (Go) summary
> 
> **Version and date:** The page shows **v1.1.0**, published **May 4, 2026**, under the MIT license. The page also warns that this "package is not in the latest version of its module," so a newer release exists.
> 
> **Dialects:** It supports five: BigQuery, Spanner, PostgreSQL, DuckDB and ClickHouse. Some function docs list only BigQuery and Spanner, or leave out ClickHouse, so those docs seem to be out of date.
> 
> **Parameterized output:** Yes, starting in v1.0.9. The `TranspileParameterized*` and `TranspileConditionParameterized*` functions return the SQL plus a `[]Que … [2681 more characters]


> tool: WebFetch — Latest release tag and date; any notable 2025-2026 features.


> tool: WebFetch — List operators available: BETWEEN, IN, NOT_IN, EXISTS, IS_NULL, raw expressions (Raw / RawBool), casting, AND/OR, how to compose dynamic conditions, sub-query as expression (IntExp etc). Quote short code examples.


> tool: WebSearch — {"query": "Customer.io segment conditions JSON API \"and\" \"or\" event \"has_performed\" timeframe"}

> result: ## Latest release
> 
> **v2.16.1** is marked "Latest" and was released on **06 Oct**. The page doesn't show years for any release, so I can't confirm which year that is. It's a bug-fix release: it fixes how MySQL string literals escape backslashes, and it stops type wrappers from changing the expressions they wrap, which had caused data races. It also turns on the Go race detector in CI.
> 
> ## Notable recent features (2025–2026)
> 
> Because the page lists no years, I can't say for sure which releases fall in 2025–2026. Judging only by the order of the dates and the © 2026 footer, these probably cover t … [1201 more characters]

> result: Web search results for query: "Customer.io segment conditions JSON API "and" "or" event "has_performed" timeframe"
> 
> Links: [{"title":"Add conditions to messages, data blocks, or delays - Customer.io Documentation","url":"https://docs.customer.io/journeys/action-conditions"},{"title":"Customer.io Docs","url":"https://customer.io/docs/journeys/action-conditions"},{"title":"Advanced Customer.io Segmentation Guide","url":"https://nervecentral.com/blog/advanced-segmentation-customer-io-complete-guide"},{"title":"Customer.io Segments and Campaigns: Precision Targeting for Product Teams — Excelohunt  … [2819 more characters]

> result: Here's what the go-jet Expressions page covers. Several of the items you asked about aren't documented on this page.
> 
> **BETWEEN / NOT_BETWEEN** (comparison operators, available for all expression types)
> - `"Film.Length.BETWEEN(Int(100), Int(200))"` → `"film.length BETWEEN 100 AND 200"`
> - NOT_BETWEEN works the same way: `"Film.Length.NOT_BETWEEN(Int(50), Int(250))"`. The page's SQL output for this example shows 100 and 200 instead of 50 and 250, which looks like a typo.
> - Both sides of an operator must be the same type.
> 
> **IN**
> - The only example is a row comparison:
>   `"ROW(Actor.ActorID, Acto … [2069 more characters]


> tool: WebFetch — Quote exactly the answers for "How to construct dynamic condition?" and "How to use IN/NOT_IN with dynamic list of values?" including code.


> tool: WebFetch — Find the audience filter / segment condition JSON schema used in the API (e.g. filter with "and","or","not", "attribute", "event", "segment"). Quote an example and field names for event conditions with timeframe/count.

> result: connect ECONNREFUSED :::443; connect ECONNREFUSED 0.0.0.0:443


> tool: WebSearch — {"query": "PostgreSQL NOT IN NULL pitfall NOT EXISTS anti-join \"Don't Do This\" wiki"}

> result: I can't quote both sections in full because of the 125-character limit on quotes. Here are short excerpts and a summary of each answer.
> 
> **How to construct dynamic condition?**
> 
> The wiki puts the optional filters (CustomerID, Email, Active) in a request struct as pointer fields. It starts with an always-true condition, "condition := Bool(true)", and adds an `AND` for each field that isn't nil. For example:
> 
> "condition = condition.AND(Customer.CustomerID.EQ(Int(*request.CustomerID)))"
> 
> Email and Active are handled the same way, using `String(...)` and `Bool(...)`. The finished condition then go … [863 more characters]

> result: Web search results for query: "PostgreSQL NOT IN NULL pitfall NOT EXISTS anti-join "Don't Do This" wiki"
> 
> Links: [{"title":"Don't Do This - PostgreSQL wiki","url":"https://wiki.postgresql.org/wiki/Don't_Do_This"},{"title":"Stop Doing This in PostgreSQL: 5 Common Anti-Patterns Killing Your Performance","url":"https://keroles-masoud.medium.com/stop-doing-this-in-postgresql-5-common-anti-patterns-killing-your-performance-82b973c5cdb6"},{"title":"Postgres Calculations and the Ambiguity of NULL","url":"https://www.crunchydata.com/blog/postgres-calculations-and-the-ambiguity-of-null"},{"title":"2022 … [3186 more characters]


### Claude · 2026-12-03 21:17

I found no ready-made library that covers the event predicates you need (has / has-not event in N days, COUNT ≥ N, SUM > X). Generic filter DSLs only compare columns on a single row. The common approach for event-based segmentation is still a small custom typed DSL. You can keep the shape of the old prototype; what changes is that you parse the JSON once into a typed tree and compile it with go-jet instead of building strings.

## 1. Existing options (status as of Dec 2026)

| Option | Fit for the LLM | Event / EXISTS / aggregates | Safety | Go maturity |
|---|---|---|---|---|
| **cel2sql** (spandigital, v3) | Low: the output is a CEL string, not JSON, so JSON Schema can't constrain it | Builds WHERE fragments only. No subqueries. COUNT/SUM not documented | Good: typed schema, column aliases, `ConvertParameterized` gives `$1` placeholders | Active but small (41 stars) |
| **jsonlogic2sql** (h22rana, v1.1.0 May 2026 or later) | Medium: JSON, but every operator node is recursive | No aggregates or subqueries. Custom operators can be registered, so EXISTS would be your own code anyway | Good: optional schema, enum checks, parameterised output, PG dialect | Young, one maintainer |
| JsonLogic evaluators (diegoholiveira etc.) | – | Evaluate in memory, not SQL | – | Mature, but the wrong tool |
| Hasura/PostgREST-style bool expressions, Mongo-style filters, RSQL/FIQL, OData `$filter` | Recursive `_and` / `_or`. RSQL and OData are strings | Hasura can filter on relationships (EXISTS), but has no time-window aggregate predicates *(not re-verified)* | Depends on the implementation | Only scattered Go parsers |
| expr-lang/expr, gval | String expressions evaluated in Go, not SQL | None | – | Mature |
| react-querybuilder JSON | Recursive groups | Column comparisons only | Its SQL formatter is JS | – |
| Cube.js filters (`member/operator/values`, `inDateRange`) | Flat and LLM-friendly | Can only use measures that are already modelled | – | Not a Go library |
| Segment / Customer.io / Braze / Insider audiences | – | These are custom typed condition kinds (attribute, event performed within / count, etc.), which is the same shape as your prototype *(the public JSON schemas could not be verified)* | – | – |

Conclusion: none of them is a fit. Build a custom typed DSL and borrow the safety ideas: a field schema, an enum allow-list, and parameterised output.

## 2. Pipeline
1. **Decode:** strict JSON decoding (`DisallowUnknownFields`) plus a size and byte limit.
2. **Parse into typed nodes (parse, don't validate):** turn the raw JSON into a `Rule` whose conditions are a sealed interface (`AttrIn`, `AgeRange`, `SignedUpWithin`, `Event`, `EventCount`, `Spend`). After this stage nothing ever looks at raw JSON again.
3. **Validate semantics:** allow-listed fields and enum values, numeric bounds (`days` 1..730, `min_count` ≥ 1, list ≤ 200 items), contradictions such as `in` and `not_in` on the same field, an empty rule, and depth/count limits.
4. **Normalise:** lower-case and NFC values, sort and dedupe lists and conditions, and canonicalise to JSON. The SHA-256 of that becomes the cache and idempotency key.
5. **Resolve time:** turn relative windows into absolute `[from, to)` bounds using an injected clock and `Europe/Istanbul`. This keeps tests deterministic.
6. **Compile:** a visitor walks the condition types and returns a go-jet `BoolExpression`. A field registry maps each logical field to its jet column.
7. **Execute:** `stmt.Sql()` returns the SQL and its args. Run it on a read-only role with `statement_timeout`.

This is the "AST + compiler (visitor)" pattern. The Specification pattern is the same idea. Generating SQL through a query builder is the norm; templates are not.

## 3. Designing for the LLM (Claude structured outputs, per platform.claude.com docs)
- **Recursive schemas are not supported.** The following are also rejected: `oneOf`, `not`, `minimum`/`maximum`, `minLength`/`maxLength`, and `maxItems`. `minItems` only accepts 0 or 1.
- **What is supported:** `anyOf`, `const`, `enum`, local `$ref`, and `additionalProperties:false`. So enforce all numeric and length bounds in Go.
- Make conditions a flat `anyOf` of closed objects, each with a `kind` const discriminator.
- If OR is needed later, add one fixed level: `groups[]` of AND-lists, i.e. disjunctive normal form. Don't make it recursive.
- Use relative windows only (`within_days`) and no timestamps. The LLM has no clock.
- Require `unmapped[]` and `assumptions[]` string arrays so it can say "'VIP' has no field; ignored". Show these to the marketer.
- Give values as enums (cities from the DB, event types). Free text for `category` should be checked against a known list.
- **Evaluation:** keep about 30–50 golden briefs with the expected canonical rule. Compare after normalisation, and also run each rule against a seeded database and check the expected count.

## 4. Pitfalls
- **Identifiers:** never take column or table names from input. Use enum to column lookups only. Values always go in as parameters.
- **`NOT IN` with NULLs:** if any value is NULL, nothing matches. For has-not-event, use `NOT EXISTS`, which the planner turns into an anti-join (PG wiki "Don't Do This"). For attribute `not_in`, add `OR col IS NULL` explicitly if that is the intended meaning.
- **Time windows:** use half-open `occurred_at >= from AND occurred_at < to`. Compute midnight boundaries in `Europe/Istanbul` (Turkey has had no DST since 2016, but keep the zone logic anyway) and store `timestamptz`.
- **Age:** don't apply `age()` to the column. Compute birth-date bounds in Go (`birth_date > today-(max+1)y AND birth_date <= today-min y`) so the index can be used.
- **Empty rule** means everyone. Reject it, or require an explicit `"all": true`.
- **Large `IN` lists:** cap them, or use `= ANY($1::text[])` with a single array parameter.
- **Turkish İ/ı:** `lower('İSTANBUL')` depends on the collation. Normalise at ingest into a canonical code column (`city_code`) and compare codes, not display strings.
- **Indexes:** `events(contact_id, type, occurred_at)` with `INCLUDE (category, amount_minor)`, and `consents(contact_id, channel, status)`.
- **Tests:** rule → SQL snapshot (golden files), rule → count on seeded Postgres (testcontainers), and fuzz `Parse` with `go test -fuzz` to check it never panics and anything that passes compiles.

## 5. Compilation target
**go-jet** (v2.16.1, active, PG-first) fits. `AND(conds...)`, `EXISTS`, `NOT(...)`, `IN`/`NOT_IN` with `[]Expression`, `BETWEEN`, and subqueries wrapped as `IntExp(...)` cover every node. Literals become `$n` parameters.

Caveats:
- The typed `IN` needs `[]Expression`. The wiki calls this a bug planned for v3.
- `Raw()` exists. Ban it in the `dsl` package with a lint rule or grep in CI.

Sketch (written from the docs and wiki, not compiled):
```go
func (c *compiler) event(n Event) BoolExpression {
    e := Events.AS("e")
    cond := e.ContactID.EQ(Contacts.ID).
        AND(e.Type.EQ(String(n.Type))).
        AND(e.OccurredAt.GT_EQ(TimestampzT(n.From))).
        AND(e.OccurredAt.LT(TimestampzT(n.To)))
    if n.Category != "" { cond = cond.AND(e.Category.EQ(String(n.Category))) }
    sub := SELECT(Int(1)).FROM(e).WHERE(cond)
    if n.Negate { return NOT(EXISTS(sub)) }
    return EXISTS(sub)
}
// spend: IntExp(SELECT(COALESCE(SUM(e.AmountMinor), Int(0))).FROM(e).WHERE(cond)).GT(Int(n.Min))
// count: IntExp(SELECT(COUNT(STAR)).FROM(e).WHERE(cond)).GT_EQ(Int(n.Min))
where := AND(conds...)
```
Wrap it in a CTE (`audience AS (SELECT id FROM contacts WHERE …)`), then:
```sql
SELECT count(*), count(*) FILTER (WHERE EXISTS(sms granted)), count(*) FILTER (WHERE EXISTS(email granted)) FROM audience
```
For the `FILTER` clause, check jet support. If it is missing, use `SUM(CASE …)`.

**Alternatives:**
- **bob** (v0.51.0, Nov 2026): equally capable and also parameterised, but uses less typed "query mods".
- **squirrel / goqu:** untyped string columns, which is weaker against identifier mistakes.
- **Tiny internal emitter:** about 150 lines and perfectly safe if identifiers are constants. But it is hand-written SQL, which the owner wants to avoid.

Mature segmentation engines generally run their own IR-to-SQL compilers *(general knowledge, not verified per vendor)*. jet is the right choice here.

## Recommendation
**DSL shape:**
```json
{"version":1,"conditions":[
 {"kind":"attribute","field":"city","op":"in","values":["istanbul"]},
 {"kind":"event","event_type":"cart_add","within_days":30,"category":null,"negate":false},
 {"kind":"event","event_type":"purchase","within_days":30,"category":null,"negate":true}],
 "unmapped":[],"assumptions":["'last 30 days' = rolling, Istanbul time"]}
```
Other kinds: `age{min,max}`, `signed_up{within_days}`, `event_count{event_type,within_days,min_count}`, `spend{within_days,min_amount_minor}`.

**Package layout (`internal/dsl`):**
- `types.go`: sealed `Condition` interface plus the node structs.
- `schema.go`: the JSON Schema for the LLM, generated or embedded, tested against the types.
- `registry.go`: field and enum allow-lists mapped to jet columns.
- `parse.go`: raw bytes to typed AST.
- `validate.go`
- `normalize.go`: includes `Hash()`.
- `timeresolve.go`: the clock and the time zone.
- `compile.go`: jet visitor and the `Count` statement.
- `testdata/golden/*.json|*.sql`
- `parse_fuzz_test.go`
- `compile_golden_test.go`
- `integration_test.go`: seeded PG.
- `eval/briefs.yaml`: the LLM golden set.

**Libraries:** go-jet v2 plus pgx. Use `santhosh-tekuri/jsonschema` to validate the LLM output against the same schema *(not re-verified)*. Use `testcontainers-go` for the integration tests. Don't adopt CEL or JsonLogic.

**Rules to follow:**
1. Untrusted JSON is parsed once into typed nodes, and only typed nodes reach the compiler.
2. Identifiers come only from the registry. Values only become parameters. No `Raw` in `dsl`.
3. Use `EXISTS` / `NOT EXISTS` for event predicates, never `NOT IN` with a subquery.
4. Windows are half-open, resolved in Go with an injected clock and zone.
5. Enforce limits in Go (condition count, list length, day range), because the schema can't express them.
6. An empty rule is an error unless it is explicit.
7. Canonicalise and hash for caching, and show `unmapped` and `assumptions` to the user.
8. Run as a read-only DB role with `statement_timeout`.
9. Use three test layers: SQL snapshots, seeded counts, and fuzzing.

**Unverified:**
- Vendor segment JSON shapes (Customer.io, Braze, Insider, Segment).
- Hasura's aggregate predicates.
- That the jet sketch compiles, and whether jet supports `FILTER`.
- That PostgreSQL 19 will turn `NOT IN` into an anti-join (one blog post).
- cel2sql's latest release date.

Sources: [cel2sql](https://github.com/SPANDigital/cel2sql), [jsonlogic2sql](https://pkg.go.dev/github.com/h22rana/jsonlogic2sql), [go-jet](https://github.com/go-jet/jet) ([releases](https://github.com/go-jet/jet/releases), [Expressions](https://github.com/go-jet/jet/wiki/Expressions), [FAQ](https://github.com/go-jet/jet/wiki/FAQ)), [bob](https://github.com/stephenafamo/bob/releases), [Claude structured outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs), [PG wiki: Don't Do This](https://wiki.postgresql.org/wiki/Don't_Do_This), [boringsql: NULL in NOT IN](https://boringsql.com/posts/not-in-null/).
