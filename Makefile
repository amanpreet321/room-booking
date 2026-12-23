.DEFAULT_GOAL := help
GOLANGCI_VERSION := v2.16.0
BIN := $(CURDIR)/bin

.PHONY: help setup dev test check generate migrate test-browser

help: ## Show the commands
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed 's/:.*## /\t/' | expand -t 16

setup: ## Install the tools and packages
	go mod download
	GOBIN=$(BIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)
	cd insights && uv sync --locked
	cd web && bun install --frozen-lockfile

dev: ## Start the database, the API and the screens
	@test -f .env || cp .env.example .env
	docker compose up --detach --wait
	@trap 'kill 0' INT TERM EXIT; \
	(set -a; . ./.env; set +a; go run ./cmd/roombooking serve) & \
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

generate: ## Make code from SQL and OpenAPI
	@echo "Nothing to generate yet. Tasks T01 and T04 add this."

migrate: ## Apply the database migrations
	@echo "No migrations yet. Task T01 adds this."

test-browser: ## Run the browser tests
	@echo "No browser tests yet. Task T20 adds this."
