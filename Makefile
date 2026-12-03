# The Anthropic key is decrypted by sops on the owner's Mac (age key in ~/.config/sops/age)
# straight into docker compose's environment: it is never written to a file.
SECRETS := ../scc-infra/coolify-sops/production/scc/secrets.env

.PHONY: dev dev-nokey down logs test

dev: ## start everything with hot reload; UI at http://localhost:5173
	sops exec-env $(SECRETS) 'docker compose up -d --build'

dev-nokey: ## same, without the LLM key
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f --tail 50

test:
	go test ./tests/...
	cd web && bun run build
