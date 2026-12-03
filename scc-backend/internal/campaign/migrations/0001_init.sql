-- Campaigns of ONE brand (this cell). Owned by the campaign context.
-- The brief is the single source of intent (SSOT): it is stored as written and never edited in place.
CREATE TABLE campaigns (
  id          INTEGER PRIMARY KEY,
  brief       TEXT NOT NULL,
  created_by  TEXT NOT NULL,            -- identity user id, set by the gateway
  created_at  TEXT NOT NULL             -- RFC3339 UTC
);
CREATE INDEX campaigns_created_at ON campaigns(created_at);
