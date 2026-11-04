# JWT authentication

## Specs

- **S1** — From the request: "implementa autenticacion por jwt, investiga
  golang-jwt/jwt/v5". Implement JWT authentication in the Go API with
  `github.com/golang-jwt/jwt/v5`.
- **S2** — Accounts can register with email/name/password and log in; a
  successful login returns a signed HS256 access token. Password hashes use
  bcrypt, never stored in plaintext.
- **S3** — `GET /api/auth/me` is protected by `Authorization: Bearer <token>`;
  missing, malformed, expired or tampered tokens return 401 with a JSON:API
  error document.
- **S4** — Follow the API conventions: vertical slice under `internal/auth`,
  domain/usecase/adapter layers, configuration from the environment, JSON:API
  responses, OpenAPI document, README and tests updated in the same change.
- **S5** — Apply the v5 security guidance found in the research: pin the
  accepted algorithm, require `exp`, validate `iss` and `iat`, allow a small
  clock skew, reject `alg: none` and non-HS256 tokens, and inspect errors with
  `errors.Is` (`ErrTokenExpired`, `ErrTokenMalformed`,
  `ErrTokenSignatureInvalid`).
- **S6** — Do not expose a timing oracle on login: every credential failure
  performs the same bcrypt work, and auth attempts are rate limited per account
  and client address. Login responses must not be cached.
- **S7** — Logout invalidates the presented access token server-side:
  `POST /api/auth/logout` records the token id until its expiry, protected
  requests reject revoked tokens, and expired revocations are pruned.
- **S8** — Sessions renew without re-login: login returns an opaque refresh
  token stored only as a hash, `POST /api/auth/refresh` rotates it, replaying a
  consumed token revokes the session, and logout revokes the session's refresh
  tokens.

## Tasks

- **T1** — Add `golang-jwt/jwt/v5` v5.3.1 and JWT settings to
  `internal/platform/config` (`JWT_SECRET`, `JWT_ISSUER`, `JWT_TTL`).
- **T2** — `internal/auth/domain`: `User` entity, email normalization and
  registration validation rules.
- **T3** — `internal/auth/usecase`: ports (`UserRepository`, `PasswordHasher`,
  `TokenIssuer`) and the `Register`, `Login` and `GetUser` use cases, including
  bcrypt timing equalization for unknown emails.
- **T4** — `internal/auth/adapter`: Bun user model/repository, bcrypt hasher and
  conversion helpers.
- **T5** — `internal/auth/adapter`: JWT `TokenService` (issue + authenticate).
- **T6** — `internal/auth/adapter`: JSON:API handlers for register/login/me.
- **T7** — `internal/platform/web`: `RequireAuth` Bearer middleware and subject
  context helpers.
- **T8** — `internal/auth/migrations`: `users` table migration.
- **T9** — Composition root: open the DB once, run migrations, register the auth
  slice.
- **T10** — Tests: domain, use cases, token service, handlers, middleware and
  composed router.
- **T11** — Docs: OpenAPI paths/schemas/security scheme, README configuration
  and endpoints, `.env.example`.
- **T12** — Persist revoked tokens (`revoked_tokens`), add the Logout use case
  and repository, and check revocation during authentication.
- **T13** — Expose `POST /api/auth/logout`, document it in OpenAPI/README, and
  test revocation, idempotency, expiry pruning and the 401 mapping.
- **T14** — Persist refreshable sessions (`refresh_tokens`), return an access +
  refresh pair at login, and add the rotation use case with replay detection.
- **T15** — Expose `POST /api/auth/refresh`, revoke the session on logout,
  document the flow and test rotation, replay, expiry and the HTTP contract.

## Log

- **L1** — Original request: "implementa autenticacion por jwt, investiga
  golang-jwt/jwt/v5".
- **L2** — Research: golang-jwt/jwt v5.3.1 (latest, released 2026-01-28, Go
  1.21+). v5 replaces `StandardClaims` with `RegisteredClaims`, validates
  `exp`/`nbf`/`iat` when present, and exposes parser options
  `WithValidMethods`, `WithExpirationRequired`, `WithIssuer`, `WithIssuedAt`,
  `WithLeeway` and `WithTimeFunc`. Parse errors wrap sentinel errors; use
  `errors.Is`. Official guidance recommends `WithValidMethods` to prevent
  algorithm-confusion attacks.
- **L3** — Implemented T1-T11. `make -C api format`, `make -C api lint` and
  `make -C api test` pass. An end-to-end smoke run against the real binary
  verified migration → register (201) → login (200, HS256 token) → `/me`
  (200 with token, 401 without) and wrong password (401).
- **L4** — Commits: `85bcdfd` (config, domain, use cases), `98cb168` (token
  service, Bearer middleware), `390407e` (adapters, routes, migration, docs).
  RDD `assess` reported `review_due=high_risk` (`hot_path`, auth signal) for
  both the second commit and the full range. `review start` requires a
  negotiated contract target plus `--consent relay`, which this harness cannot
  supply without fabricating consent; no review receipt was created.
- **L5** — Hardening (S6): login responses send `Cache-Control: no-store`; a
  fixed-window limiter caps attempts per client address (register/login) and
  per email (login); `NewLogin` now returns an error instead of leaving an
  empty timing-equalizer hash. Tests assert exactly one bcrypt check per
  credential failure (stored hash for known emails, dummy for unknown/empty)
  and race-safe limiter counters. `make -C api format/lint/test` and
  `go test -race ./internal/platform/web ./internal/auth/...` pass; an
  end-to-end run confirmed 200/401 with `no-store`, 429 with `Retry-After`,
  and the per-email limit surviving forwarded-address changes.
- **L6** — Gin security guide review: the limiter already covers the guide's
  cleanup and distributed-limit caveats. Gaps found: no trusted-proxy
  configuration, so `ClientIP` followed Gin's default of trusting every
  `X-Forwarded-For`. Added validated `TRUSTED_PROXIES` and
  `SetTrustedProxies`; the list is empty by default. Smoke check: with trust
  configured, three different forwarded addresses get independent IP budgets;
  without it, the header is ignored and the third same-peer attempt is 429.
- **L7** — Logout (S7): added the `revoked_tokens` migration and repository,
  the Logout use case, revocation checks in `TokenService.Authenticate`, and
  `POST /api/auth/logout` (204). Revoked tokens are rejected with 401
  `token_revoked`; a revocation store failure maps to 500 instead of 401.
  Tests cover revocation, idempotent revoke, expiry pruning, missing `jti`,
  the 500 mapping and the HTTP flow. Smoke: register → login → me 200 → logout
  204 → me 401 `token_revoked` → new login works.
- **L8** — Refresh (S8): added `refresh_tokens` (SHA-256 hash PK, session id,
  user id, expiry, nullable revocation), session start/rotate/revoke, a `sid`
  claim on access tokens, and `POST /api/auth/refresh` (200, `no-store`).
  Replaying a rotated token revokes the session; logout revokes the session's
  refresh tokens before the access token. Tests cover rotation, reuse, expiry,
  session revocation, missing/replayed tokens and the full HTTP flow; race
  tests pass. Smoke: login → refresh rotates → old token replay 401 → current
  refresh 401 → logout → refresh 401.
