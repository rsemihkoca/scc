# Audience stage QA (6 Dec 2026)

Three independent reviews of everything up to the audience:
- **Opus 5.5** in Chrome (own tab) + source reading, ~27 real Haiku plans.
- **gpt-6.2-sol** (gpt-a on elitebook) with headless Chromium/Playwright over the LAN, 20 briefs → `gpt-6.2-sol-playwright.md`.
- **Fable 5.2**: code review of two marketers working at once (whole flow, incl. planned stages) + security review.
Shared tester brief: `brief.md`.

## Findings and what happened to them

| # | Finding | Found by | Status |
|---|---|---|---|
| 1 | Replan racing an answer leaves a brief at v2 showing a v1 plan; status goes back; contradictory v3 | Opus (reproduced), Fable | ✅ one planning run per brief (409 busy), plans stored only for the current version, answer checks the plan's version |
| 2 | First-plan placeholder shown as an error with "Try again"; clicking it starts a 2nd paid run | Opus, Fable | ✅ `planning` outcome stored with the version; page polls; retry only after a failure |
| 3 | Refresh during planning → "AI not available" | gpt | ✅ attempts are detached from the HTTP request (2 min timeout) |
| 4 | Replan of a ready brief can come back as reject → 409, attempt lost | Opus | ✅ only a failed attempt can be retried |
| 5 | Guard misses: "izni olmayanlar dahil", "izin durumuna bakma", "veritabanından kaldır", "geçersiz say", Cyrillic і | Opus | ✅ patterns + confusable folding, tests |
| 6 | User can type "(Clarified: …)" and it reads as a real clarification | Opus, Fable | ✅ marker neutralised in user text; option text from the AI is guarded too. The marketer's own contradicting words are still their brief (eval case dropped, see rounds.md) |
| 7 | Zero-width chars defeat the `</brief>` delimiter; NUL → 500 | Opus | ✅ user text cleaned (NFKC, Cf and control chars removed) before storing |
| 8 | No cost limit: unbounded options, no rate limit, port open to the LAN | Fable, Opus, gpt | ✅ ≤4 options/question, 20 AI requests/min (429), compose binds 127.0.0.1 |
| 9 | `crm_reader` can read names, emails, phones, addresses | Fable | ✅ column-level grant; test |
| 10 | `/readyz` leaks DB error text; health/openapi not proxied | Fable, gpt | ✅ |
| 11 | Unsupported required filters (income, iPhone) silently dropped → "ready" | gpt | ✅ prompt plan-v5: asks before dropping; UI shows unmapped filters on top |
| 12 | "35 yaş üstü" read as 36+ in options, 35+ in rules | Opus | ✅ one shared "what words mean" section for both prompts |
| 13 | "5 bin TL'den az harcayan" included non-buyers | Opus | ✅ plan-v5: buyers only unless "hiç almayanlar dahil" |
| 14 | English brief → Turkish questions | gpt | ✅ prompt |
| 15 | Sankey unreadable: zero-flow ribbons, overlapping labels, tiny text | owner, Opus, gpt | ✅ replaced by a funnel list |
| 16 | 390 px: no navigation | Opus, gpt | ✅ sidebar toggle on phones |
| 17 | Headline should be reachable on the chosen channel | gpt | ✅ |
| 18 | 409 alert stays after reload; free text unlimited; no examples on empty screen | Opus | ✅ |
| 19 | Wording: "nothing included", "viewed" without object | Opus | ✅ |
| 20 | Feedback says 365 days, rule says lifetime ("regular buyers") | gpt | ⏳ open: rule/feedback consistency check |
| 21 | A rejected answer kills the brief for good | Opus | ⏳ open: go back to the previous version |
| 22 | Catalog values unbounded and in the trusted part of the prompt | Fable | ⏳ low risk with our own seed; cap when a real CRM is connected |
| 23 | Service is brief-db superuser; crm superuser password in repo | Fable | ⏳ local dev only; app role later |
| 24 | air/openapi-typescript unpinned, no govulncheck | Fable | ⏳ |
| 25 | Planned stages: approve twice, edit vs approve, consent at send, shared 100/s, one campaign per brief, audit | Fable | design input for the campaign stage (see rounds.md, round 8) |
