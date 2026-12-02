-- Channel permissions of ONE brand. Only the consent service writes here (single responsibility);
-- campaign and delivery code read it, and delivery re-checks it at send time.
CREATE TABLE consents (
  customer_id INTEGER NOT NULL,         -- customers.id in the same brand's customer data
  channel     TEXT NOT NULL CHECK (channel IN ('sms','email')),
  status      TEXT NOT NULL CHECK (status IN ('granted','denied')),
  updated_at  TEXT NOT NULL,
  PRIMARY KEY (customer_id, channel)
);
CREATE INDEX consents_channel_status ON consents(channel, status);
