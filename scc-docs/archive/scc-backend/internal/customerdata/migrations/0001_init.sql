-- Customer data of ONE brand. Owned by the "Insider data platform"; the campaign code only reads it.
-- One file per brand (D03): there is no tenant_id, the file is the tenant.
-- Times are TEXT, RFC3339 UTC without fractions ('2026-12-02T19:53:02Z').

CREATE TABLE brand (
  id         TEXT PRIMARY KEY,          -- slug, e.g. 'loreal'
  name       TEXT NOT NULL,
  sector     TEXT NOT NULL,
  currency   TEXT NOT NULL              -- ISO 4217
);

CREATE TABLE customers (
  id          INTEGER PRIMARY KEY,
  first_name  TEXT NOT NULL,
  last_name   TEXT NOT NULL,
  email       TEXT NOT NULL UNIQUE,     -- may be malformed on purpose (seed): provider rejects it
  phone       TEXT NOT NULL UNIQUE,     -- E.164 when valid
  language    TEXT NOT NULL,            -- ISO 639-1 preferred language, e.g. 'tr'
  country     TEXT NOT NULL,            -- ISO 3166-1 alpha-2
  city        TEXT NOT NULL,
  address     TEXT NOT NULL,            -- postal address; a household may share one
  birth_date  TEXT NOT NULL,            -- 'YYYY-MM-DD'
  gender      TEXT NOT NULL CHECK (gender IN ('female','male','unspecified')),
  signup_at   TEXT NOT NULL
);
CREATE INDEX customers_city ON customers(city);

CREATE TABLE events (
  id           INTEGER PRIMARY KEY,
  customer_id  INTEGER NOT NULL REFERENCES customers(id),
  type         TEXT NOT NULL CHECK (type IN ('page_view','cart_add','purchase')),
  occurred_at  TEXT NOT NULL,
  category     TEXT,
  product      TEXT,
  amount_minor INTEGER,                 -- minor units of the brand currency
  CHECK (type = 'page_view' OR (amount_minor IS NOT NULL AND category IS NOT NULL))
);
CREATE INDEX events_type_time ON events(type, occurred_at);
CREATE INDEX events_customer_type_time ON events(customer_id, type, occurred_at);

CREATE TABLE seed_runs (
  version    TEXT PRIMARY KEY,
  anchor_at  TEXT NOT NULL,
  created_at TEXT NOT NULL
);
