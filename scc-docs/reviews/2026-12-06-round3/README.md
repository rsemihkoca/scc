# Round 3 status (campaign, sending, observability, client; Fable 5.2)

Report: `fable-5.2.md` (unchanged). Brief: `brief.md`.

| # | Finding | Status |
|---|---|---|
| B1 | A delivery could stay pending for good when our DB/CRM was down | ✅ our-side failures wait (snooze) without spending an attempt; a starting sender and Resume give every pending delivery its job back; test `TestLostJobsComeBackWhenTheSenderStarts` |
| B2 | € ^ { } [ ] ~ \| \ take two septets: a 160-character SMS could be two | ✅ `Spec.Size` counts them (server, editor counter via `counts_twice`, mock provider); test |
| B3 | A name outside the fold table failed the delivery | ✅ `SMSName`: fold, drop other accents (NFD), leave out other scripts; test. `fits` return removed |
| B4 | Raw phone/email written into `deliveries.detail` | ✅ the reason only, no address |
| B5 | Pause/resume/stop not atomic with the queue | ✅ `QueuePauseTx`/`QueueResumeTx` in the same transaction; `move` deleted |
| B6 | Approve page stuck on "Counting…" after approval | ✅ approved = not draft |
| B7 | Review reads the brief's latest plan | ⏳ unverified; a ready brief gets no newer plan today |
| B8 | One SQL parameter per recipient (65,535 limit) | ✅ `briefdb.AnyID` (`= ANY($1)`), name search up to 50,000 |
| B9 | One giant trace per campaign | ✅ each delivery its own trace, linked to the approval (`observe.StartLinked`) |
| B10 | Two approvals at once: the loser got 409 | ✅ answered as done when the same version won |
| B11 | Shutdown does not wait for draining | ⏳ |
| B12 | Smaller items | partly: `addQueue` retries after a failed add; attempt row written even if the job's context ended; unused ops removed. Rest ⏳ |
| §2–4 | Proposals, deletions, readability | ⏳ next round of cleanup |
