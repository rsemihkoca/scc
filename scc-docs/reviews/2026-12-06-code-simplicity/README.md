# Round 2 status (code simplicity, Fable 5.2)

| # | Proposal | Status |
|---|---|---|
| 1 | TanStack Vue Query, typed ApiError | ✅ `7693bed` |
| 2 | One planner port (`Model.Complete(Call)`), Scripted → plannertest | ✅ |
| 3 | Outcome/Choice registries drive decoding and the OpenAPI oneOf | ✅ |
| 4 | Lifecycle as one event table, applied by the store | ✅ |
| 5 | DSL unions in one table each (decode, Encode, LLM schema) | ✅ snapshots unchanged; −297/+252 lines |
| 6 | planning split (service / attempt / audit), failure causes + one message table, pipeline.Env | ✅ (one generic retry loop: not done, the two loops check different things) |
| 7 | Huma: spend limit only on AI operations, health/readiness in OpenAPI | ✅ |
| 8 | Store scans by column name; budget in its own package | ✅ (sqlc: with the campaign tables) |
| 9 | Reading schema ordered, status first (plan-v6, eval 29/29) | ✅ |
| 10 | One test-database package (testdb), eval on errgroup | ✅ (testcontainers: no) |
| — | Deletions (RunRule, schemaChecks, Stage() ×14), lying comments, one CRM timeout source | ✅ |
| — | Interrupted attempts: a startup sweeper (server fact, not the browser's clock) | ✅ |
| — | Kept on purpose: the pipeline's Chain of Responsibility (the owner asked for it); `?? []` on old stored plans written before funnels/conditions existed | — |
| — | Timeouts overview (owner: "not the first priority") | ⏳ DISCUSSION |
