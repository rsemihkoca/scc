-- The brief service reads the CRM and never writes it: SQL-level read-only role.
-- Local development credentials; the database is never published outside docker compose.
CREATE ROLE crm_reader LOGIN PASSWORD 'crm-reader-local-dev';
GRANT USAGE ON SCHEMA crm TO crm_reader;
-- Only what counting needs: no names, addresses, emails or phone numbers (personal data stays with
-- the future sender's own role).
GRANT SELECT ON crm.tenant, crm.events, crm.consents, crm.snapshot TO crm_reader;
GRANT SELECT (id, language, country, city, birth_date, gender, signup_at) ON crm.contacts TO crm_reader;
-- Enforced by the database for every session of this role, not only by the service's code.
ALTER ROLE crm_reader SET default_transaction_read_only = on;
ALTER ROLE crm_reader SET statement_timeout = '5s';

-- The campaign side reads who to message: names (for {{first_name}}) and consents, never writes.
-- Separate from crm_reader so the audience side never sees personal data.
CREATE ROLE crm_sender LOGIN PASSWORD 'crm-sender-local-dev';
GRANT USAGE ON SCHEMA crm TO crm_sender;
GRANT SELECT ON crm.consents TO crm_sender;
GRANT SELECT (id, first_name, last_name, email, phone, city, country, birth_date, signup_at) ON crm.contacts TO crm_sender;
-- the email body's variables: what a person last bought or left in the cart, how much and how often
GRANT SELECT (contact_id, type, occurred_at, category, product, amount_minor) ON crm.events TO crm_sender;
ALTER ROLE crm_sender SET default_transaction_read_only = on;
ALTER ROLE crm_sender SET statement_timeout = '5s';

-- crm.reachable (01-schema.sql): ids only, for the audience counts.
GRANT SELECT ON crm.reachable TO crm_reader;
