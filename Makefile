# Local work and CI use the same targets.

SHELL := /bin/bash
.DEFAULT_GOAL := help

ENV_FILE := deploy/.env
COMPOSE  := docker compose -f deploy/compose.yaml --env-file $(ENV_FILE)
REDOCLY  := docker run --rm -v $(CURDIR)/api:/spec -w /spec redocly/cli:2.97.0

-include $(ENV_FILE)
DATABASE_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@127.0.0.1:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable
FIREBASE_AUTH_PORT ?= 9099
FIREBASE_AUTH_EMULATOR_HOST ?= 127.0.0.1:$(FIREBASE_AUTH_PORT)
export DATABASE_URL FIREBASE_AUTH_EMULATOR_HOST

.PHONY: help gen gen-check lint test up down migrate migrate-status seed seed-reset dev ci-seed

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(firstword $(MAKEFILE_LIST)) | awk -F':.*## ' '{printf "  %-15s %s\n", $$1, $$2}'

$(ENV_FILE):
	cp deploy/.env.example $(ENV_FILE)

gen: ## Generate Go code from api/openapi.yaml and the SQL queries
	cd backend && go generate ./...

gen-check: gen ## Fail if generated code is not in sync with its sources
	@test -z "$$(git status --porcelain -- backend/internal/gen)" || { git status --short -- backend/internal/gen; echo "Generated code is out of date: run 'make gen' and commit the result."; exit 1; }

lint: ## Lint the OpenAPI spec and vet the Go code
	$(REDOCLY) lint openapi.yaml
	cd backend && go vet ./...

test: ## Run all backend tests (needs Docker for Postgres)
	cd backend && go test ./...

up: $(ENV_FILE) ## Start Postgres and the Firebase Auth Emulator (UI on http://127.0.0.1:4000)
	$(COMPOSE) --profile dev up -d --build --wait

down: ## Stop the local containers (keeps the database)
	$(COMPOSE) --profile dev down

migrate: up ## Apply migrations to local Postgres
	cd backend && go run ./cmd/server migrate up

migrate-status: up ## Show migration state of local Postgres
	cd backend && go run ./cmd/server migrate status

seed: migrate ## Create the missing seed accounts and data (never deletes)
	cd backend && go run ./cmd/seed

seed-reset: migrate ## Delete all emulator accounts and table rows, then seed
	cd backend && go run ./cmd/seed reset

dev: seed ## Start everything, seed, and run the server (Ctrl-C keeps the containers)
	cd backend && go run ./cmd/server

ci-seed: migrate ## Seed, then seed again and fail if the second run created anything
	cd backend && go run ./cmd/seed && go run ./cmd/seed check
