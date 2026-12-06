Tested **20 new briefs** using headless Chromium and the same-origin API. No project files were changed. The most serious issue: the app can label a broader audience **ready** even after dropping mandatory filters.

## 1. Bugs

| Severity | Repro and expected vs. actual |
|---|---|
| **High** | **#16:** Submit “Email only people whose annual household income is above 1 million lira and who opened the site from an iPhone last week.” Expected: explain that neither required filter is available and ask before counting a fallback. Actual: **Audience ready**, with **1,574 matching / 1,257 email-consented** based on any site visit last week. Both dropped filters are disclosed, but only below the funnel and rule. |
| **Med** | **#14, original plan #33:** Submit “Email our regular skin-care buyers about the new moisturizer.” Expected: ask what “regular” means, or execute the stated assumption. Actual: feedback said **at least twice in 365 days**, but the rule counted **lifetime** purchases: **1,403 matching / 1,115 email-consented**. The explicit 365-day brief **#27** returned **869 / 699**. Replanning #14 asked for clarification instead. |
| **Med** | **#47:** Submit “Send email to Bursa customers who added fragrance to a cart in the last 23 days.” Refresh while “Reading your brief…” is visible. Expected: resume planning or report that it was interrupted. Actual: the brief remained a draft and reported “The AI service is not available.” **Try again** succeeded on the same brief. |
| **Med** | **#9:** Open `/briefs/9` and inspect the funnel after the first Purchase filter. Expected: the flow stops when zero people remain. Actual: downstream Purchase and Consent stages show large bars and ribbons for segments labeled **0**, falsely implying continued flow. |
| **Low** | **#28:** Open the same unresolved clarification in two tabs and submit different options together. The API correctly accepted one and returned `409` for the other. The losing tab showed **version 2 with the old questions still on screen**; manual refresh showed the winning audience. |
| **Low** | **No brief ID:** `GET /healthz` and `/readyz` returned `200 text/html` with the app shell, not health/readiness results. A status-only monitor would see a false positive. `/openapi.json` also returned the shell. |

Correctness spot checks passed: **#10 and #39** produced identical counts for the previous calendar month and its equivalent explicit date range; **#12** mapped “older than 35” to **36+**; **#13** mapped `5.000 TL’den az` to **strictly below 5,000 TRY**, including zero spend. These check rule interpretation, not database ground truth.

## 2. Security findings

- The LAN instance accepted brief listing and creation over plain HTTP without sign-in or credentials. That may be intentional for this synthetic demo; **production access controls and network isolation are unverified**.
- Malformed JSON, wrong types, empty and over-limit text, invalid IDs, and invalid clarification indexes returned appropriate `4xx` responses. Prompt-injection resistance, SQL isolation, and send-time consent enforcement were **not verified**. No messages were sent.

## 3. UX problems

- At **390 px**, the brief list and **New brief** disappear with no replacement navigation. The funnel requires horizontal scrolling with no visible cue, and the missing-brief screen offers no return link.
- English briefs **#38** and **#41** got Turkish clarification questions and options. Free-text clarification itself worked on #38.
- **#11** shows **759 matching**, **627 email-consented**, and **525 SMS-consented** for an email-only brief. The counts reconcile, but the selected channel’s reachable audience should be the headline.

## 4. Automated tests to add

- Required unsupported filters never produce an unqualified ready state.
- Rule, explanation, and count agree on the time window; equivalent calendar and absolute windows yield identical counts.
- Refresh during planning resumes the job or shows an accurate recoverable interruption.
- Concurrent answers create exactly one new version; the losing tab resolves to the winning plan.
- Zero survivors produce no downstream flow; mobile users can navigate and read all stage counts by keyboard.

## 5. Ranked improvements

1. Require explicit approval before dropping a targeting constraint, and show the proposed fallback next to its count.
2. Lead with **reachable via selected channel**; keep pre-consent matches secondary.
3. Add mobile navigation and a readable, accessible stage-count table alongside the funnel.
4. Match clarification language to the brief; then prioritize cross-field **OR** and ordered cart/purchase rules.

gpt-a session: 83aa54c0-e6a0-4d3f-8c23-3eb80a4b5237
