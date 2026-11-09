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

# Linter: go vet plus revive (default rules, no config file). The version is
# pinned and kept in sync with .github/workflows/ci_api.yml. The module path
# stays mgechev/revive (repo: revive-lint/revive); published paths are immutable.
REVIVE_VERSION := v1.17.1

SONAR_HOST_URL ?= http://127.0.0.1:9000
# Scanner runs from the sonarsource/sonar-scanner-cli image; SONAR_TOKEN
# must be exported in the shell. Find it under My Account > Security in SonarQube.
SCANNER_IMAGE ?= sonarsource/sonar-scanner-cli

.PHONY: dev build test test-cache lint format sonar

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
	go run github.com/mgechev/revive@$(REVIVE_VERSION) -config revive.toml ./...

format:
	gofmt -l -w .

sonar:
	@test -n "$(SONAR_TOKEN)" || { echo "SONAR_TOKEN not set (My Account > Security in SonarQube)"; exit 1; }
	go test -coverprofile=coverage.out ./...
	docker run --rm --network host -u "$(shell id -u):$(shell id -g)" \
		-e SONAR_HOST_URL=$(SONAR_HOST_URL) -e SONAR_TOKEN=$(SONAR_TOKEN) \
		-v $(CURDIR):/usr/src $(SCANNER_IMAGE)
