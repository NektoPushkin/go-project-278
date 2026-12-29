.DEFAULT_GOAL := build

COVERAGE_MIN := 70
COVERAGE_FILE := coverage.out

MIGRATIONS_DIR := db/migrations

.PHONY: setup clean lint lint-fix build test-coverage migrate-up migrate-down

setup:
	go mod download
	go build -v ./...

clean:
	go clean ./...

lint: clean
	golangci-lint run ./...

lint-fix: clean
	golangci-lint run --fix ./...

build: lint-fix
	go build -o bin/api .

test-coverage:
	go test -race -covermode=atomic -coverprofile=$(COVERAGE_FILE) np-shortcutter/internal/handlers
	@go tool cover -func=$(COVERAGE_FILE) | awk -v min=$(COVERAGE_MIN) \
		'/^total:/ { printf "Coverage: %s\n", $$3; if ($$3 + 0 < min) { printf "FAIL: coverage %s is below %d%%\n", $$3, min; exit 1 } }'

migrate-up:
	go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migrate-down:
	go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down
