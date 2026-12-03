-- The brief service's own table. The schema "brief" belongs to the brief role (scc-infra/postgres/init.sql).
-- Statuses are defined in Go (brief.go), the single place for them.
CREATE TABLE IF NOT EXISTS brief.briefs (
  id         bigserial PRIMARY KEY,
  text       text NOT NULL,
  status     text NOT NULL,
  created_at timestamptz NOT NULL
);
