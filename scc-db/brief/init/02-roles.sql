-- The brief service connects as an application role, not as the database owner: it can read and
-- write rows, never change the schema. Local development credentials (compose network only).
-- The tables themselves come from scc-db/brief/schema.sql, applied by Atlas (D35); every table the
-- owner creates later gets the same grants automatically.
CREATE ROLE brief_app LOGIN PASSWORD 'brief-app-local-dev';
GRANT USAGE ON SCHEMA public TO brief_app;
-- River's queue tables (migrated at startup by the owner role) are created the same way; the app
-- works their rows and River's maintenance deletes finished jobs, hence DELETE.
ALTER DEFAULT PRIVILEGES FOR ROLE brief IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO brief_app;
ALTER DEFAULT PRIVILEGES FOR ROLE brief IN SCHEMA public GRANT USAGE, SELECT, UPDATE ON SEQUENCES TO brief_app;
