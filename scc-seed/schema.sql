-- Customer data of the brand. Owned by the data platform; the seed stands in for it.
-- Schemas and roles come from scc-infra/postgres/init.sql; the brief service can only read these tables.

CREATE TABLE IF NOT EXISTS customer.brand (
  id       text PRIMARY KEY,   -- 'loreal'
  name     text NOT NULL,
  sector   text NOT NULL,
  currency text NOT NULL       -- ISO 4217
);

CREATE TABLE IF NOT EXISTS customer.customers (
  id         bigint PRIMARY KEY,
  first_name text NOT NULL,
  last_name  text NOT NULL,
  email      text NOT NULL UNIQUE,  -- may be malformed on purpose
  phone      text NOT NULL UNIQUE,  -- E.164 when valid
  language   text NOT NULL,         -- ISO 639-1
  country    text NOT NULL,         -- ISO 3166-1 alpha-2
  city       text NOT NULL,
  address    text NOT NULL,
  birth_date date NOT NULL,
  gender     text NOT NULL CHECK (gender IN ('female', 'male', 'unspecified')),
  signup_at  timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS customers_city ON customer.customers (city);

CREATE TABLE IF NOT EXISTS customer.events (
  id           bigserial PRIMARY KEY,
  customer_id  bigint NOT NULL REFERENCES customer.customers (id),
  type         text NOT NULL CHECK (type IN ('page_view', 'cart_add', 'purchase')),
  occurred_at  timestamptz NOT NULL,
  category     text,
  product      text,
  amount_minor bigint,            -- minor units of the brand currency
  CHECK (type = 'page_view' OR (amount_minor IS NOT NULL AND category IS NOT NULL))
);
CREATE INDEX IF NOT EXISTS events_type_time ON customer.events (type, occurred_at);
CREATE INDEX IF NOT EXISTS events_customer_type_time ON customer.events (customer_id, type, occurred_at);

CREATE TABLE IF NOT EXISTS customer.seed_runs (
  version    text PRIMARY KEY,
  anchor_at  timestamptz NOT NULL,
  created_at timestamptz NOT NULL
);

-- Channel permissions. Nothing is sent on a channel without 'granted'.

CREATE TABLE IF NOT EXISTS consent.consents (
  customer_id bigint NOT NULL REFERENCES customer.customers (id),
  channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
  status      text NOT NULL CHECK (status IN ('granted', 'denied')),
  updated_at  timestamptz NOT NULL,
  PRIMARY KEY (customer_id, channel)
);
