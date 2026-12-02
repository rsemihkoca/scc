-- Tenant = a brand that is an Insider customer. Every row below carries tenant_id:
-- the session decides the tenant, queries always filter by it.
CREATE TABLE tenants (
  id         TEXT PRIMARY KEY,          -- slug, e.g. 'loreal'
  name       TEXT NOT NULL,
  sector     TEXT NOT NULL,
  currency   TEXT NOT NULL              -- ISO 4217, e.g. 'TRY'
);

-- Times are TEXT, RFC3339 UTC ('2026-12-02T19:53:02Z'): sortable and readable.
CREATE TABLE customers (
  id          INTEGER PRIMARY KEY,
  tenant_id   TEXT NOT NULL REFERENCES tenants(id),
  first_name  TEXT NOT NULL,
  last_name   TEXT NOT NULL,
  email       TEXT NOT NULL,
  phone       TEXT NOT NULL,            -- E.164, e.g. '+905xxxxxxxxx'
  city        TEXT NOT NULL,
  country     TEXT NOT NULL,            -- ISO 3166-1 alpha-2
  birth_date  TEXT NOT NULL,            -- 'YYYY-MM-DD'; age is derived
  gender      TEXT NOT NULL CHECK (gender IN ('female','male','unspecified')),
  signup_at   TEXT NOT NULL,
  UNIQUE (tenant_id, email)
);
CREATE INDEX customers_tenant_city ON customers(tenant_id, city);

-- Channel permission, owned and updated by the consent service. Checked again at send time.
CREATE TABLE consents (
  tenant_id   TEXT NOT NULL REFERENCES tenants(id),
  customer_id INTEGER NOT NULL REFERENCES customers(id),
  channel     TEXT NOT NULL CHECK (channel IN ('sms','email')),
  status      TEXT NOT NULL CHECK (status IN ('granted','denied')),
  updated_at  TEXT NOT NULL,
  PRIMARY KEY (customer_id, channel)
);
CREATE INDEX consents_tenant_channel ON consents(tenant_id, channel, status);

-- Behaviour. amount/category/product are set for cart_add and purchase; category may also be set on page_view.
CREATE TABLE events (
  id           INTEGER PRIMARY KEY,
  tenant_id    TEXT NOT NULL REFERENCES tenants(id),
  customer_id  INTEGER NOT NULL REFERENCES customers(id),
  type         TEXT NOT NULL CHECK (type IN ('page_view','cart_add','purchase')),
  occurred_at  TEXT NOT NULL,
  category     TEXT,
  product      TEXT,
  amount_minor INTEGER,                 -- minor units of the tenant currency (kuruş)
  CHECK (type = 'page_view' OR (amount_minor IS NOT NULL AND category IS NOT NULL))
);
CREATE INDEX events_tenant_type_time ON events(tenant_id, type, occurred_at);
CREATE INDEX events_customer_type_time ON events(customer_id, type, occurred_at);

-- One row per completed seed run.
CREATE TABLE seed_runs (
  version    TEXT PRIMARY KEY,
  anchor_at  TEXT NOT NULL,             -- the "now" event times were generated against
  created_at TEXT NOT NULL
);
