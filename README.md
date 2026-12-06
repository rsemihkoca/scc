# Smart Campaign Composer

A marketer writes what they want in plain words; Claude turns it into an audience rule, the system
counts who it reaches, and (next stages) writes the SMS and email, a human approves, and the messages
go out through a queue to a mock provider while a dashboard shows the delivery live.

Insider One case. Status: **work in progress** — see [What works today](#what-works-today).

## Run it

```bash
cp .env.example .env        # optional: put an ANTHROPIC_API_KEY in it
docker compose up           # or: make dev
open http://localhost:5173
```

- **Without a key** the service replays recorded Claude answers (`scc-docs/ai-recordings/`): the example
  briefs on the start screen work exactly as they did with the model; any other brief says it needs a key.
- **With a key** every brief is planned by `claude-haiku-5-5`. AI requests are limited to 5 a day and 50 a
  month (`AI_DAILY_LIMIT`, `AI_MONTHLY_LIMIT`).
- Only the UI is published, on `127.0.0.1:5173`; the API is behind it at `/api` (OpenAPI: `/openapi.json`,
  reference: `/docs`). Databases are on internal networks only.

```bash
make test     # DSL + service tests against real PostgreSQL with a scripted (mock) LLM, then a typed UI build
make eval     # prompt regression: 29 real briefs against the real model (needs the key; costs money)
```

## What works today

| Stage | State |
|---|---|
| Brief → clarification → validated audience rule → counts per channel | ✅ |
| Message generation (streamed SMS + email, 160 / 80 limits, `{{first_name}}`), edit, approve | ⏳ next |
| Queue, ≤100 msg/s per channel, retries, never twice, consent at send time, mock provider | ⏳ |
| Live delivery dashboard, metrics | ⏳ (health and readiness: ✅ `/healthz`, `/readyz`) |
| `ai-sessions/` export (redacted) | ⏳ at delivery |

## How a brief becomes an audience

```
brief ──guard──▶ Claude: read ──▶ ready ──▶ Claude: rule (JSON) ──▶ DSL pipeline ──▶ SQL (SELECT) ──▶ counts
   (regex,          (ready /        │                                  decode → schema →        read-only role,
   no AI)            clarify /      └▶ clarify: ≤5 questions; every     semantic → normalize →   one snapshot
                     reject)           option's rule is written and     compile (go-jet)
                                       counted; the answer is a new
                                       version of the brief
```

- **Claude never writes SQL.** It returns a rule in a small typed JSON language (`scc-backend/dsl`); the
  pipeline rejects anything that is not valid, real (values that exist in this CRM) or consistent
  (contradictions, tautologies), and sends the problems back to Claude once. The compiler only produces
  `SELECT` with bound parameters; the CRM role can only read, and cannot see names, emails or phones.
- **Nothing the AI did is hidden** (D22): the screen shows what it understood, what it assumed, what it
  could not apply and why, and what is actually counted — written by code from the rule, not by the AI.
- **Counts are per channel and consent-aware**: one funnel per channel (everyone → consent → each filter).

## Layout

| Path | What |
|---|---|
| `scc-backend/dsl` | The audience rule language: types, validation pipeline, SQL compiler. Pure library, own tests. |
| `scc-backend/brief-service` | Go service (Huma): briefs, versions, planning with Claude, audience counts. |
| `scc-client` | Vue 3 + Nuxt UI; TypeScript types generated from the service's OpenAPI (`make api-types`). |
| `scc-db` | PostgreSQL per data owner: `crm` (the customer's data, read-only for us), `brief` (ours). Init SQL. |
| `scc-db/crm/seed` | Generates the CRM data: 10,000 contacts, ~180k events, consents (deterministic). |
| `scc-docs` | The case, work journal, review rounds and evaluations, recorded AI answers. |

## Read more

- [`DECISIONS.md`](DECISIONS.md) — every important decision, with the reason and the alternatives.
- [`scc-docs/journal/rounds.md`](scc-docs/journal/rounds.md) — the work log, including decisions taken without asking.
- [`scc-docs/reviews/`](scc-docs/reviews/) — independent QA rounds and case evaluations, with what was fixed.

## AI sessions: redaction and use

- **Redacted.** The exports in `ai-sessions/` cover the work on this case. Parts that belong to other
  projects and to my personal infrastructure (servers, deployment, tunnels, secret management, accounts)
  are redacted, as are API keys, credentials and personal data. Nothing about how this case was solved
  is removed: the prompts, the AI's proposals, what I rejected and why, and how I verified results stay as
  they were.
- **Use.** The exports are shared only to evaluate this application. I do not consent to their use for any
  other purpose, including training or evaluating models or building internal prompts, skills or
  playbooks. See [`LICENSE`](LICENSE).

## License

All rights reserved; viewing and running for evaluating this application only. See [`LICENSE`](LICENSE).
