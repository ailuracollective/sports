FUNCTION   ?= Health
PORT       ?= 8080
BIN        ?= bin/sports-api
AIR        ?= air
# Local development logs are human-readable and always colored, even when the
# terminal exports NO_COLOR; override with `make dev LOG_FORMAT=json`.
LOG_FORMAT ?= console
LOG_COLOR  ?= always
# Integration tests run against a real Valkey. Start one with
# `docker compose up -d valkey`; the defaults match compose.yaml.
CACHE_TEST_ADDR     ?= 127.0.0.1:6379
CACHE_TEST_PASSWORD ?= sports-dev
CACHE_TEST_DB       ?= 15

.PHONY: dev build test test-cache lint format

dev:
	@command -v $(AIR) >/dev/null || { echo "air not found: go install github.com/air-verse/air@latest"; exit 1; }
	@FUNCTION_TARGET=$(FUNCTION) PORT=$(PORT) LOG_FORMAT=$(LOG_FORMAT) LOG_COLOR=$(LOG_COLOR) exec $(AIR) -c .air.toml

build:
	go build -o $(BIN) ./cmd/local

test:
	go test ./...

test-cache:
	@CACHE_TEST_ADDR=$(CACHE_TEST_ADDR) CACHE_TEST_PASSWORD=$(CACHE_TEST_PASSWORD) CACHE_TEST_DB=$(CACHE_TEST_DB) go test ./internal/platform/cache/... -count=1

lint:
	go vet ./...

format:
	gofmt -l -w .
