# Round 3 review: campaign, sending, observability, client

Root: `/Users/rsemihkoca/Projects/InsiderCase/scc`. Paths below are relative to it; backend paths are under `scc-backend/brief-service/` unless they start with `scc-`.

Method: read-only. I read every file named in the brief's focus list plus River v0.51.2 source in the module cache. `go vet ./...` is clean. No tests, docker or UI were run, so every UI behaviour below is from reading the code.

## 1. Bugs and risks (most severe first)

**B1. A delivery can stay `pending` forever and the campaign never completes.** `sending/worker.go:64-66, 84-85, 92-94, 103-106, 124-134`
- Only the `Unreachable` branch (`worker.go:114`) checks `job.Attempt >= job.MaxAttempts`. Every other error return is a plain error: `rows.load`, `contacts.Reach`, `limiters.Wait`, `rows.snooze`, a failed `finish`.
- River counts each as an attempt and discards the job after 8. The row stays `pending`, `completeIfDoneTx` never fires, and nothing re-enqueues (`Start`, `sender.go:146-163`, only re-adds queues).
- Scenario: the CRM database (a separate server) is unreachable for about 2 minutes during a send (backoff 1+2+4+8+16+32+60 s). `Reach` fails instantly, so the 20 workers burn through the whole queue. Every job of the campaign is discarded and the campaign shows "sending" with N pending for good.
- Same result when `JobTimeout` (30 s) cancels the context mid-call on the last attempt: `finish(ctx, …)` runs on a dead context.
- Fix:
  - Treat infrastructure errors (CRM or brief DB) as `river.JobSnooze(backoff)`, not as an attempt.
  - Add a reconcile step in `Start` and `Resume`: `InsertMany` a job for every `pending` row of a sending campaign. The unique-by-args option already skips rows with a live job, and discarded jobs are outside River's default unique states.
  - Add a test: CRM pool closed mid-send, then restored; the campaign completes.

**B2. An SMS can exceed one SMS: GSM-7 extension characters count as one.** `campaign/text.go:86, 118, 156`
- `€ ^ { } [ ] ~ | \` cost two septets each, but `Length` and `Personalize` count runes.
- Scenario: a 160-rune SMS containing "50€" is 161 septets, so two parts. Approval allows it, and D28 says that must never happen.
- The mock has the same blind spot (`scc-backend/mock-providers/provider/channels.go:34`), so no test can catch it.
- Fix: one `smsLength(text)` that adds 1 per rune in `gsm7Extended`, used by `Check` and `Personalize` for the sms spec, and the same count in the mock. Add a test with 159 characters plus `€`.

**B3. A name with a letter outside the fold table fails the delivery.** `sending/worker.go:141`, `campaign/text.go:131`
- `ToGSM(who.FirstName)` folds only the listed pairs. "María", "Zoé", "Łukasz" or a Cyrillic name leaves a non-GSM rune, the provider rejects with 400, and the person gets `failed`.
- The seed is safe: I checked all 243 strings in `scc-db/crm/seed/names.go` and none has such a character. This is latent for real CRM data.
- `Review` does not count these people, so the marketer is never told.
- Fix: after the fold, fall back deterministically (drop the name, or use a Unicode-decomposition strip) and count those people in the review warning.
- Related: `Personalize`'s `fits` result is ignored by all three callers (`worker.go:141, 144`, `service.go:335`). Either fail the delivery when `!fits` or delete the return value.

**B4. PII leaves the CRM boundary through `detail`.** `sending/worker.go:89`
- `fmt.Sprintf("%q is not a usable %s address", who.Address, …)` writes the raw phone or email into `deliveries.detail` in the brief database, which the `crm_reader`/`crm_sender` role split deliberately keeps free of personal data.
- It is returned unmasked by `GET /api/campaigns/{id}/deliveries` (`sending/list.go:25`), while `Person.Phone` and `Person.Email` on the same row are masked.
- It is also included in the dossier (`dossier/dossier.go:100-114`), which is explicitly meant to be handed to an AI.
- Fix: write "the phone is not a valid E.164 number" / "the email is not a valid address" with no value.
- Related, your call: the dossier's `Row.Person` carries full name and city. If the dossier goes to an external model, drop `Person` there and keep `contact_id`.
- Unverified: the `?person=<name>` search (`list.go:36`) probably lands in the otelhttp server span as a URL or query attribute and so in Jaeger. I did not check the otelhttp version's attributes. If so, filter it or strip the query.

**B5. Pause, resume and stop are two non-atomic steps.** `sending/sender.go:203-256`
- The status moves in one transaction, then `QueuePause` / `QueueResume` runs separately.
- Scenario: `Resume` commits `sending`, then `QueueResume` fails (pool blip). The campaign says "sending", the queue stays paused, and a second `Resume` returns `ErrBadTransition` because the status is no longer paused. It is stuck until a manual fix.
- `StopCampaign` has the same shape: the jobs never drain.
- Fix: River 0.51.2 has `QueuePauseTx` and `QueueResumeTx` (`client.go:2867, 2940`). Call them inside the same `pgx.BeginFunc` as `MoveTx`. This also deletes `Sender.move`.

**B6. After approval the approve page shows "Counting the audience now…" forever.** `scc-client/src/components/ReviewPanel.vue:17`
- `approved = status === 'approved'`, but the real flow goes `approved → sending` inside the approval transaction, so this is never true.
- `useReview` is disabled for non-drafts (`queries.ts:37`), and a disabled query with no data reports `isPending`.
- Scenario: click the "Approve" step on any sending or completed campaign.
- Fix: `status !== 'draft'`, as `CampaignPanel.vue:22` already does.

**B7. Review and Generate read the brief's latest plan, not the campaign's plan.** `campaign/service.go:151, 280`
- `campaign.go:12-13` and the schema comment promise the campaign never reads "the latest plan" again, and `campaigns.plan_id` exists.
- `Planned`, `Minors` and `Unmapped` come from `Briefs.LatestPlan` while the rule comes from `c.Rule`.
- Unverified whether a ready brief can get a newer plan today. If it can, the warnings describe a different rule than the one sent.
- Fix: load the plan by `c.PlanID`.
- The "minors" warning uses the planning-time count, not the recount. Either recount or label it "at planning".

**B8. Review binds one SQL parameter per SMS recipient.** `crm/crm.go:141-146`
- `IN ($1…$N)` exceeds Postgres's 65,535-parameter limit for an "everyone" campaign on a larger CRM, so review and approval return 500.
- Fix: `id = ANY($1::bigint[])`, one parameter. Apply the same in `crm/contacts.go:65` and `sending/list.go:65`.
- `list.go:58` silently truncates a name search to 1,000 contacts in arbitrary order. Searching "a" hides deliveries.

**B9. Every delivery continues the approval's trace.** `sending/sender.go:176`, `sending/worker.go:57`
- A 50k-recipient campaign is one trace with 150k+ spans (deliver, HTTP client, provider.receive). Jaeger cannot render that.
- D37 asked for continuation; a span link keeps the pointer without the single giant trace. `approvals.trace_id` and `delivery_attempts.trace_id` already cross-reference.
- Fix: `tracer.Start(ctx, …, trace.WithNewRoot(), trace.WithLinks(link))`.

**B10. A concurrent double approve returns 409 to the loser.** `campaign/service.go:352`
- Both requests pass the `ApprovalOf` check, and the second fails `Store.Approve` with `ErrBadTransition`.
- There is no double send: the unique constraint and the conditional `UPDATE` hold.
- Fix: on `ErrBadTransition`, re-read `ApprovalOf` and answer as the sequential path does.

**B11. Shutdown.** `main.go:160, 168-178`
- `ListenAndServe` returns as soon as `Shutdown` is called, so `run` returns while requests (including an SSE generation) are still draining.
- `sender.Stop(context.WithoutCancel(ctx))` has no deadline.
- Fix: wait for the shutdown goroutine, and give `Stop` the `cfg.ShutdownTimeout`.

**B12. Smaller items.**
- `main.go:145-156`: the gauge is registered before `err` from `sending.New` is checked. Its scan error is ignored, so a timeout reports 0 pending. It counts by `status` alone, which the `(campaign_id, status)` index does not serve.
- `sender.go:136-142`: `addQueue` marks the queue as added even when `Queues().Add` fails. Queues are never removed (`Queues().Remove` exists), so every finished campaign keeps a producer polling every 200 ms until restart.
- `api/campaign.go:100-103` with `scc-client/src/generate.ts:37`: a failed generation loses its status. A budget 429 or a 409 becomes `ApiError(500)`. Add `status` to `FailedEvent`.
- `delivery.go:210`: the attempt insert's error is dropped silently, and it runs on the job context, so a timed-out call often leaves no attempt row.
- `worker.go:132`: the `scc_deliveries_total` metric increments even when `finishTx` changed no row.
- `worker.go:144`: email subjects are shortened silently. Review counts SMS shortening only.
- Inherent, worth one line in the docs: a stop or a final failure after a lost answer records `cancelled` / `failed` although the provider may have delivered.

**Missing tests for case requirements.**
- B1: infrastructure failure mid-send.
- B2: septet counting.
- Concurrent approval (B10).
- The real `Service.Approve → EnqueueTx → sent` path. `campaign_test.go` runs with `OnApproved` nil, and `sending_test.go:135` fabricates the approval by SQL.
- Name shortening at send time, where the provider receives ≤160.
- The rate limit under retries and 429s. `sending_test.go:330` uses the reliable provider only.

## 2. Top proposals (gain/effort)

1. **Atomic controls (B5).** About 20 fewer lines and removes a stuck state.
   ```go
   // before: s.move(...); s.river.QueuePause(ctx, q, nil)
   // after:
   pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
       if err := campaign.MoveTx(ctx, tx, id, campaign.Pause); err != nil { return err }
       return s.river.QueuePauseTx(ctx, tx, queueOf(id), nil)
   })
   ```

2. **One helper for "statuses as SQL list".** The same loop is written four times: `campaign/store.go:122-125, 160-163`, `sending/delivery.go:100-103, 119-125`. Add `briefdb.Strings[S ~string](ss []S) []pg.Expression`. `completeIfDoneTx` and `Store.Approve` can then call a `MoveTx` variant that takes an extra condition instead of rebuilding the `UPDATE`.

3. **Channel as one value (open/closed).** `"sms"` / `"email"` literals decide behaviour in seven places: `sender.go:99`, `worker.go:140, 152`, `provider.go:51`, `delivery.go:185`, `crm/contacts.go:38`, and `SendPanel.vue:59`.
   ```go
   type channel struct {
       name    string
       limiter *rate.Limiter
       url     string
       valid   func(addr string) bool
       render  func(campaign.Message, crm.Reachable) Outgoing
       payload func(Outgoing) any
   }
   ```
   `worker.render`, `validAddress` and the branch in `Providers.Send` become lookups, and a third channel is one table entry.

4. **Outcome types carry their own record.** A new outcome currently edits two switches (`delivery.go:197-207`, `worker.go:99-118`). Give `Outcome` a `record() (kind, detail string)` method, so `attempt()` loses its switch and the fall-through `return fmt.Errorf("unknown provider outcome")` goes away.

5. **Split `worker.Work` (65 lines, 9 endings) along its own comment.** `gate(d)` for campaign status, `recheck(ctx, d)` for consent and address, `settle(ctx, job, d, outcome)`. `Work` then reads as four lines.

6. **Split `Service.Review` (80 lines).** `recipientsOf(matches, channels)` and `warningsFor(...)`. Read `s.Clock()` once: `service.go:288` and `:292` take two different "now" values for one review.

7. **`ChannelCounts` as `map[Status]int` initialised with every status.** Removes the 16-line `add` switch (`delivery.go:137-152`) and the hand-kept list in `SendPanel.vue:55`, which can iterate `deliveryLabel`. Trade-off: the OpenAPI type becomes a map. Take it only if you accept that.

8. **Move the pending gauge into `sending`** (`Sender.Pending`). `main.go` then no longer imports Jet and the table package.

9. **Client.**
   - Export the placeholder regex from `message.ts`; it is repeated at `message.ts:8, 9` and `CampaignPanel.vue:78`.
   - Put the grid template in one const; it is duplicated at `DeliveryList.vue:50, 54`.
   - Read the tenant name from the overview query instead of the hardcoded "L'Oréal · SMS" in `SmsPreview.vue:12`.

## 3. Things to delete

- `observe/trace.go:36-37, 48`: `OpProviderCall` and `OpRecoverOnBoot` are never used. The provider span comes from otelhttp.
- `campaign/service.go:43`: the `Service.Audience` field is never read. Remove its wiring at `main.go:120` and `tests/campaign_test.go:65`.
- `sending/delivery.go:37, 52, 58`: `delivery.Snoozes` is loaded and never read.
- `sending/sender.go:267-268` and `worker.go:73-74`: `errStopped` is used only for its text, and the "pending row + stopped campaign" branch cannot be observed because `StopCampaign` cancels all pending rows in the same transaction as the move. Keep it as a one-line defensive case or drop it.
- `scc-client/src/theme.ts:5-6, 33-38`: `s()`, `vs()` and `fluid` have no callers.
- `campaign/service.go:192-199`: `fixable` filters nothing. Inline it or name it `sentences`.
- `campaign/service.go:223`: `Check(m)` is computed twice.
- `campaign/text.go:114`: the `fits` return, if B3's enforcement is not adopted.

## 4. Readability issues

**Comments that lie or are stale.**
- `sending/list.go:16`, `api/sending.go:28` and `DeliveryList.vue:3` say "newest (change) first". The order is `id DESC`, so the first page is the last-queued rows, still pending while live.
- `sending/delivery.go:194-195`: "logged by the caller's metrics only". Nothing logs it.
- `dossier/dossier.go:18`: a `TraceURL` comment sits above `PlanStep`.
- `tests/campaign_test.go:33`: "sent long, accepted at approval" contradicts the revised D28.
- `main.go:1` and `api/routes.go:45` still describe only "briefs, clarification, audience".
- `observe/observe.go:54-56` describes `logged`, not `Requests`.
- `scc-backend/mock-providers/provider/serve.go:20`: the `Serve` doc sits on `config()`.
- `sending/worker.go:138`: "the rule the marketer accepted" is not true for subject shortening.
- `campaign/text.go:10`: "the client holds no copy" of the rules, but `message.ts` and `CampaignPanel.vue` hold the placeholder regex, and `CampaignPanel.vue:128` hardcodes "ş→s, ı→i, ç→c" and "D28" in user-facing copy.

**Names.**
- `worker.finish(…, s Status, …)` sits next to `w.s` (the Sender) in `worker.go:123-125`.
- `sent := time.Now()` at `worker.go:95` is the start time.
- `delivery.Campaign` holds a status; call it `CampaignStatus`.
- The table package is aliased `t`, which collides with test convention, and `dl, c, a, m, x` are used throughout.
- `campaign.ErrStaleVersion` is returned for "campaign already approved" (`store.go:84`). The message tells the user to reload, which will not help.

**Long lines.** `sender.go:58-60, 96-99, 151, 178, 189`, `store.go:139-140`, `list.go:75-78`, and `DeliveryList.vue:54-57`.

**Imports.** Standard library, third-party and own packages are interleaved in `sender.go:16-40`, `worker.go:3-20`, `campaign/service.go:3-26` and `main.go:5-34`. goimports grouping fixes it.

**Clocks.** `finishTx` writes the injected clock (`delivery.go:82`) while `snooze` and `StopCampaign` write `pg.NOW()` (`delivery.go:114`, `sender.go:242`). `updated_at` has two sources.

## 5. Keep

- The never-twice chain: `UNIQUE(campaign, contact, channel)`, delivery id as idempotency key, `finishTx` + `JobCompleteTx` in one transaction, the no-op on a final row, and unique-by-args jobs. Each layer has a test (`sending_test.go:232-300`).
- Approval, recipient freeze and enqueue in one transaction through `OnApproved`, with the rollback test.
- `campaign.Moves` as the single lifecycle table, with `TestCampaignMovesFollowTheTable`.
- The `Work` doc block listing every ending, and `Outcome` as a closed sum type.
- `pace()` with its measured reason, and the rate asserted at the provider rather than at the sender.
- Fail-closed consent (an unknown contact is skipped), and the separate `crm_sender` role with column grants.
- Warning ids that embed the counts (`changed:%d`, `shortened:%d`), so an approval is bound to the numbers the marketer saw.
- `Spec` served to the editor, with the fold table shared through the API.
- The deterministic mock: faults hashed from key and attempt, `/stats` as the test oracle.
- `observe.Op` with required attributes, `LogHandler`, and trace ids stored with plans, approvals and attempts.
- `theme.ts` typed `Record<status, Tone>`: a new status fails to compile until it is given a tone.
- TanStack Query as the only server-state cache.