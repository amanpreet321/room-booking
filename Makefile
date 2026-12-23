.DEFAULT_GOAL := help
GOLANGCI_VERSION := v2.16.0
SQLC_VERSION := v1.31.1
ENV = set -a; . ./.env; set +a;
BIN := $(CURDIR)/bin

.PHONY: help setup database dev test check generate migrate demo-data test-browser

# The pipeline sets TEST_DATABASE_URL. On your computer, the tests use the local database server.
ifndef TEST_DATABASE_URL
export TEST_DATABASE_URL := postgres://postgres:local@localhost:5432/postgres?sslmode=disable
test: database
endif

help: ## Show the commands
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed 's/:.*## /\t/' | expand -t 16

setup: ## Install the tools and packages
	@bun -e 'if (!Bun.semver.satisfies(Bun.version, ">=1.5.0")) { console.error(`Bun $${Bun.version} is too old. Run: bun upgrade`); process.exit(1) }'
	go mod download
	GOBIN=$(BIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)
	cd insights && uv sync --locked
	cd web && bun install --frozen-lockfile

database: ## Start the local database
	@test -f .env || cp .env.example .env
	docker compose up --detach --wait

dev: migrate ## Start the database, the API and the screens
	@trap 'kill 0' INT TERM EXIT; \
	($(ENV) go run ./cmd/roombooking serve) & \
	(cd web && bun run dev) & \
	wait

test: ## Run all tests, except the browser tests
	go test -race ./...
	cd insights && uv run --locked pytest -q
	cd web && bun test

check: ## Examine types and style
	$(BIN)/golangci-lint run ./...
	cd insights && uv run --locked ruff check . && uv run --locked ruff format --check . && uv run --locked mypy
	cd web && bun run check

generate: ## Make code from SQL
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

migrate: database ## Apply the database migrations
	@$(ENV) go run ./cmd/roombooking migrate

demo-data: migrate ## Add 3 dummy towers with 90 rooms
	@$(ENV) go run ./cmd/roombooking demo-data

test-browser: ## Run the browser tests
	@echo "No browser tests yet. Task T20 adds this."
