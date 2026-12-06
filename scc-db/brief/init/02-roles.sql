-- The brief service connects as an application role, not as the database owner: it can read and
-- write rows, never change the schema. Local development credentials (compose network only).
CREATE ROLE brief_app LOGIN PASSWORD 'brief-app-local-dev';
GRANT USAGE ON SCHEMA public TO brief_app;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA public TO brief_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO brief_app;
