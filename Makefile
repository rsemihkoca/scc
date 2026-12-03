# Everything is scripted (GitOps). The Anthropic key is decrypted by sops on the owner's Mac
# (age key in ~/.config/sops/age) straight into docker compose's environment; never written to a file.
SECRETS := scc-infra/coolify-sops/production/scc/secrets.env
TEST_DB := postgres://brief:brief-local-dev@brief-db:5432/postgres?sslmode=disable

.PHONY: dev dev-nokey down reset-data logs test crm-data

dev: ## start everything with hot reload; UI at http://localhost:5173
	sops exec-env $(SECRETS) 'docker compose up -d --build'

dev-nokey: ## same, without the LLM key
	docker compose up -d --build

down:
	docker compose down

reset-data: ## delete the databases; they load their init SQL again on the next start
	docker compose down -v

logs:
	docker compose logs -f --tail 50

crm-data: ## regenerate the CRM data SQL from scc-seed/loreal/tenant.json (then: make reset-data dev)
	cd scc-seed && go run . -tenant loreal/tenant.json -out ../scc-db/crm/init/02-data.sql.gz

test: ## backend tests against a real PostgreSQL, then a typed build of the client
	docker compose up -d --wait brief-db
	docker compose run --rm --no-deps -e TEST_DATABASE_URL=$(TEST_DB) -e SCC_DB_DIR=/scc-db brief-service go test ./...
	cd scc-client && bun run build
