# Everything runs in Docker; only docker and make are needed on the host.
DEV := docker compose -f compose.dev.yaml
RUN := $(DEV) run --rm --build --quiet-build

.DEFAULT_GOAL := help
.PHONY: help dev down gen check-gen test test-go test-web e2e lint fmt migrate-new seed vapid sprites build

help: ## List targets
	@grep -E '^[a-z0-9-]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-14s %s\n", $$1, $$2}'

dev: ## Start the dev stack with hot reload on http://localhost:5173 (ARGS=-d to detach)
	$(DEV) up --build $(ARGS)

down: ## Stop the dev stack (keeps the database volume)
	$(DEV) down

gen: ## Regenerate sqlc, Go server stubs and the TS client types
	$(RUN) gen

check-gen: gen ## Fail if generated code is not up to date
	git diff --exit-code -- backend/internal/store backend/internal/http/api packages/api/src/schema.gen.ts

test: test-go test-web ## Run all unit and integration tests

test-go: ## Go tests (integration tests start Postgres via testcontainers)
	$(RUN) go-tools go test -race ./...

test-web: ## Vitest
	$(RUN) web-tools sh -c "pnpm install --frozen-lockfile && pnpm test"

e2e: ## Playwright smoke tests against the production image
	docker compose -f compose.e2e.yaml up --build --exit-code-from e2e --abort-on-container-exit; \
	status=$$?; docker compose -f compose.e2e.yaml down -v; exit $$status

lint: ## go vet, golangci-lint, eslint, tsc
	$(RUN) go-tools sh -c "go vet ./... && golangci-lint run ./..."
	$(RUN) web-tools sh -c "pnpm install --frozen-lockfile && pnpm lint && pnpm typecheck"

fmt: ## Format Go code
	$(RUN) go-tools gofmt -w .

migrate-new: ## Create a migration: make migrate-new name=add_foo
	@test -n "$(name)" || (echo "usage: make migrate-new name=add_foo" && exit 1)
	$(RUN) gen goose -dir backend/migrations -s create $(name) sql

seed: ## Create the demo household in the running dev database
	$(RUN) backend go run ./cmd/server seed

vapid: ## Generate VAPID keys for Web Push
	@$(RUN) --no-deps backend go run ./cmd/server gen-vapid

sprites: ## Regenerate placeholder sprites and app icons
	$(RUN) web-tools node tools/sprites/generate.mjs

build: ## Build the production image
	docker compose build
