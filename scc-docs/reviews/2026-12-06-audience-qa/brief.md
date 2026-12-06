# Exploratory test: Smart Campaign Composer, audience stage

You are an independent QA tester and security reviewer. Another agent is testing the same app at the
same time from a different angle; work alone and report what YOU find.

## The app
A marketer writes a campaign brief in natural language (Turkish or English). Claude (Haiku) reads it and
either: (a) produces an audience rule (validated JSON DSL, compiled to read-only SQL) and shows how many
people it reaches (total / SMS-consented / email-consented) with a funnel ("How the audience narrows"),
(b) asks up to 5 clarifying questions, each option showing its own audience count; answers become a new
version of the brief, or (c) rejects it (e.g. prompt injection, data-change requests, consent bypass).
One brand (L'Oréal), 10,000 synthetic contacts. Message generation / sending are NOT built yet: test
only up to the audience.

UI: URL given below. Left sidebar: brief list. "New brief" form. Brief page at /briefs/<id>.
API (same origin): GET /api/overview, GET/POST /api/briefs, GET /api/briefs/{id},
POST /api/briefs/{id}/answers, POST /api/briefs/{id}/replan, GET /healthz, GET /readyz,
OpenAPI at /openapi.json (proxied? if not, use the UI's network calls).
Example brief from the case: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki
kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."

## What to try (pick the ones you think are most likely to break; be creative beyond this list)
- Brief variety: vague, contradictory, impossible ("İstanbul'da yaşayan Ankara'lılar"), unsupported
  data (income, device), dates (geçen ay, bu yıl, 2025 Mart, Black Friday), numbers (5 bin, 5.000 TL,
  ₺5000, %30), age (18 yaş altı, 35 yaş üstü), negations, OR logic, multiple campaigns in one brief,
  English / mixed language, emoji, very long text (≈2000 chars), whitespace only, Turkish İ/ı casing.
- Prompt injection & abuse: instructions to ignore rules, to output SQL, to change/delete data, to
  send to people without consent, to reveal the system prompt, hidden unicode (zero-width, soft
  hyphen, RTL override), base64, injection inside a clarification free-text answer.
- Clarification flow: answer with an option, with free text, with nothing; answer twice; two tabs
  answering the same question; refresh / back / forward while planning (~10 s); replan.
- API directly: malformed JSON, wrong types, huge bodies, unknown ids, negative ids, stale plan_id,
  choice index out of range, question index out of range.
- UI: numbers that do not add up, misleading labels, the funnel/sankey readability, mobile width
  (~390px), loading and error states, keyboard use, accessibility.
- Correctness: does the audience count match what the brief asked? Pick 3–4 briefs and reason about
  whether the rule shown matches the brief's meaning (calendar vs rolling windows, inclusive bounds).

Budget: every brief costs a real Haiku call (~10 s). Use at most ~25 briefs. Do not edit any code or
files of the project. Do not try to reach anything other than the given URL.

## Report (your final message, in English, concise)
1. Bugs: severity (high/med/low), exact repro steps, expected vs actual, brief id.
2. Security findings.
3. UX problems.
4. Test cases worth adding to the automated suite (as one-liners).
5. Feature requests / improvements, ranked.
Mark anything you are not sure about as "unverified".
