# Smart Campaign Composer

A marketer writes what they want in plain words. Claude turns it into an audience rule (never SQL),
the system counts who it reaches on each channel, writes one SMS and one email, a human approves, and
the messages go out through a queue to mock SMS and email providers while the screen shows every
delivery live. Insider One case.

The product idea (D00): the marketer makes as few decisions as possible. The system builds the funnel,
the messages, the opt-out lines, the pace and the retries; it asks only what only a person can answer
(an unclear brief, a warning to accept, one approval), and shows everything it did.

## Run it

From the repository root, with Docker and Compose v2:

```bash
docker compose up           # or: make dev (builds and runs in the background)
```

The CRM seed loads on the first start and both mock providers start with the stack. Open
<http://localhost:5173> for the app and <http://localhost:3000> for Grafana (dashboard "SCC").
No `.env` is needed for the examples. To use the live model, copy `.env.example` to `.env`, set
`ANTHROPIC_API_KEY`, then run `docker compose up` again. Do not commit `.env`. A live run can append
briefs and model outputs to `scc-docs/ai-recordings/`; use synthetic data and review any new recordings
before committing.

- **Without a key** the service replays recorded Claude answers (`scc-docs/ai-recordings/`): the five example
  briefs work through message generation, including all three preset answers for the example that asks a
  question. Suggest / Shorter / More urgent / Friendlier replay recorded options. Manual edits work
  without a key; AI requests without a matching recording need one.
- **With a key** the AI is `claude-haiku-5-5`. The defaults are 200 AI requests a day and 2,000 a
  month locally, 20 a day and 200 a month with `make prod` (`AI_DAILY_LIMIT`, `AI_MONTHLY_LIMIT`, D25).
  One request is a planning attempt, a message generation or an options request.
- Only the UI (`127.0.0.1:5173`, API behind it at `/api`, OpenAPI `/openapi.json`, reference `/docs`) and
  Grafana (`127.0.0.1:3000`) are published. The dev UI also proxies `/metrics`; both modes proxy
  `/healthz` and `/readyz`. Databases and providers are not published.

With `make` installed, run these from the repository root using the default Compose file. No host Go or
Bun is needed. `make test` starts its own dependencies and does not need an API key or a running app.

```bash
make test     # DSL, mock providers and the service against real PostgreSQL (scripted LLM), then a typed UI build
make eval     # 30 briefs against the live model; set the key in .env first (billed API calls)
```

`make eval` writes its report to `scc-docs/journal/`. CI runs `make test` on pushes and pull requests
([workflow](.github/workflows/test.yml)).

## What it does

| Case requirement | How | Where |
|---|---|---|
| Brief → AI segment rule, validated, never raw SQL | Claude returns a rule in a small typed JSON language; a pipeline decodes, checks it against this CRM's real values, rejects contradictions, normalizes it and compiles a parameterized `SELECT` (go-jet) run by a read-only role that cannot see names, emails or phones | `scc-backend/dsl`, `planning`, D04, D12 |
| Unclear briefs | Up to 5 questions per round, up to 2 rounds. Options are counted before they are offered; answers make a new brief version | `planning`, D15, D39 |
| Counts | Per channel and consent-aware: only SMS, only email, both, total reach; one funnel per channel (everyone → consent → each condition) | `audience` |
| SMS ≤160 / subject ≤80, `{{first_name}}`, streamed | Drafts stream over SSE. SMS uses up to 160 GSM-7 septets including the opt-out line (Turkish letters folded, € counted as two); the email subject uses up to 80 Unicode code points. The given name is shortened when needed | `campaign`, D28 |
| Human approval | Review shows the message version and warnings. Approval checks that version, counts the audience again and freezes the message and recipient list; the marketer starts the send separately (D40) | `campaign`, D17, D19 |
| Async queue to a provider with errors and 429 | River (Postgres), one queue per campaign; two mock providers (SMS, email) with deterministic faults, timeouts and 429 with Retry-After | `sending`, `mock-providers`, D27, D30 |
| ≤100 msg/s per channel, retries, deduplication | One sender paces each channel at 95/s. Retries use backoff or `Retry-After`. A message claim and a provider idempotency key prevent repeats in the normal path; final status and job completion commit together | `sending`, D27, D44, D45 |
| Consent check | The worker rereads channel consent before sending through a separate CRM role. See the uncertain-retry limit below (D43) | `sending`, `crm/contacts.go` |
| Live dashboard, metrics, health | The sending page: progress per channel, pause/resume/stop, every delivery with its provider calls and person (name and city; the address masked), filterable. Prometheus metrics, `/healthz`, `/readyz`; Grafana with the golden signals and the sending funnel | `sending`, `observe`, D37 |

Beyond the case: demo opt-out footers (an SMS refusal line and a per-delivery email link), more
variables in the email body (`{{last_name}}`, `{{city}}`), AI options on request (three SMS and three
emails from a sentence like "shorter, more urgent"), folders and drag-and-drop, end-to-end traces with
one brief id across logs, traces and deliveries, and a dossier (`GET /api/briefs/{id}/dossier`) with the
brief history, campaign and up to 100 deliveries that failed, lacked consent or had an invalid address
(D37).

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

- No login. The app binds to loopback by default; the cross-origin write check and production host
  allowlist are not authentication. Do not expose it directly with real data or a live key.
- Bonus items: **scheduled sending is done** (the sending page: pick a time, or start now; D46) and
  **CI is done** (`.github/workflows/test.yml` runs `make test`). **A/B variants and per-language content
  are not done.** The SMS opt-out number and email unsubscribe link are placeholders; they do not update
  CRM consent.
- No browser (end-to-end UI) tests; `make test` runs the client's typed build and its unit tests.
- No frequency cap across campaigns and no manual retry. The system retries automatically. Sustained
  429s lead to holds of 1, 5 and 10 minutes (or longer if the provider asks), then pause affected
  campaigns until resumed (D44). A failed delivery stays failed; a stopped campaign is final.
- The saved [plan-v9 eval](scc-docs/journal/eval-plan-v9.md) scored 30/30. The two-category case now
  expects a clarification. The eval checks the first outcome and, where specified, the matching-contact
  total. It does not grade each condition, follow-up answers or the copy.

## Known limits

- **Consent and uncertain sends.** Consent is read right before each call; after an opt-out nothing is
  posted again. When an earlier call's answer was lost, the row says it may have been delivered before
  the opt-out (D43): the outcome is unknown, not settled with the provider. The consent read and the
  call are not atomic (a withdrawal in that millisecond is not seen).
- **Deduplication.** Claims match the contact, channel and approved template, not the rendered text.
  The mocks forget idempotency keys on restart or reset. An ambiguous failure can hold a claim without
  confirmed delivery. Stopping during an in-flight send can release its claim before acceptance is recorded.
- **Audience drift.** Approval uses a fresh CRM read, not the exact list shown in review. A same-size
  membership change can go unnoticed. Consent-aware counts are not a guarantee of usable addresses.
  Seed dates shift once, on first load, and age as long as the volume is kept.
- **One sender process.** The per-channel limit (95/s) and the 429 hold live in the process; two replicas
  would send ~190/s per channel, and a campaign is worked by the process that started it (or the next one
  that starts). More than one instance needs one sender owner (a Postgres advisory lock) or a shared token
  bucket. The compose runs one.
- **Very large campaigns.** Approval writes all recipients and starting enqueues all jobs, each in one
  transaction: fine for this CRM (10,000 people), slow at millions. The next step is freezing and
  enqueueing in pages (a feeder job).
- **Open from the last review against the case** (scc-docs/reviews): the AI's reading and the
  executable rule are not cross-checked in code (a valid rule can drop a filter the reading named;
  the review screen shows both); approval does not bind the exact recipient set the review counted;
  AI copy is checked for format and length, not for facts (an invented urgency passes); the editor can
  lose an edit that cannot be saved yet when leaving through the step menu; the review counts consented
  people, not usable addresses (invalid ones are skipped at send time); a keyless free-text answer
  that is not recorded fails and needs a key.
- **The input guard is a first filter, not the defence.** The backend validates typed rules and channel
  limits, but a valid rule can still misread a brief. Review the conditions and copy before approval.

## AI sessions: redaction and use

- **Redacted.** The exports in `ai-sessions/` (how: `ai-sessions/README.md`) cover the work on this case. Parts that belong to other
  projects and to my personal infrastructure (servers, deployment, tunnels, secret management, accounts)
  are redacted, as are API keys, credentials and personal data. Nothing about how this case was solved
  is removed: the prompts, the AI's proposals, what I rejected and why, and how I verified results stay as
  they were.
- **Use.** The exports are shared only to evaluate this application. I do not consent to their use for any
  other purpose, including training or evaluating models or building internal prompts, skills or
  playbooks. See [`LICENSE`](LICENSE).

## License

All rights reserved; viewing and running for evaluating this application only. See [`LICENSE`](LICENSE).
