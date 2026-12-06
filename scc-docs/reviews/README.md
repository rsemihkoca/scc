# Review rounds

Every round: who reviewed, what they were given, what they found, what was fixed. Reports stay as
written by the reviewer; the round's README holds the status of each finding.

| Round | Date | Scope | Reviewers | Result |
|---|---|---|---|---|
| 0 | 5 Dec | DSL scenarios (25 briefs) | Opus 5.5, gpt-6.2-sol | `2026-12-05-dsl-scenarios/` → validators and golden tests |
| 0b | 5–6 Dec | Rounds 1–5 code review + campaign advisory | Fable 5.2, gpt-6.2-sol | fixed in round 7 (`journal/rounds.md`) |
| 1 | 6 Dec | Audience stage, end to end: UI, API, security, two marketers at once | Opus 5.5 (Chrome), gpt-6.2-sol (Playwright), Fable 5.2 (code) | `2026-12-06-audience-qa/` — 25 findings, 19 fixed, 6 open |
| 3 | 6 Dec | Campaign, sending, observability, client: bugs + simplicity | Fable 5.2 | `2026-12-06-round3/` — 12 bugs/risks, 9 fixed |
| 2 | 6 Dec | Code simplicity against D26: fewer lines, libraries, patterns, next stages | Fable 5.2 (proposer) | `2026-12-06-code-simplicity/` — 10 proposals, deletions, readability list |

## Case evaluations (milestones)
A reviewer playing an Insider One interviewer scores the repository against the case
(`evaluator.md`, reusable). Results: `evaluations/`.

| # | Date | After | Model | Score |
|---|---|---|---|---|
| 1 | 6 Dec | audience stage QA (commit 9a7addb) | gpt-6.2-sol | **50/100** (LLM 14/25 · architecture 12/20 · backend 7/20 · frontend 9/20 · tests 8/15) |
| 2 | 6 Dec | whole flow, before delivery (commit f24d918) | Fable 5.2 | **78/100** (LLM 20/25 · architecture 16/20 · backend 16/20 · frontend 15/20 · tests 11/15) |

## How a round runs
1. A shared brief for the testers (`<round>/brief.md`): what the app does, what to attack, a budget of
   real AI calls, report format. Testers work independently, from different angles and models.
2. Their reports are saved unchanged in the round folder.
3. The round README lists each finding, who found it, and its status (fixed / open / design input).
4. Fixes get tests; the round is logged in `journal/rounds.md`.
