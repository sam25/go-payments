.PHONY: run build test db-up db-down migrate-up migrate-down sqlc lint

# Default DATABASE_URL for local development — matches docker-compose.yml credentials.
# Override by setting DATABASE_URL in your shell: export DATABASE_URL=...
DATABASE_URL ?= postgres://chipay:chipay@localhost:5432/chipay?sslmode=disable

## run: start the API server locally (requires a running database)
run:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/api

## build: compile the binary to bin/api
build:
	go build -o bin/api ./cmd/api

## test: run all tests with the race detector enabled
## The -race flag detects concurrent memory access bugs at runtime.
## -count=1 disables test result caching so tests always run fresh.
test:
	go test ./... -race -count=1

## db-up: start the local PostgreSQL container
db-up:
	docker compose up -d postgres

## db-down: stop and remove the local PostgreSQL container
db-down:
	docker compose down

## migrate-up: apply all pending migrations
migrate-up:
	migrate -path internal/db/migrations -database "$(DATABASE_URL)" up

## migrate-down: roll back the most recent migration
migrate-down:
	migrate -path internal/db/migrations -database "$(DATABASE_URL)" down 1

## sqlc: regenerate internal/db/sqlc from SQL files
## Run this after changing any file in internal/db/migrations/ or internal/db/queries/
sqlc:
	sqlc generate

## lint: run the linter
lint:
	golangci-lint run ./...

## help: list all available targets
help:
	@grep -E '^## ' Makefile | sed 's/## //'
