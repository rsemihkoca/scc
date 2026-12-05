# Rounds after v0

v0 = tag `v0` (DSL pipeline, clarification, planner, audience UI). Every round: find problems (UI in
Chrome, code, tests), fix, test, commit, note here. "Decision" = something I decided that I would
otherwise have asked the owner; each is open for review.

## Setup (before round 1)
- Decision: `.env` is created by `sops -d` into the gitignored `.env` (owner's explicit request; the
  value is never printed). docker compose reads it. CLAUDE.md's "agents never run sops" rule now has
  this one exception.
- Verified with real Claude Haiku 5.5: case brief -> ready in 7s (627/447/506); "VIP" brief -> clarify
  with 3 measurable options and counts -> answer -> version 2 -> ready (729) in Chrome.

## Round 1 — prompt-injection defences, UI clipping
Found:
- (code) The brief could contain `</brief>` and write outside its delimiter in the prompt.
- (code) The guard could be bypassed with look-alike/invisible characters (zero-width space, full-width letters, soft hyphen).
- (code) The AI's free text (labels, brief_addition, feedback) had no size limit, and brief_addition is merged into the brief.
- (UI, Chrome) Sankey cut the first/last numbers ("10,000", "100%") at the edges.
Fixed:
- Delimiter neutralised in UserPrompt (`<brief>` look-alikes -> `[brief]`), tested.
- Guard normalises NFKC and drops Unicode format characters before matching; SQL patterns allow no space between words.
- Planner envelope limits: question/label 200, brief_addition 300, feedback lists 20 items; violations are sent back to the AI.
- Answers become a new version that passes the guard again (tested: an injected free-text answer is rejected and never reaches the AI).
- Sankey has side padding.
Decisions:
- Free-text clarification answers go through the same guard as briefs (they become the brief).
- Layers now: guard (code) -> delimiter + data-only rule (prompt) -> closed schema (structured output) -> DSL pipeline (code) -> read-only SELECT + role (DB). Personalisation is filled by code after the AI; contact names never reach a prompt.
