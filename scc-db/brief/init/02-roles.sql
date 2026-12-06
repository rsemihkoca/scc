-- The brief service connects as an application role, not as the database owner: it can read and
-- write rows, never change the schema. Local development credentials (compose network only).
-- The tables themselves come from scc-db/brief/schema.sql, applied by Atlas (D35); every table the
-- owner creates later gets the same grants automatically.
CREATE ROLE brief_app LOGIN PASSWORD 'brief-app-local-dev';
GRANT USAGE ON SCHEMA public TO brief_app;
ALTER DEFAULT PRIVILEGES FOR ROLE brief IN SCHEMA public GRANT SELECT, INSERT, UPDATE ON TABLES TO brief_app;
ALTER DEFAULT PRIVILEGES FOR ROLE brief IN SCHEMA public GRANT USAGE ON SEQUENCES TO brief_app;
