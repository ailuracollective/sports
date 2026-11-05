# RBAC with Casbin

## Specs

- **S1** — From the request: the user shared
  <https://casbin.apache.org/docs/go-rbac-tutorial/> and confirmed "yes" to
  integrating it. Add role-based authorization to the Go API with Casbin.
- **S2** — Accounts have a `role` (`user` by default, `admin`), stored in
  `users.role`. Registration always creates a `user`; roles change outside the
  registration flow.
- **S3** — Casbin v3 (module `github.com/casbin/casbin/v3`) enforces a model
  with `sub, obj, act`, role links (`g`) and `keyMatch2`/`regexMatch`, loaded
  from an embedded `model.conf` and `policy.csv` (no files at runtime).
- **S4** — The model grants `user` the self-service auth routes and `admin`
  those plus `/api/admin/*`; `g, admin, user` expresses the hierarchy. The
  policy is the source of truth for route permissions.
- **S5** — `web.Authorize` runs after `web.RequireAuth`, resolves the account
  role from the database on every request (so a role change applies
  immediately) and answers 403 `forbidden` as a JSON:API error when Casbin
  denies the request.
- **S6** — `GET /api/admin/users` lists accounts; it is the first route behind
  the admin policy. Responses never include password hashes.
- **S7** — `ADMIN_EMAILS` (comma-separated) promotes existing accounts to
  `admin` at startup; entries without an account are logged, because granting
  admin on registration would let whoever registers the address first take it.
- **S8** — Roles are read live, not carried in the JWT; changing a role does
  not require re-login or bumping `token_version`.
- **S9** — Update the OpenAPI contract, README, `.env.example`, tests and the
  ODD log in the same change.

## Tasks

- **T1** — Dependency: `github.com/casbin/casbin/v3` v3.11.0. ✅ `338c977`
  (`api/go.mod`).
- **T2** — Migration: `users.role` with default `user`. ✅ `38d4586`
  (`api/internal/auth/migrations/20260105000000_add_user_roles.go`).
- **T3** — Domain and repository: role constants, `User.Role`, list accounts,
  read a role, set a role by email. ✅ `38d4586`
  (`api/internal/auth/{domain,adapter}`).
- **T4** — Authorizer: embedded model/policy and a Casbin enforcer. ✅ `338c977`
  (`api/internal/platform/authz`).
- **T5** — `web.Authorize` middleware with role resolution and JSON:API 403.
  ✅ `38d4586` (`api/internal/platform/web/authorize.go`).
- **T6** — `ListUsers` use case and `GET /api/admin/users` handler. ✅ `38d4586`
  (`api/internal/auth/{usecase,adapter}`).
- **T7** — Wire RequireAuth + Authorize on the protected and admin groups.
  ✅ `38d4586` (`api/internal/auth/auth.go`).
- **T8** — `ADMIN_EMAILS` configuration and startup promotion. ✅ `38d4586`
  (`api/internal/platform/config/config.go`, `api/internal/auth/usecase`).
- **T9** — Tests: Casbin policy, middleware, repository, handler and config.
  ✅ `338c977`, `38d4586`.
- **T10** — Docs: OpenAPI path and `role` attribute, README RBAC section.
  ✅ `38d4586` (`api/internal/docs/openapi.yaml`, `api/README.md`).

## Log

- **L1** — Original request: the Casbin Go RBAC tutorial URL; confirmed "yes"
  to integrating it, with the first protected resource being an admin-only
  account list and embedded policies.
- **L2** — Research (2026-11-04): Casbin v3.11.0, Apache release 2026-08-20,
  `github.com/casbin/casbin/v3`, `go 1.13`, ~20.4k stars, repo active. No
  official Bun adapter, so policies stay embedded; role membership lives in
  `users.role`.
- **L3** — Implementation (2026-11-05): T1–T10 landed in `338c977` (embedded
  authorizer and dependency) and `38d4586` (roles, middleware, admin listing,
  `ADMIN_EMAILS`, tests and docs). `38d4586` is intentionally over the 400-line
  slice budget: the route, its tests and the OpenAPI contract cannot be split
  without leaving `TestSpecCoversRoutes` red or the new endpoint unreachable.
- **L4** — Decisions: `web` receives roles as plain strings through
  `adapter.RoleResolver`, so the shared platform layer does not import the auth
  domain. The enforcer calls `BuildRoleLinks` explicitly because a nil adapter
  skips `LoadPolicy` and would leave `g, admin, user` inert. `ADMIN_EMAILS`
  entries are trimmed, lowercased and deduplicated, and malformed entries stop
  startup. `SetRoleByEmail` does not touch `updated_at`, so repeated startup
  promotions stay idempotent.
- **L5** — Verification (2026-11-05): `make format`, `make lint` and
  `make test` pass in `api/`. Tests cover the policy table (including admin
  inheritance and path non-prefix matching), the middleware 401 (including a
  token whose account was deleted), 403 and 500 paths,
  live role changes without re-login, the admin listing without password
  fields, migration ordering and `ADMIN_EMAILS` normalization. Runtime
  post-commit review: RDD assess reported `high_risk` for `338c977` and
  `38d4586`; the candidate is recorded for native review.
- **L6** — Incident (2026-11-05): the running API returned 500 on register and
  login. The dev database's `users` table lacked `token_version` because
  `20260104000000` was recorded as applied at 07:34 UTC, before `5346838`
  added the `ALTER` to that same file at 07:49 UTC; Bun never re-runs an
  applied migration. RBAC only made the gap visible. `20260106000000` repairs
  `token_version` (and `role`, defensively) idempotently, tests reproduce the
  legacy table, and `api/AGENTS.md` now states that applied migrations are
  immutable. Verified against the live dev DB: register 201, login 200,
  `GET /api/auth/me` 200, `GET /api/admin/users` 403 for a regular user.
