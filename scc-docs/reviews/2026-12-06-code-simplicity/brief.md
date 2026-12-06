# Code review: less code, more readable (proposer)

You review the Smart Campaign Composer repository (Insider One case) at
/Users/rsemihkoca/Projects/InsiderCase/scc. Read only: do not edit any file, do not run docker / make /
sops, never read `.env`.

The owner's principles are the standard (DECISIONS.md D26, D10, D14, D22):
- Human readability first; the code explains and accounts for itself. The owner thinks in OOP and
  likes well-applied design patterns that make code easier to read.
- High cohesion, loose coupling; single responsibility; single source of truth.
- Open/closed: adding a new kind / rule / channel extends, it does not edit existing code.
- Zero fragility; strictly typed (no nulls; a missing field is a new type).
- Deterministic, not stochastic: what happens on async / timeout / failure is written in the code.
- Simple. Prefer a trusted, widely used third-party library / pattern / integration when one does the
  job (like "use TanStack Query directly, use Zustand directly" in a React app).

Read: README.md, DECISIONS.md, scc-docs/journal/rounds.md, scc-docs/research/*.md (Restate and River
were already evaluated: River OSS is the plan for sending), then the code:
scc-backend/dsl (rule language, validation pipeline, compiler), scc-backend/brief-service (api, brief,
planning, planner, audience, crm, guard, config, main), scc-client/src (Vue 3 + Nuxt UI + openapi-fetch),
scc-db, scc-seed, Makefile, docker-compose.yml.

Upcoming stages to design for (propose libraries/patterns for these too): campaign aggregate and state
machine (draft → approved → sending ⇄ paused → completed/stopped), streamed message generation (SSE)
with SMS ≤160 / subject ≤80 and `{{first_name}}`, an editor that shows spaces/newlines, approval,
River queue + mock SMS/email provider (errors, delays, 429), live dashboard + Prometheus metrics.

Look up current (Dec 2026) libraries on the web when you propose one; give the URL, licence, maturity.

## Report (final message, English, concise; it is saved as the review)
1. **Top 10 proposals**, ranked by (readability gain + lines removed) / effort. For each: where
   (file:line), the problem in one sentence, the proposal (library or pattern), a short before/after
   sketch, estimated lines removed/added, risk, and which principle it serves.
   Candidates to judge, not to assume: a single table per union that drives decoding, schema and
   marshalling in the DSL (kinds are spelled in three places); a state-machine library or a typed
   transition table for brief/campaign lifecycles; TanStack Query (vue-query) for the client's
   loading/polling/refresh; a validation library on the client; sqlc/Jet for the brief store's raw SQL;
   errgroup / samber/lo / slices; a templating library for `{{first_name}}`; an SSE library
   (e.g. tmaxmax/go-sse) and a client SSE reader; Huma features we hand-roll; testcontainers vs our DB
   helpers.
2. **Things to delete**: dead code, duplicated helpers, abstractions that do not pay for themselves.
3. **Readability issues**: names, long functions, mixed responsibilities, comments that lie.
4. **For the next stages**: the libraries and patterns you would use and why, in one table.
5. What is already good and should be kept (briefly).
Mark anything unverified. No generic advice: every point names a file and a concrete change.
