# Local work and CI use the same targets.

SHELL := /bin/bash
.DEFAULT_GOAL := help

ENV_FILE := deploy/.env
COMPOSE  := docker compose -f deploy/compose.yaml --env-file $(ENV_FILE)
GO_TOOL  := go tool -modfile=tools/go.mod
REDOCLY  := docker run --rm -v $(CURDIR)/api:/spec -w /spec redocly/cli:2.97.0

-include $(ENV_FILE)
DATABASE_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@127.0.0.1:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable
export DATABASE_URL

.PHONY: help gen gen-check lint test db-up db-down migrate migrate-status run

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-15s %s\n", $$1, $$2}'

$(ENV_FILE):
	cp deploy/.env.example $(ENV_FILE)

gen: ## Generate Go code from api/openapi.yaml and the SQL queries
	cd backend && go generate ./... && $(GO_TOOL) sqlc generate

gen-check: gen ## Fail if generated code is not in sync with its sources
	@git diff --exit-code -- backend/internal/gen || { echo "Generated code is out of date: run 'make gen' and commit the result."; exit 1; }
	@test -z "$$(git ls-files --others --exclude-standard -- backend/internal/gen)" || { echo "Untracked generated files: run 'make gen' and commit the result."; exit 1; }

lint: ## Lint the OpenAPI spec and vet the Go code
	$(REDOCLY) lint openapi.yaml
	cd backend && go vet ./...

test: ## Run all backend tests (needs Docker for Postgres)
	cd backend && go test ./...

db-up: $(ENV_FILE) ## Start local Postgres
	$(COMPOSE) up -d --wait postgres

db-down: ## Stop local Postgres (keeps data)
	$(COMPOSE) down

migrate: db-up ## Apply migrations to local Postgres
	cd backend && go run ./cmd/server migrate up

migrate-status: db-up ## Show migration state of local Postgres
	cd backend && go run ./cmd/server migrate status

run: migrate ## Run the server against local Postgres
	cd backend && go run ./cmd/server
