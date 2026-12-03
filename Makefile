# Dev loop. The Anthropic key is decrypted by sops on the owner's Mac (age key in ~/.config/sops/age)
# straight into docker compose's environment: it is never written to a file.
INFRA ?= ../scc-infra
SECRETS := $(INFRA)/coolify-sops/production/scc/secrets.env
DEV := docker compose -f docker-compose.dev.yml

.PHONY: dev dev-nokey down logs test

dev: ## start everything with hot reload; UI at http://localhost:5173
	sops exec-env $(SECRETS) '$(DEV) up -d --build'

dev-nokey: ## same, without the LLM key
	$(DEV) up -d --build

down:
	$(DEV) down

logs:
	$(DEV) logs -f --tail 50

test:
	cd scc-backend && go test ./...
	cd scc-client && bun run build
