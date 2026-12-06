-- The brief service connects as an application role, not as the database owner: it can read and
-- write rows, never change the schema. Local development credentials (compose network only).
CREATE ROLE brief_app LOGIN PASSWORD 'brief-app-local-dev';
GRANT USAGE ON SCHEMA public TO brief_app;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA public TO brief_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO brief_app;
-- Tables the owner creates later (River's queue tables, migrated at startup by the owner role):
-- the app works their rows, River's maintenance deletes finished jobs.
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO brief_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT, UPDATE ON SEQUENCES TO brief_app;
