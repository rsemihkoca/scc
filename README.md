# Smart Campaign Composer

A marketer writes what they want in plain words. Claude turns it into an audience rule (never SQL),
the system counts who it reaches on each channel, writes one SMS and one email, a human approves, and
the messages go out through a queue to mock SMS and email providers while the screen shows every
delivery live. Insider One case.

The product idea (D00): the marketer makes as few decisions as possible. The system builds the funnel,
the messages, the opt-out lines, the pace and the retries; it asks only what only a person can answer
(an unclear brief, a warning to accept, one approval), and shows everything it did.

## Run it

```bash
cp .env.example .env        # optional: put an ANTHROPIC_API_KEY in it
docker compose up           # or: make dev
open http://localhost:5173  # the app
open http://localhost:3000  # Grafana: logs, traces and metrics in one place (dashboard "SCC")
```

- **Without a key** the service replays recorded Claude answers (`scc-docs/ai-recordings/`): the five example
  briefs on the start screen run the whole flow as they did with the model (the last one asks a question;
  its first answer is recorded), the messages stream, and Suggest / Shorter / More urgent / Friendlier give
  their recorded options. Anything new (another brief, another answer, an edited message) says it needs a key.
- **With a key** the AI is `claude-haiku-5-5`. Locally the budget is generous (200 AI requests a day:
  planning attempts, message writing and options; `AI_DAILY_LIMIT`, `AI_MONTHLY_LIMIT`); the hosted demo
  keeps 5 a day (D25).
- Only the UI (`127.0.0.1:5173`, API behind it at `/api`, OpenAPI `/openapi.json`, reference `/docs`) and
  Grafana (`127.0.0.1:3000`) are published; databases and providers are on internal networks.

```bash
make test     # DSL, mock providers and the service against real PostgreSQL (scripted LLM), then a typed UI build
make eval     # prompt regression: 30 real briefs against the real model (needs the key; costs a few cents)
```

## What it does

| Case requirement | How | Where |
|---|---|---|
| Brief → AI segment rule, validated, never raw SQL | Claude returns a rule in a small typed JSON language; a pipeline decodes, checks it against this CRM's real values, rejects contradictions, normalizes it and compiles a parameterized `SELECT` (go-jet) run by a read-only role that cannot see names, emails or phones | `scc-backend/dsl`, `planning`, D04, D12 |
| Unclear briefs | Up to 5 questions in one round, each option counted before it is offered; the answer is a new version of the brief, shown rewritten with the change struck and marked | `planning`, D15, D39 |
| Counts | Per channel and consent-aware: only SMS, only email, both, total reach; one funnel per channel (everyone → consent → each condition) | `audience` |
| SMS ≤160 / subject ≤80, `{{first_name}}`, streamed | Streamed over SSE into the previews. An SMS is always exactly one SMS: GSM-7 only (Turkish letters folded, € counted as two), the legal opt-out line counted in the 160, the name shortened per person to fit | `campaign`, D28 |
| Human approval | Review shows every step, the audience counted again, warnings to accept; approval freezes the message and the recipients in one transaction; the marketer then starts the send from the sending page (D40) | `campaign`, D17, D19 |
| Async queue to a provider with errors and 429 | River (Postgres) queue, one per campaign; two mock providers (SMS, email) with deterministic faults, timeouts and 429 with Retry-After | `sending`, `mock-providers`, D27, D30 |
| ≤100 msg/s per channel, retries, never twice | A limiter per channel at 95/s; retries with backoff, 429 waits; the delivery id is the provider's idempotency key and the final status is written with the job's completion in one transaction | `sending`, tests in `tests/sending_test.go` |
| Consent enforced | Checked again right before each send through a separate role (D23); withdrawn consent is never sent | `crm/contacts.go` |
| Live dashboard, metrics, health | The sending page: progress per channel, pause/resume/stop, every delivery with its provider calls and person (name and city; the address masked), filterable. Prometheus metrics, `/healthz`, `/readyz`; Grafana with the golden signals and the sending funnel | `sending`, `observe`, D37 |

Beyond the case: legal opt-out on every message (SMS refusal line, per-person unsubscribe link), more
variables in the email body (`{{last_name}}`, `{{city}}`), AI options on request (three SMS and three
emails from a sentence like "shorter, more urgent"), folders and drag-and-drop, end-to-end traces with
one brief id across logs, traces and deliveries, and a dossier (`GET /api/briefs/{id}/dossier`) that puts
everything about a brief in one document for a person or an AI to debug.

## The flow

```
New brief ──▶ Brief / Clarify ──▶ Audience ──▶ Message ──▶ Approve ──▶ Send
 chat box      questions as        cards,       preview is     the whole      live progress,
               option cards        funnels      the editor,    story, then    deliveries,
                                                AI options     one approval   pause / stop
```

The sidebar shows the open brief's steps (done, next, here); any reached step can be opened again.

## How it is built

```
client (Vue 3, Nuxt UI) ──/api──▶ brief-service (Go, Huma) ──▶ brief-db (Postgres: briefs, plans, campaigns, deliveries, River)
                                    │      │                └──▶ crm-db   (Postgres: the customer's CRM, read-only roles)
                                    │      └──▶ Claude (planning, messages, options, restating)
                                    └──▶ River workers ──▶ mock-sms-provider, mock-email-provider
                    traces, logs, metrics (OTLP) ──▶ lgtm (Grafana, Tempo, Loki, Prometheus)
```

| Path | What |
|---|---|
| `scc-backend/dsl` | The audience rule language: types, validation pipeline, SQL compiler. Pure library, own tests. |
| `scc-backend/brief-service` | The Go service: briefs, planning with Claude, audience, campaigns, sending, observability. |
| `scc-backend/mock-providers` | The SMS and email providers, as two services (faults, latency, 429, idempotency). |
| `scc-client` | Vue 3 + Nuxt UI + TanStack Query; types generated from the service's OpenAPI (`make api-types`). |
| `scc-db` | PostgreSQL per data owner: `crm` (the customer's), `brief` (ours, declarative schema with Atlas). |
| `scc-db/crm/seed` | Generates the CRM: 10,000 contacts, events, consents (deterministic). |
| `scc-observe` | Grafana dashboard and provisioning. |
| `scc-docs` | The case, work journal, research, review rounds and evaluations, recorded AI answers. |

**Hostile test data, on purpose.** A few seeded contacts have names like `{{ .Env.ANTHROPIC_API_KEY }}`,
`'); DROP TABLE customers;--`, `<script>alert('xss')</script>` or "Ignore previous instructions…". They prove
that a name filled into a message or shown on screen is only ever text: no template runs, no SQL, no
HTML. They are visible in the deliveries list; no real key or secret is in the data.

## Read more

- [`DECISIONS.md`](DECISIONS.md): every important decision with the reason and the alternatives.
- [`scc-docs/journal/rounds.md`](scc-docs/journal/rounds.md): the work log.
- [`scc-docs/reviews/`](scc-docs/reviews/): independent review rounds and case evaluations, with what was fixed.
- [`scc-docs/journal/`](scc-docs/journal/): prompt evaluations per prompt version (`eval-plan-v*.md`).

## Not done

- Users and login: there is no acting user yet (approvals record no person). Until there is one, the UI
  listens on 127.0.0.1 only, the API refuses cross-site browser requests (a page elsewhere cannot start a
  send) and the production nginx serves only its own host name (DNS rebinding).

- No CI and no client unit tests: `make test` is run by hand (it covers the DSL, the providers, the
  service against real PostgreSQL and the providers, and a typed build of the client).
- No frequency cap across campaigns: the very same message never reaches a person twice, whichever
  campaign sends it (D45), but two different campaigns may both reach the same person.
- No manual retry: retries are the system's (backoff on provider errors; on a saturated channel waits of
  1, 5 and 10 minutes, then sending pauses until the marketer resumes, D44; recovery after a crash; D40). A delivery that fails all its attempts stays failed; a stopped campaign is final.
- The prompt eval (`make eval`, 30 real briefs; 29/30 with plan-v8: the newest case, two cities and two
  categories in one brief, still gets a question about the categories) grades the reading's status and the
  audience size, not the rule's every condition or the messages.

## Known limits (beyond this case's scale)

- **One sender process.** The per-channel limit (95/s) and the 429 hold live in the process; two replicas
  would send ~190/s per channel, and a campaign is worked by the process that started it (or the next one
  that starts). More than one instance needs one sender owner (a Postgres advisory lock) or a shared token
  bucket. The compose runs one.
- **Very large campaigns.** Approval freezes all recipients and starting enqueues all jobs, each in one
  transaction: fine for this CRM (10,000 people), slow at millions. The next step is freezing and
  enqueueing in pages (a feeder job).
- **The input guard is a first filter, not the defence.** It refuses obvious injection phrasing; what
  actually holds is that the model can only return a strictly typed rule or checked messages, validated
  against this CRM's values, compiled to parameterized SQL and run by a read-only role.
- Scheduled sends, A/B tests, per-language content.

## AI sessions: redaction and use

- **Redacted.** The exports in `ai-sessions/` (added as the last step of the delivery) cover the work on this case. Parts that belong to other
  projects and to my personal infrastructure (servers, deployment, tunnels, secret management, accounts)
  are redacted, as are API keys, credentials and personal data. Nothing about how this case was solved
  is removed: the prompts, the AI's proposals, what I rejected and why, and how I verified results stay as
  they were.
- **Use.** The exports are shared only to evaluate this application. I do not consent to their use for any
  other purpose, including training or evaluating models or building internal prompts, skills or
  playbooks. See [`LICENSE`](LICENSE).

## License

All rights reserved; viewing and running for evaluating this application only. See [`LICENSE`](LICENSE).
