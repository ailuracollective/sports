# Permissions (Laravel-style RBAC)

## Specs

- **S1** — From the request: "actualmente solo contemplan roles, faltan permisos,
  quisiera algo mas cercano a laravel permisions". The chosen scope is the full
  Spatie `laravel-permission` model (roles and permissions in the database,
  multi-role accounts, direct user permissions), a complete admin API, and
  named permissions enforced per route.
- **S2** — Data model: `permissions`, `roles`, `role_permissions`, `user_roles`
  and `user_permissions`, all with UUID ids. Names are unique, normalized to
  lowercase and limited to `a-z0-9._-`, starting with a letter.
- **S3** — Migration: create the tables, seed the `user` and `admin` roles and
  the permission catalog, grant every seeded permission to `admin`, copy each
  `users.role` into `user_roles`, then drop `users.role`.
- **S4** — Effective permissions of an account are its direct
  `user_permissions` plus the permissions of every assigned role. They are read
  from the database on every request, so a change applies without a new login.
- **S5** — `web.RequirePermission(checker, name)` runs after `web.RequireAuth`:
  403 `forbidden` when the permission is missing, 500 when the check fails and
  401 when the account behind the token no longer exists.
- **S6** — Admin API: CRUD for permissions and roles; replace an account's
  roles, its direct permissions and a role's permissions. JSON:API documents,
  `422` for unknown relationship ids, `409` for duplicate names and built-in
  role protection.
- **S7** — Every admin route declares a named permission; `/api/admin/*` is no
  longer a wildcard and Casbin route matching is removed. Self-service auth
  routes stay authentication-only.
- **S8** — `ADMIN_EMAILS` assigns the `admin` role at startup. Unknown addresses
  are logged; a missing `admin` role fails startup so an empty admin surface is
  never silent.
- **S9** — The `user` and `admin` roles are built in: they cannot be renamed or
  deleted. Their permissions can be synced like any other role.
- **S10** — Tests, OpenAPI, README, `.env.example` and the ODD log land in the
  same change.

## Tasks

- **T1** — Migration and seeds: tables, catalog, backfill, `users.role` drop.
- **T2** — Domain: `Permission`, `Role`, name normalization and validation.
- **T3** — Repository: CRUD, pivot sync, effective permissions, `HasPermission`.
- **T4** — Use cases: permissions, roles, user access, admin promotion.
- **T5** — `web.RequirePermission` and the 401/403/500 mapping.
- **T6** — Admin API for permissions and roles.
- **T7** — Admin API for account roles and direct permissions.
- **T8** — Wire the routes and remove Casbin, `web.Authorize` and `users.role`.
- **T9** — `ADMIN_EMAILS` assigns the admin role.
- **T10** — Tests: migration, domain, repository, use cases, middleware, HTTP.
- **T11** — OpenAPI, README, `.env.example`, `api/AGENTS.md`.
- **T12** — ODD log, commits and RDD assessment.

## Log

- **L1** — Original request: "actualmente solo contemplan roles, faltan permisos,
  quisiera algo mas cercano a laravel permisions". Answers to the scope
  questions: full Laravel model (recommended), complete admin API (recommended),
  named permissions per route (recommended).
- **L2** — This feature supersedes the embedded Casbin route policy from
  `odd/tasks/rbac.md`: permissions become rows, not policy file entries, and
  routes declare permission names.
- **L3** — Progress (2026-11-05): T1–T9 implemented and `go build`, `go vet`
  and `go test ./...` pass. The migration seeds the 15-permission catalog,
  grants it to `admin`, backfills `user_roles` from `users.role` and drops the
  column; Casbin, `web.Authorize` and `users.role` are gone. Every admin route
  declares `RequirePermission`. Pending: HTTP tests for the CRUD and assignment
  endpoints (T10), README/`.env.example`/`api/AGENTS.md` (T11) and commits
  (T12). Work paused because another agent's uncommitted logging refactor
  (zerolog, request IDs, `LOG_LEVEL`/`LOG_FORMAT`) shares the tree; do not
  commit until those changes are committed or separated. Snapshot of the work
  in progress: `/tmp/permissions-wip/`.
