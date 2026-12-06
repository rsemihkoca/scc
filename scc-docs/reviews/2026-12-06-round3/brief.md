# Round 3 code review: campaign, sending, observability, client (proposer + bug hunter)

You review the Smart Campaign Composer repository (Insider One case) at
/Users/rsemihkoca/Projects/InsiderCase/scc. Read only: do not edit any file, do not run docker / make /
sops, never read `.env`. You may run `go vet`, `go build` and `GOWORK=off`-free read commands.

The owner's principles are the standard (DECISIONS.md D26, D10, D14, D22):
- Human readability first; the code explains and accounts for itself. OOP thinking, well-applied
  design patterns that make code easier to read.
- High cohesion, loose coupling; single responsibility; single source of truth.
- Open/closed: a new kind / channel / status extends, it does not edit existing code.
- Zero fragility; strictly typed (no nulls; a missing field is a new type).
- Deterministic: what happens on async / timeout / failure / retry is written in the code.
- Simple. Prefer a trusted, widely used library when one does the job.

Round 2 (scc-docs/reviews/2026-12-06-code-simplicity/) already covered the DSL and planning. Focus on
what was built after it (git log since commit 7693bed):
- scc-backend/brief-service/campaign (messages, GSM-7 text rules D28, review, approval, SSE generate)
- scc-backend/brief-service/sending (River queue, worker, rate limit, retries, consent re-check D23,
  delivery list, attempts), scc-backend/mock-providers
- observe (Prometheus, OpenTelemetry tracing D37, logs), dossier, api, main.go wiring
- scc-db/brief/schema.sql (Atlas, D35), Jet usage (D34)
- scc-client/src (pages: brief, sending; DeliveryList, SendPanel, CampaignPanel, ReviewPanel,
  theme.ts/theme.css D38, queries.ts, steps.ts)
- tests: scc-backend/brief-service/tests, mock-providers/tests

Case requirements that must hold: never send twice, consent enforced at send time, ≤100 msg/s per
channel, retries with backoff, 429 handling, idempotent approval, SMS ≤160 / subject ≤80.

## Report (final message, English, concise; it is saved as the review)
1. **Bugs and risks** (most severe first): file:line, a concrete failure scenario, the fix. Especially
   double-send paths, races between pause/stop and the worker, trace/consent/privacy leaks (PII in
   logs, traces or the dossier), missing tests for a case requirement.
2. **Top proposals** for readability / fewer lines, ranked by gain/effort, with before/after sketch.
3. **Things to delete**: dead code, duplicates, abstractions that do not pay for themselves.
4. **Readability issues**: names, long functions, comments that lie.
5. What is good and should be kept (briefly).
Mark anything unverified. No generic advice: every point names a file and a concrete change.
