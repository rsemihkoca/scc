-- Runs once, when the database volume is empty (postgres image: docker-entrypoint-initdb.d).
-- Who owns what. The owner role "scc" (POSTGRES_USER) is the data platform: it owns the
-- customer and consent schemas, and the seed writes them as scc.
-- The brief service connects as "brief": it can only READ customer data and consents, and it
-- owns its own schema. The database is never published outside docker compose; these are
-- local development credentials, not secrets.

CREATE ROLE brief LOGIN PASSWORD 'brief-local-dev';

CREATE SCHEMA customer;
CREATE SCHEMA consent;
CREATE SCHEMA brief AUTHORIZATION brief;

GRANT USAGE ON SCHEMA customer, consent TO brief;
-- Tables the seed creates later are readable by brief, and only readable.
ALTER DEFAULT PRIVILEGES IN SCHEMA customer GRANT SELECT ON TABLES TO brief;
ALTER DEFAULT PRIVILEGES IN SCHEMA consent  GRANT SELECT ON TABLES TO brief;
