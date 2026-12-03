-- One row per planning attempt of a campaign's audience. Never updated: a retry adds a row,
-- the newest row is the current segment. Everything needed to explain a result is kept.
CREATE TABLE segments (
  id             INTEGER PRIMARY KEY,
  campaign_id    INTEGER NOT NULL REFERENCES campaigns(id),
  reference_at   TEXT NOT NULL,          -- "now" every relative window was resolved against
  time_zone      TEXT NOT NULL,          -- the user's zone (IANA)
  model          TEXT NOT NULL,
  prompt_version TEXT NOT NULL,
  raw_output     TEXT NOT NULL,          -- the model's output as received (audit)
  rule           TEXT,                   -- validated rule (JSON DSL), NULL when planning failed
  feedback       TEXT,                   -- mapped / unmapped / assumptions / content (JSON)
  total          INTEGER,
  sms            INTEGER,
  email          INTEGER,
  error          TEXT,                   -- why there is no rule, shown to the user
  duration_ms    INTEGER NOT NULL,
  created_at     TEXT NOT NULL
);
CREATE INDEX segments_campaign ON segments(campaign_id, id);
