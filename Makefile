# Common commands. CI runs the same steps (see .github/workflows/ci.yml).
# Integration tests need a throwaway Postgres; TEST_DB is wiped by the tests.
TEST_DB ?= postgres://test:test@localhost:5433/kaikio_test?sslmode=disable

.PHONY: help up down logs test-db test test-unit lint fmt sqlc web-dev e2e

help: ## List commands
	@grep -E '^[a-z0-9-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

up: ## Build and start the whole stack in Docker (db, api, frontend, tunnel)
	docker compose up -d --build

down: ## Stop the stack
	docker compose down

logs: ## Follow API logs
	docker compose logs -f app

test-db: ## Start a throwaway Postgres on :5433 for integration tests
	docker run -d --rm --name kaikio-test-db -e POSTGRES_USER=test -e POSTGRES_PASSWORD=test \
		-e POSTGRES_DB=kaikio_test -p 5433:5432 postgres:16-alpine

test: ## Go unit + integration tests (needs `make test-db`) and frontend build
	cd backend && KAIKIO_TEST_DATABASE_URL='$(TEST_DB)' go test -count=1 ./...
	cd frontend/web && npm run build

test-unit: ## Go unit tests only, no database
	cd backend && go test ./...

lint: ## gofmt, go vet, golangci-lint, oxlint, TypeScript typecheck
	cd backend && test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	cd backend && go vet ./...
	cd backend && golangci-lint run ./...
	cd frontend/web && npm run lint && npm run typecheck

fmt: ## Format Go code
	cd backend && gofmt -w .

sqlc: ## Generate Go code from backend/internal/store/postgres/queries (sqlc v1.31.1)
	cd backend && sqlc generate

web-dev: ## Frontend dev server on :5173 (proxies /api to :8080)
	cd frontend/web && npm run dev

e2e: ## Playwright smoke test; needs the API on :8080 and `vite preview` on :4173
	cd e2e && npm ci && npx playwright test
