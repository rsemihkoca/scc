# Everything is scripted (GitOps). The Anthropic key comes from .env (cp .env.example .env), which
# docker compose reads by itself; without it the service replays recorded AI answers (D18).
TEST_DB := postgres://brief:brief-local-dev@brief-db:5432/postgres?sslmode=disable

.PHONY: prod brief-gen migrate-plan dev down reset-data logs test eval crm-data dsl-gen api-types

dev: ## start everything with hot reload; UI at http://localhost:5173
	@test -f .env || echo "no .env: copy .env.example to .env and set ANTHROPIC_API_KEY to use the AI"
	docker compose up -d --build

prod: ## production images (distroless binary, nginx + built client), no hot reload; UI at http://localhost:5173
	docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build

down:
	docker compose down

reset-data: ## delete the databases; they load their init SQL again on the next start
	docker compose down -v

BRIEF_READER := postgres://brief_app:brief-app-local-dev@brief-db:5432/brief?sslmode=disable

brief-gen: ## regenerate the typed brief-database tables (brief-service/briefdb/table) from the running brief-db
	docker compose up -d --wait brief-db && docker compose run --rm brief-migrate
	docker compose run --rm --no-deps brief-service sh -c '\
	  rm -rf /tmp/jet && go run $(JET) -dsn=$(BRIEF_READER) -schema=public -ignore-tables=river_client,river_client_queue,river_job,river_leader,river_migration,river_queue -path=/tmp/jet && \
	  rm -rf briefdb/table && mkdir -p briefdb && cp -r /tmp/jet/brief/public/table briefdb/table'

migrate-plan: ## show what Atlas would change in the brief database to match scc-db/brief/schema.sql (changes nothing)
	docker compose run --rm brief-migrate schema apply --dry-run --exclude "river_*" \
	  --url "postgres://brief:brief-local-dev@brief-db:5432/brief?sslmode=disable&search_path=public" \
	  --dev-url "postgres://brief:brief-local-dev@brief-db:5432/atlas_dev?sslmode=disable&search_path=public" \
	  --to file:///schema/schema.sql

logs:
	docker compose logs -f --tail 50

crm-data: ## regenerate the CRM data SQL from scc-db/crm/seed/loreal/tenant.json (then: make reset-data dev)
	cd scc-db/crm/seed && go run . -tenant loreal/tenant.json -out ../init/02-data.sql.gz

test: ## dsl + brief-service tests against real PostgreSQL, then a typed build of the client and its unit tests (own compose project: the running stack is untouched)
	docker compose -p scc-test up -d --wait crm-db brief-db
	docker compose -p scc-test run --rm --no-deps -w /src/dsl -e TEST_CRM_URL=$(CRM_READER) brief-service go test -count=1 ./...
	docker compose -p scc-test run --rm --no-deps mock-sms-provider go test -count=1 ./...
	docker compose -p scc-test up -d --wait mock-sms-provider mock-email-provider
	docker compose -p scc-test run --rm --no-deps -e TEST_DATABASE_URL=$(TEST_DB) -e TEST_CRM_URL=$(CRM_READER) -e TEST_CRM_SENDER_URL=$(CRM_SENDER) -e TEST_SMS_PROVIDER_URL=http://mock-sms-provider:8080 -e TEST_EMAIL_PROVIDER_URL=http://mock-email-provider:8080 -e SCC_DB_DIR=/scc-db brief-service go test -count=1 ./...
	docker compose -p scc-test run --rm --no-deps client sh -c 'bun install --frozen-lockfile && bun run build && bun run test:unit' # in the container: a fresh checkout needs nothing on the host

JET := github.com/go-jet/jet/v2/cmd/jet@v2.16.1
CRM_READER := postgres://crm_reader:crm-reader-local-dev@crm-db:5432/crm?sslmode=disable
CRM_SENDER := postgres://crm_sender:crm-sender-local-dev@crm-db:5432/crm?sslmode=disable

dsl-gen: ## regenerate the typed CRM tables (scc-backend/dsl/crm) from the running crm-db
	docker compose up -d --wait crm-db
	docker compose run --rm --no-deps -w /src/dsl brief-service sh -c '\
	  rm -rf /tmp/jet && go run $(JET) -dsn=$(CRM_READER) -schema=crm -path=/tmp/jet && \
	  rm -rf crm/table && mkdir -p crm && cp -r /tmp/jet/crm/crm/table crm/table'

eval: ## prompt regression against the real model (needs the key: make dev first); writes scc-docs/journal/eval-<prompt>.md
	docker compose up -d --wait crm-db brief-db
	docker compose run --rm --no-deps -e TEST_CRM_URL=$(CRM_READER) -e TEST_DATABASE_URL=$(TEST_DB) -e SCC_DB_DIR=/scc-db brief-service go test -tags eval -count=1 -v ./tests/eval

api-types: ## regenerate the client's TypeScript types from the running brief service's OpenAPI
	docker compose exec client bunx --bun openapi-typescript@7.13.0 http://brief-service:8080/openapi.json -o src/api-types.ts
