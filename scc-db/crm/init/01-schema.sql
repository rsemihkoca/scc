-- CRM: the tenant's contacts, what they did, and what they allow. Owned by the CRM (the data
-- platform); the brief service only reads it (03-roles.sql).
-- Runs once, when the database volume is empty (postgres image: docker-entrypoint-initdb.d).

CREATE SCHEMA crm;

-- The company using the platform (one per database).
CREATE TABLE crm.tenant (
  id       text PRIMARY KEY,   -- 'loreal'
  name     text NOT NULL,
  sector   text NOT NULL,
  currency text NOT NULL       -- ISO 4217
);

-- People the tenant can reach.
CREATE TABLE crm.contacts (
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
CREATE INDEX contacts_city ON crm.contacts (city);

-- What contacts did.
CREATE TABLE crm.events (
  id           bigserial PRIMARY KEY,
  contact_id   bigint NOT NULL REFERENCES crm.contacts (id),
  type         text NOT NULL CHECK (type IN ('page_view', 'cart_add', 'purchase')),
  occurred_at  timestamptz NOT NULL,
  category     text,
  product      text,
  amount_minor bigint,              -- minor units of the tenant's currency
  CHECK (type = 'page_view' OR (amount_minor IS NOT NULL AND category IS NOT NULL))
);
CREATE INDEX events_type_time ON crm.events (type, occurred_at);
CREATE INDEX events_contact_type_time ON crm.events (contact_id, type, occurred_at);

-- Channel permissions. Nothing is sent on a channel without 'granted'.
CREATE TABLE crm.consents (
  contact_id bigint NOT NULL REFERENCES crm.contacts (id),
  channel    text NOT NULL CHECK (channel IN ('sms', 'email')),
  status     text NOT NULL CHECK (status IN ('granted', 'denied')),
  updated_at timestamptz NOT NULL,
  PRIMARY KEY (contact_id, channel)
);

-- When this data set was generated and when it was loaded ("as of" for every count).
CREATE TABLE crm.snapshot (
  generated_at timestamptz NOT NULL,
  loaded_at    timestamptz NOT NULL
);

-- Who has a usable address on each channel, without the address: the audience counts "who it
-- reaches" as the send will (an E.164 phone; an e-mail with a dotted domain), and the reader role,
-- which never sees phones or e-mails, gets only ids (the view runs with its owner's rights).
CREATE OR REPLACE VIEW crm.reachable AS
  SELECT id AS contact_id, 'sms'::text AS channel FROM crm.contacts WHERE phone ~ '^\+[1-9][0-9]{7,14}$'
  UNION ALL
  SELECT id, 'email' FROM crm.contacts WHERE email ~ '^[^@[:space:]<>()",;:]+@[^@[:space:]<>()",;:]+\.[^@[:space:]<>()",;:.]+$';
