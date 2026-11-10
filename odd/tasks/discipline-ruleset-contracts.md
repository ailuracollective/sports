# Discipline and ruleset contracts

## Specs

- **S1** — From issue #22, "docs: document discipline and ruleset contracts":
  > Document the domain model, extension boundaries, lifecycle and HTTP
  > contracts.
- **S2** — Acceptance criteria:
  > Every new endpoint and error response appears in OpenAPI.
  > Examples distinguish supported capabilities from administrator parameters.
  > Published version immutability and historical behavior are explained.
  > Documentation agrees with implemented resource types and permissions.
- **S3** — Constraints: follow `api/AGENTS.md`, Clean Architecture and existing
  platform conventions. Do not modify applied migrations or duplicate shared
  infrastructure. Non-goal: formal regulations for any league or federation.
- **S4** — References: `api/internal/docs/openapi.yaml`, `api/README.md`,
  `api/AGENTS.md`, `api/docs/discipline-boundaries.md`.

## Tasks

- **T1** — Align the decision document status and HTTP section with the
  implemented endpoints and published-version immutability.
- **T2** — Align the README permission table and module layout with the
  mounted admin routes.
- **T3** — Clarify the OpenAPI capability schemas so code-owned capabilities
  are distinguished from administrator-supplied parameters.
- **T4** — Record this task log.

## Log

- **L1** — Scope: documentation only. No code, schema, route or test changes.
- **L2** — Updated `api/docs/discipline-boundaries.md` status from "still
  design" to "implemented end to end", and documented published/superseded
  immutability in the HTTP section.
- **L3** — Updated `api/README.md`: permission rows now list the mounted
  `/api/admin` routes; module layout names the JSON:API handlers and the
  lifecycle use cases.
- **L4** — Updated `api/internal/docs/openapi.yaml`: capability values and
  capability arrays now describe which fields are code-owned and which are
  administrator input, with an example value.
- **L5** — Verification: `go test ./internal/docs/... ./` passed (17 tests).
  `make format`, `make lint` and `make test` to be run before submission.