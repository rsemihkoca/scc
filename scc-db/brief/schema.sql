-- The brief database's schema: the desired state, applied by Atlas on every start (D35). Change
-- this file; Atlas works out and applies the difference. Never write migrations by hand.
-- Briefs: what the marketer asked for. Owned by the brief service.
-- Statuses and their moves are defined in Go (brief/brief.go: Moves), the single place for them.
CREATE TABLE briefs (
  id         bigserial PRIMARY KEY,
  uid        uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(), -- the public id: links, the UI, logs and traces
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
  restated   text NOT NULL DEFAULT '', -- a clarified version rewritten by the AI as one brief (shown; the text above is what is planned)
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
  created_at     timestamptz NOT NULL,
  trace_id       text NOT NULL DEFAULT ''   -- the attempt's trace (Grafana Tempo), to follow it end to end
);
CREATE INDEX plans_brief ON plans (brief_id, id);

-- One row per planning attempt that calls the AI: the daily and monthly budget (D25) counts these.
CREATE TABLE ai_requests (
  id bigserial PRIMARY KEY,
  at timestamptz NOT NULL
);
CREATE INDEX ai_requests_at ON ai_requests (at);

-- A campaign: what one brief becomes (one per brief, D19). Statuses and their moves are in Go
-- (campaign/campaign.go). The rule is copied from the plan it was created from and never read
-- from "the latest plan" again.
CREATE TABLE campaigns (
  id              bigserial PRIMARY KEY,
  brief_id        bigint NOT NULL UNIQUE REFERENCES briefs (id),
  plan_id         bigint NOT NULL REFERENCES plans (id),
  rule            jsonb NOT NULL,
  rule_hash       text NOT NULL,
  status          text NOT NULL,
  message_version int NOT NULL DEFAULT 0,   -- the latest message version (0: none yet)
  created_at      timestamptz NOT NULL
);

-- Every version of a campaign's messages: written by the AI or edited by the marketer. Never updated.
CREATE TABLE message_versions (
  campaign_id   bigint NOT NULL REFERENCES campaigns (id),
  version       int NOT NULL,
  source        text NOT NULL CHECK (source IN ('ai', 'human')),
  sms           text NOT NULL,
  email_subject text NOT NULL,
  email_body    text NOT NULL,
  model         text NOT NULL,     -- "human" for an edit
  raw_output    text NOT NULL,     -- the model's output as received (audit); "" for an edit
  created_at    timestamptz NOT NULL,
  PRIMARY KEY (campaign_id, version)
);

-- The approval: which message version, what the marketer explicitly accepted (D22, D28), and what
-- the audience was at that moment. A row exists only once a campaign is approved (no null columns).
CREATE TABLE approvals (
  campaign_id     bigint PRIMARY KEY REFERENCES campaigns (id),
  message_version int NOT NULL,
  acknowledged    jsonb NOT NULL,   -- the warnings the marketer accepted, as shown
  sms_recipients  int NOT NULL,
  email_recipients int NOT NULL,
  approved_at     timestamptz NOT NULL,
  trace_id        text NOT NULL DEFAULT ''   -- the approval's trace; deliveries continue it
);

-- The recipients frozen at approval (D17): one row per contact and channel, never twice (D27).
-- Sending (next stage) works through these rows; consent is checked again at send time (D23).
CREATE TABLE deliveries (
  id          bigserial PRIMARY KEY,
  campaign_id bigint NOT NULL REFERENCES campaigns (id),
  contact_id  bigint NOT NULL,
  channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
  status      text NOT NULL,              -- pending | sent | failed | skipped_* | cancelled (Go: sending/delivery.go)
  created_at  timestamptz NOT NULL,
  provider_id text NOT NULL DEFAULT '',   -- the provider's message id once sent
  detail      text NOT NULL DEFAULT '',   -- why it failed or was skipped
  snoozes     int NOT NULL DEFAULT 0,     -- times the provider said "retry later" (429)
  updated_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (campaign_id, contact_id, channel)
);
CREATE INDEX deliveries_campaign_status ON deliveries (campaign_id, status);
-- The progress per channel and status (polled every second while sending).
CREATE INDEX deliveries_campaign_channel_status ON deliveries (campaign_id, channel, status);
-- The deliveries list, newest first, page by page.
CREATE INDEX deliveries_campaign_id ON deliveries (campaign_id, id);
-- What is left to send: the pending-deliveries gauge, starting and completing a campaign.
CREATE INDEX deliveries_pending ON deliveries (campaign_id) WHERE status = 'pending';

-- A start the marketer scheduled for an approved campaign (the case's bonus): River runs the start
-- job at start_at; starting by hand or cancelling removes the row (the job then does nothing).
CREATE TABLE scheduled_starts (
  campaign_id bigint PRIMARY KEY REFERENCES campaigns (id),
  start_at    timestamptz NOT NULL,
  job_id      bigint NOT NULL       -- River's job, cancelled when the schedule is
);

-- "The same message never goes to the same person twice" (the case), across campaigns: before a
-- send, its delivery claims (person, channel, message text); a second campaign with the very same
-- text for that person finds the claim and skips. Released when the send failed without reaching
-- anyone, so another campaign may deliver it.
CREATE TABLE message_claims (
  contact_id   bigint NOT NULL,
  channel      text NOT NULL,
  content_hash text NOT NULL,      -- sha256 of the channel's message text (the template, before names)
  delivery_id  bigint NOT NULL REFERENCES deliveries (id),
  PRIMARY KEY (contact_id, channel, content_hash)
);
CREATE INDEX message_claims_delivery ON message_claims (delivery_id);

-- Every call to a provider for a delivery, kept for good (River's job rows are deleted after their
-- retention): what was tried, when, and what came back. Debugging and audit read this.
CREATE TABLE delivery_attempts (
  id          bigserial PRIMARY KEY,
  delivery_id bigint NOT NULL REFERENCES deliveries (id),
  attempt     int NOT NULL,       -- River's attempt number (snoozes do not count)
  outcome     text NOT NULL,      -- accepted | throttled | rejected | provider_error (5xx: not taken) | unreachable (answer lost)
  detail      text NOT NULL,      -- the provider's id, Retry-After, refusal or error
  duration_ms int NOT NULL,
  at          timestamptz NOT NULL,
  trace_id    text NOT NULL DEFAULT ''   -- the delivery's trace (continued from the approval)
);
CREATE INDEX delivery_attempts_delivery ON delivery_attempts (delivery_id);

-- The marketer's own order of briefs: folders, which folder a brief is in (none: not in this
-- table) and briefs taken off the list. A deleted brief is kept (its plans, campaign and sends
-- account for what happened, D22); it only leaves the list.
CREATE TABLE folders (
  id         bigserial PRIMARY KEY,
  name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
  created_at timestamptz NOT NULL
);

CREATE TABLE brief_folders (
  brief_id  bigint PRIMARY KEY REFERENCES briefs (id),
  folder_id bigint NOT NULL REFERENCES folders (id) ON DELETE CASCADE
);

CREATE TABLE deleted_briefs (
  brief_id   bigint PRIMARY KEY REFERENCES briefs (id),
  deleted_at timestamptz NOT NULL
);
