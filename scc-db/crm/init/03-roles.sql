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
