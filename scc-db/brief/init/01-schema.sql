-- Briefs: what the marketer asked for. Owned by the brief service.
-- Statuses and their moves are defined in Go (brief/brief.go: Moves), the single place for them.
CREATE TABLE briefs (
  id         bigserial PRIMARY KEY,
  text       text NOT NULL,              -- the latest version's text
  version    int NOT NULL DEFAULT 1,     -- the latest version number
  status     text NOT NULL,
  created_at timestamptz NOT NULL
);

-- Every version of a brief. Never updated: a clarification adds a version (D15).
CREATE TABLE brief_versions (
  brief_id   bigint NOT NULL REFERENCES briefs (id),
  version    int NOT NULL,
  text       text NOT NULL,
  source     text NOT NULL CHECK (source IN ('user', 'clarification', 'undo')),
  created_at timestamptz NOT NULL,
  PRIMARY KEY (brief_id, version)
);

-- Every planning attempt: what the AI was asked, what it answered, what we made of it.
CREATE TABLE plans (
  id             bigserial PRIMARY KEY,
  brief_id       bigint NOT NULL REFERENCES briefs (id),
  brief_version  int NOT NULL,
  reference_at   timestamptz NOT NULL,   -- "now" every relative window was resolved against
  status         text NOT NULL,          -- planning | ready | clarify | reject | error (Go: planning/outcome.go)
  model          text NOT NULL,
  prompt_version text NOT NULL,
  raw_output     text NOT NULL,          -- the model's output as received (audit)
  result         jsonb NOT NULL,         -- what the marketer sees: questions with counts, or audience
  duration_ms    int NOT NULL,
  created_at     timestamptz NOT NULL
);
CREATE INDEX plans_brief ON plans (brief_id, id);

-- One row per planning attempt that calls the AI: the daily and monthly budget (D25) counts these.
CREATE TABLE ai_requests (
  id bigserial PRIMARY KEY,
  at timestamptz NOT NULL
);
CREATE INDEX ai_requests_at ON ai_requests (at);
