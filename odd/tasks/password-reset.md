# Password recovery and change

## Specs

- **S1** — From the request: "nesitmaos una nueva caracteristica para recuperar,
  cambiar contraseña, con las tecnolgias instaldas desarollara las nuevas
  caractersiticas, o investiga packages que faciliten el desarollo, pero valida
  que esten vigentes y sean packages maduros". Implement password recovery and
  password change in the API.
- **S2** — Scope agreed with the user: API only. The TanStack Start app is not
  changed in this task.
- **S3** — Follow the existing auth slice conventions: domain/usecase/adapter
  layers under `internal/auth`, configuration from the environment, JSON:API
  responses, OpenAPI contract, README and tests in the same change.
- **S4** — Recovery must not reveal whether an email is registered:
  `POST /api/auth/password/forgot` validates the address format and then always
  answers `204`, whether the account exists, the mailer fails or not. Failures
  are logged server-side, never returned.
- **S5** — Reset tokens are 256 random bits, stored only as a SHA-256 hash,
  single use, expiring after `PASSWORD_RESET_TTL` (30 minutes by default). A new
  request invalidates the account's outstanding tokens.
  `POST /api/auth/password/reset` enforces the same password policy as
  registration, and an invalid, expired or reused token returns `400
  invalid_reset_token`. A weak password does not consume the token.
- **S6** — Completing a reset or a change revokes every refresh session of the
  account and invalidates access tokens issued before the change. The cutoff is
  a per-account `users.token_version` copied into the `ver` claim and checked
  while authenticating a Bearer token, so a stolen access token cannot outlive
  the change and second-precision timestamps cannot let one slip through.
- **S7** — `POST /api/auth/password/change` is protected by a Bearer token and
  requires `current_password`; a wrong value returns `400
  invalid_current_password`. The new password must pass the policy and differ
  from the current one. The session and access token used for the change are
  revoked.
- **S8** — Delivery uses `github.com/wneessen/go-mail` v0.8.1 because it is
  actively maintained, targets Go 1.25, has a single major line of
  dependencies (`x/crypto`, `x/text`) and supports SMTP auth and STARTTLS. When
  `SMTP_HOST` is empty the API logs the reset link instead of sending it, which
  keeps local development self-contained. Production sets `SMTP_*` and never
  logs tokens.
- **S9** — Rate limit password recovery per client address and per email, keep
  responses out of caches (`Cache-Control: no-store`), and document the
  endpoints, configuration and security behavior.

## Tasks

- **T1** — Config: `PASSWORD_RESET_TTL`, `WEB_URL`, `SMTP_*` and validation.
- **T2** — Dependency: add `github.com/wneessen/go-mail` v0.8.1.
- **T3** — Migration: `password_reset_tokens` table and
  `users.token_version`.
- **T4** — Domain: password policy helper, reset/current-password errors and
  `User.PasswordChangedAt`.
- **T5** — Usecase ports and Bun repositories for reset tokens, password
  updates and account-wide session revocation.
- **T6** — Adapter: SMTP mailer with a development log fallback.
- **T7** — Usecase: `RequestPasswordReset` and `ResetPassword`.
- **T8** — Adapter: forgot/reset handlers, routes and tests.
- **T9** — Usecase: `ChangePassword`; token service rejects tokens whose `ver`
  claim is older than the account's `token_version`.
- **T10** — Adapter: change-password handler, route and tests.
- **T11** — Docs: OpenAPI paths/schemas, README endpoints and configuration,
  `.env.example`.

## Log

- **L1** — Original request: "nesitmaos una nueva caracteristica para recuperar,
  cambiar contraseña, con las tecnolgias instaldas desarollara las nuevas
  caractersiticas, o investiga packages que faciliten el desarollo, pero valida
  que esten vigentes y sean packages maduros".
- **L2** — Scope confirmed with the user: API only (no web pages).
- **L3** — Research (2026-11-04): `wneessen/go-mail` v0.8.1, released
  2026-07-09, `go 1.25.0`, MIT, 1.5k stars, repository pushed 2026-11-02, only
  `golang.org/x/crypto` and `golang.org/x/text` as dependencies. Compared with
  `jordan-wright/email` (last release v4.0.0 in 2020, last push 2024) and
  `xhit/go-simple-mail` (active but smaller). Standard library `net/smtp` is
  frozen and lacks STARTTLS ergonomics and message building, so go-mail is the
  mature choice.
- **L4** — Implemented T1-T11. `gofmt`, `go vet`, `go test ./...` and
  `go test -race ./internal/auth/... ./internal/platform/web` pass. An
  initial design used `users.password_changed_at`; it was replaced by
  `users.token_version` because JWT `iat` has second precision and a token
  issued in the same second as a reset could survive. The `ver` claim removes
  that race; refresh reloads the account so renewed tokens carry the version.
- **L5** — Smoke test against the real binary (in-memory flow with a file
  SQLite DB and SMTP unset): register 201, login 200, forgot 204 for known and
  unknown emails, reset link token 43 chars, reset 204, old access 401
  `token_revoked`, old refresh 401, old password 401, new password 200, change
  204, pre-change access 401, final password 200, replayed reset token 400.
- **L6** — Commits: `5346838` (storage, config and email delivery), `a055a60`
  (forgot/reset/change endpoints and docs), `6e88ec8` (earlier JWT task plan,
  already implemented). RDD `assess` over `f8fde39..HEAD` reported
  `review_due=high_risk` (`hot_path` on the auth adapter, `process_boundary`).
  `review start` needs the negotiated contract with `--consent relay`; supplying
  consent is a human decision this harness cannot fabricate, so no review
  receipt was created.
