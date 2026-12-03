-- The brief service reads the CRM and never writes it: SQL-level read-only role.
-- Local development credentials; the database is never published outside docker compose.
CREATE ROLE crm_reader LOGIN PASSWORD 'crm-reader-local-dev';
GRANT USAGE ON SCHEMA crm TO crm_reader;
GRANT SELECT ON ALL TABLES IN SCHEMA crm TO crm_reader;
