FUNCTION ?= Health
PORT     ?= 8080
BIN      ?= bin/sports-api

.PHONY: dev build test lint format

dev: build
	@FUNCTION_TARGET=$(FUNCTION) PORT=$(PORT) exec $(BIN)

build:
	go build -o $(BIN) ./cmd/local

test:
	go test ./...

lint:
	go vet ./...

format:
	gofmt -l -w .
