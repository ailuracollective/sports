PORT ?= 8080

.PHONY: dev dev-web dev-api build test lint format sonar

dev:
	@$(MAKE) -j2 dev-web dev-api

dev-web:
	pnpm --filter @sports/web dev

dev-api:
	$(MAKE) -C api dev PORT=$(PORT)

build:
	@status=0; \
	pnpm --filter @sports/web build || status=1; \
	$(MAKE) -C api build || status=1; \
	exit $$status

test:
	@status=0; \
	(cd web && pnpm exec vpr test --passWithNoTests) || status=1; \
	$(MAKE) -C api test || status=1; \
	exit $$status

lint:
	@status=0; \
	(cd web && pnpm exec vp lint) || status=1; \
	$(MAKE) -C api lint || status=1; \
	exit $$status

sonar:
	$(MAKE) -C api sonar

format:
	@status=0; \
	(cd web && pnpm exec vp fmt) || status=1; \
	$(MAKE) -C api format || status=1; \
	exit $$status
