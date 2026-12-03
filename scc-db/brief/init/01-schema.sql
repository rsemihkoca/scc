-- Briefs: what the marketer asked for. Owned by the brief service.
-- Statuses are defined in Go (brief/brief.go), the single place for them.
CREATE TABLE briefs (
  id         bigserial PRIMARY KEY,
  text       text NOT NULL,
  status     text NOT NULL,
  created_at timestamptz NOT NULL
);
