# Ruleset listing

## Specs

- **S1** — From the request: "¿dónde veo los reglamentos? creo que no existe la
  ruta". The catalog had a detail page (`/rulesets/{id}`) and a creation form
  (`/rulesets/new`) but no way to reach a ruleset without knowing its id, and
  the API exposed no collection endpoint.
- **S2** — Decision taken with the requester: implement the listing end to end
  (API collection + web index route), not a shortcut page without a data source.
- **S3** — Constraints: follow `api/AGENTS.md`, `web/AGENTS.md`, Clean
  Architecture and existing platform conventions. Do not modify applied
  migrations or add permissions: `rulesets.read` already exists and is granted
  to `admin`.

## Tasks

- **T1** — API use case and port: `ListRulesets` and `RulesetRepository.List`
  with paging and the `code`, `name` and `created_at` sorts.
- **T2** — Bun adapter: `RulesetRepository.List`, counting before paging and
  ordering by the requested sort with `created_at`, `code` and `id`
  tie-breakers.
- **T3** — HTTP: `GET /api/admin/rulesets` behind `rulesets.read`, the
  `RulesetsDocument` schema in `internal/docs/openapi.yaml` and the README
  permission row.
- **T4** — Web: `rulesets.list`, the `/rulesets` index route with its table and
  the “Reglamentos” sidebar entry.
- **T5** — Tests: repository paging and sort, use-case paging, handler
  collection and rejected sort.

## Log

- **L1** — Root-cause finding: `database.OrderBy` returned one comma-joined
  string and bun splits every `Order` argument at its first space, treating the
  remainder as the direction. `schema.Order` rejects it, logs
  "unsupported sort direction" and emits no direction, so every list in the API
  silently lost its tie-breakers (and pagination could repeat or skip rows on
  equal sort values). `OrderBy` now returns one expression per argument and the
  eleven call sites spread it into `Order(...)`; the discipline, modality,
  user, permission, role, version and transition lists are fixed with it.
- **L2** — The index route is `/rulesets/`; the existing breadcrumb already
  mapped the prefix to “Reglamentos”, so only the route and the sidebar entry
  were missing.
- **L3** — Verification: `go vet ./...`, `revive -config revive.toml ./...`,
  `go test ./...` (864 tests), `vp lint` and `vpr test` passed. The dev API
  answers `401` on `GET /api/admin/rulesets` (route mounted, token required) and
  the web dev server serves `/rulesets` with the regenerated route tree.
