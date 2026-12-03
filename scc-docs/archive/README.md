# archive

Code from before the rewind (3 December). Kept for reference only: it is not built, not tested,
and not run. Pieces come back one step at a time, rewritten into the new structure.

- `scc-backend/`: the old Go backend (its own go.mod, so the main module ignores it):
  gateway + login (identity), campaigns, the JSON DSL (audience), the Claude planner.
  `internal/*_test.go.txt` are the old seed tests (they used the seed's internals).
- `scc-client/`: the old Vue client: login, sidebar, brief prompt, campaign/audience page.
