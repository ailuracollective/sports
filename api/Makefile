FUNCTION ?= Health
PORT     ?= 8080
BIN      ?= bin/sports-api
AIR      ?= air

.PHONY: dev build test lint format

dev:
	@command -v $(AIR) >/dev/null || { echo "air not found: go install github.com/air-verse/air@latest"; exit 1; }
	@FUNCTION_TARGET=$(FUNCTION) PORT=$(PORT) exec $(AIR) -c .air.toml

build:
	go build -o $(BIN) ./cmd/local

test:
	go test ./...

lint:
	go vet ./...

format:
	gofmt -l -w .
