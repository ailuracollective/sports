FUNCTION   ?= Health
PORT       ?= 8080
BIN        ?= bin/sports-api
AIR        ?= air
# Local development logs are human-readable and always colored, even when the
# terminal exports NO_COLOR; override with `make dev LOG_FORMAT=json`.
LOG_FORMAT ?= console
LOG_COLOR  ?= always

.PHONY: dev build test lint format

dev:
	@command -v $(AIR) >/dev/null || { echo "air not found: go install github.com/air-verse/air@latest"; exit 1; }
	@FUNCTION_TARGET=$(FUNCTION) PORT=$(PORT) LOG_FORMAT=$(LOG_FORMAT) LOG_COLOR=$(LOG_COLOR) exec $(AIR) -c .air.toml

build:
	go build -o $(BIN) ./cmd/local

test:
	go test ./...

lint:
	go vet ./...

format:
	gofmt -l -w .
