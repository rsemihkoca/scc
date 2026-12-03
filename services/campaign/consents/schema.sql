-- Channel permissions of ONE brand's customers. Only the consent context writes them.
CREATE TABLE IF NOT EXISTS consents (
  customer_id INTEGER NOT NULL,
  channel     TEXT NOT NULL CHECK (channel IN ('sms', 'email')),
  status      TEXT NOT NULL CHECK (status IN ('granted', 'denied')),
  updated_at  TEXT NOT NULL,
  PRIMARY KEY (customer_id, channel)
);
