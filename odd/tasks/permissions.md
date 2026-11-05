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
  ✅ `b949eb7` (`20260107000000_add_permissions.go`).
- **T2** — Domain: `Permission`, `Role`, name normalization and validation.
  ✅ `b949eb7` (`domain/permission.go`).
- **T3** — Repository: CRUD, pivot sync, effective permissions, `HasPermission`.
  ✅ `b949eb7` (`adapter/access_repository.go`).
- **T4** — Use cases: permissions, roles, user access, admin promotion.
  ✅ `b949eb7` (`usecase/{permissions,roles,useraccess,promoteadmins}.go`).
- **T5** — `web.RequirePermission` and the 401/403/500 mapping. ✅ `b949eb7`
  (`platform/web/permission.go`).
- **T6** — Admin API for permissions and roles. ✅ `b949eb7`
  (`adapter/access_handler.go`).
- **T7** — Admin API for account roles and direct permissions. ✅ `b949eb7`.
- **T8** — Wire the routes and remove Casbin, `web.Authorize` and `users.role`.
  ✅ `b949eb7` (`auth/auth.go`).
- **T9** — `ADMIN_EMAILS` assigns the admin role. ✅ `b949eb7`.
- **T10** — Tests: migration, domain, repository, use cases, middleware, HTTP.
  ✅ `b949eb7` (`access_handler_test.go`, `permission_test.go`,
  `permissions_migration_test.go` and the use case tests).
- **T11** — OpenAPI, README, `.env.example`, `api/AGENTS.md`. ✅ `b949eb7`.
- **T12** — ODD log, commits and RDD assessment. ✅ `b949eb7` and this document.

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
  declares `RequirePermission`. Work paused while another agent's uncommitted
  logging refactor shared the tree; it was committed separately as `fe7a047`
  and verified in a detached worktree (`go test ./...` green) before this
  feature landed.
- **L4** — Completion (2026-11-05): T10–T12 done. HTTP tests cover permission
  and role CRUD, relationship sync, a live assignment that grants access
  without a new login, 403 without a permission, 422 for unknown relationship
  ids and 409 for the built-in roles. `go build ./...`, `go vet ./...` and
  `go test ./...` pass. Permissions landed in `b949eb7`; the logging refactor
  is `fe7a047`. RDD assess reported `high_risk` for both; `review start`
  requires a negotiated contract and consent, so native review remains pending.
