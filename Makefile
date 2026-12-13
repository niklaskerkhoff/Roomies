# Go and Node run on the host, databases in Docker. See "Development" in the README.
WEB_PORT ?= 5173
BACKEND_PORT ?= 8088
DB_PORT ?= 5432
DEV_DATABASE_URL := postgres://roomies:roomies@localhost:$(DB_PORT)/roomies?sslmode=disable
# Tests create their own databases on the dev server. Set it to "" to use testcontainers instead.
TEST_DATABASE_URL ?= $(DEV_DATABASE_URL)

COMPOSE_DEV := DB_PORT=$(DB_PORT) docker compose -f compose.dev.yaml
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
# Own builder, so that the build cache can be removed without touching other projects.
BUILDER := roomies
IMAGE := roomies:latest
DEV_ENV := APP_ENV=development LISTEN_ADDR=127.0.0.1:$(BACKEND_PORT) APP_BASE_URL=http://localhost:$(WEB_PORT) \
	DATABASE_URL="$(DEV_DATABASE_URL)" SESSION_SECRET=dev-only-secret

.DEFAULT_GOAL := help
.PHONY: help need-go need-pnpm deps db dev down gen check-gen test test-go test-web e2e lint fmt audit \
	migrate-new seed vapid sprites screenshots builder build check-image docker-clean

help: ## List targets
	@grep -E '^[a-z0-9-]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{split($$1, t, ":"); printf "  %-14s %s\n", t[1], $$2}'

need-go:
	@command -v go >/dev/null || { echo "go is missing: install it from https://go.dev/dl (the exact version is fetched automatically)"; exit 1; }

need-pnpm:
	@command -v pnpm >/dev/null || { echo "pnpm is missing: run 'corepack enable' (the exact version is fetched automatically)"; exit 1; }

deps: need-pnpm ## Install the Node dependencies
	@pnpm install --frozen-lockfile --prefer-offline --reporter=append-only

db: ## Start the dev database
	@$(COMPOSE_DEV) up -d --wait db

dev: need-go deps db ## Start the dev stack with hot reload on http://localhost:5173, Ctrl+C stops it
	@trap 'kill $$(jobs -p) 2>/dev/null; wait' EXIT; trap 'exit 0' INT TERM; \
	(cd backend && exec env $(DEV_ENV) go tool air) & \
	(cd apps/web && exec env API_PROXY_TARGET=http://127.0.0.1:$(BACKEND_PORT) WEB_PORT=$(WEB_PORT) node_modules/.bin/vite --host) & \
	wait

down: ## Stop the dev database (keeps its data)
	$(COMPOSE_DEV) down

# CGO_ENABLED=0 makes sqlc use its WebAssembly parser, so no C toolchain is needed.
gen: need-go deps ## Regenerate sqlc, Go server stubs and the TS client types
	cd backend && CGO_ENABLED=0 go tool sqlc generate
	cd backend && go tool oapi-codegen -config internal/http/api/oapi-codegen.yaml ../api/openapi.yaml
	pnpm exec openapi-typescript api/openapi.yaml --default-non-nullable=false -o packages/api/src/schema.gen.ts

check-gen: gen ## Fail if generated code is not up to date
	git diff --exit-code -- backend/internal/store backend/internal/http/api packages/api/src/schema.gen.ts

test: test-go test-web ## Run all unit and integration tests

test-go: need-go $(if $(TEST_DATABASE_URL),db) ## Go tests with a real Postgres
	cd backend && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -race -tags dev ./...

test-web: deps ## Vitest
	pnpm test

lint: need-go deps ## go vet, golangci-lint, eslint, tsc
	cd backend && go vet -tags dev ./... && $(GOLANGCI_LINT) run ./...
	@cd backend && ! go list -deps ./cmd/server | grep internal/seed || { echo "the demo data must not be part of the production binary"; exit 1; }
	pnpm lint && pnpm typecheck

audit: need-go deps ## Look for known vulnerabilities in the dependencies
	cd backend && $(GOVULNCHECK) ./...
	pnpm audit --prod --audit-level=high

fmt: need-go ## Format Go code
	cd backend && gofmt -w .

migrate-new: need-go ## Create a migration: make migrate-new name=add_foo
	@test -n "$(name)" || (echo "usage: make migrate-new name=add_foo" && exit 1)
	cd backend && go tool goose -dir migrations -s create $(name) sql

seed: need-go db ## Create the demo household in the dev database
	@cd backend && $(DEV_ENV) go run -tags dev ./cmd/server seed

vapid: need-go ## Generate VAPID keys for Web Push
	@cd backend && go run ./cmd/server gen-vapid

# Needs `make dev` and `make seed`. Chromium maps localhost to the host of the container.
screenshots: deps ## Regenerate the screenshots for the install dialog from the demo household
	docker run --rm --add-host host.docker.internal:host-gateway -v "$(CURDIR)":/app -w /app -e WEB_PORT=$(WEB_PORT) \
		mcr.microsoft.com/playwright:v1.66.0-noble node tools/screenshots.mjs

sprites: ## Regenerate placeholder sprites and app icons
	node tools/sprites/generate.mjs

builder:
	@docker buildx inspect $(BUILDER) >/dev/null 2>&1 || docker buildx create --name $(BUILDER) --driver docker-container >/dev/null

build: builder ## Build the production image for this machine's architecture
	docker buildx build --builder $(BUILDER) --load -t $(IMAGE) -f docker/Dockerfile .

# Secrets must never be baked into the image.
check-image: build ## Fail if the image contains environment variables that are not expected
	@unknown=$$(docker image inspect --format '{{range .Config.Env}}{{println .}}{{end}}' $(IMAGE) | cut -d= -f1 | sed -E '/^(PATH|SSL_CERT_FILE)?$$/d'); \
	test -z "$$unknown" || { echo "unexpected variables in the image:" $$unknown; exit 1; }

# The tests run the admin commands with the binary from the image.
e2e/.bin/server: build
	@mkdir -p e2e/.bin; id=$$(docker create $(IMAGE)) && docker cp -q $$id:/server $@; docker rm $$id >/dev/null

e2e: deps build check-image e2e/.bin/server ## Playwright smoke tests against the production image
	docker compose -f compose.e2e.yaml up --exit-code-from e2e --abort-on-container-exit; \
	status=$$?; docker compose -f compose.e2e.yaml down -v; exit $$status

docker-clean: ## Remove this project's build cache and dangling images
	-docker buildx rm $(BUILDER)
	docker image prune -f --filter label=org.opencontainers.image.title=roomies
