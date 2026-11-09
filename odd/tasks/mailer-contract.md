# Provider-neutral mailer contract

Issue: [#43](https://github.com/ailuracollective/sports/issues/43) —
`feat: introduce provider-neutral mailer contract`.

## Specs

- **S1** — `internal/platform/mail` exposes the transport contract:
  `Transport.Send(ctx, Message) (Result, error)` plus `Address`, `Message`
  (`To`, `Cc`, `Bcc`, `Subject`, optional `Text`/`HTML`), `Attachment` and
  `Result`. Callers send provider-neutral messages and never import an SMTP
  client (issue Scope, acceptance 1).
- **S2** — `ValidateMessage` rejects malformed messages with
  `ErrInvalidMessage` before a provider is contacted: missing sender, no
  recipients, invalid or non-bare addresses, control characters in headers and
  names (header injection), missing body, and the size limits. One deterministic
  error, no partial sends (acceptance 2).
- **S3** — Provider failures are classified: `ErrUnavailable` for transient
  failures a retry may fix, `ErrRejected` for permanent refusals such as an
  unknown recipient or rejected credentials. A cancelled or expired context
  returns an error matching `ctx.Err()`; it is neither unavailable nor rejected
  (acceptance 2 and 3).
- **S4** — A nil error means the provider accepted the message for delivery.
  Neither the contract nor `Result` claims inbox delivery; bounces are a
  separate concern (acceptance 4).
- **S5** — The SMTP implementation lives in `internal/platform/mail/smtp`, the
  only package that imports `github.com/wneessen/go-mail`. It validates its
  configuration in `New`, so a typo fails startup instead of falling back.
  Transport and dispatch/queue stay separate: a `Transport` performs one send
  attempt and there is no queue, retry or template layer (issue Scope).
- **S6** — The auth slice builds the password-reset message in its adapter and
  sends it through the `mail.Transport` the composition root injects.
  `PasswordResetNotifier` is unchanged. The root selects the delivery with
  `MAIL_ADAPTER`: the default `logger` adapter logs each message instead of
  sending it — the development delivery keeps local development
  self-contained and keeps tokens out of production logs — and `smtp`
  delivers over SMTP, requiring `SMTP_HOST`.
- **S7** — Unit tests cover validation, delivery (plain text, HTML alternative,
  attachment), temporary and permanent provider failures, context cancellation,
  a stalled server, and concurrent use (acceptance 3).
- **S8** — `api/README.md` documents the contract and `api/AGENTS.md` lists the
  new platform package.

## Tasks

| ID  | S#     | Path                                              | Commit  |
| --- | ------ | ------------------------------------------------- | ------- |
| T1  | S1-S4  | `api/internal/platform/mail/mail.go` + test        | bec7510 |
| T2  | S5, S7 | `api/internal/platform/mail/smtp/` + test          | 711a6a1 |
| T3  | S6     | `api/internal/auth/adapter/mailer.go`, `api/internal/auth/auth.go`, `api/function.go` | 13cf830 |
| T4  | S8     | `api/README.md`, `api/AGENTS.md`                   | 13cf830 |

## Log

- **L1** — Original request: the user asked whether the API had a mail-client
  abstraction, then pasted issue #43. Chosen scope: contract plus SMTP adapter
  plus migrating auth (option 1 of the offered plan).
- **L2** — Route: inline (trigger: none). The change is one contract, one
  adapter and one caller, with tests and docs in the same unit.
- **L3** — Verification: `make format` and `make lint` pass. `make test` passes
  for the whole module, and `go test -race ./internal/platform/mail/...
  ./internal/auth/...` passes. The SMTP adapter tests use an in-process SMTP
  server: plain text, HTML alternative, attachment, permanent and temporary
  refusals, cancellation, a stalled server, Bcc kept out of the headers, and
  eight concurrent sends.
- **L4** — RDD: every commit reported `review_due=high_risk`. With explicit
  consent, `review start` froze the 11-file, 1481-line candidate at `2e43c47`
  and the risk, resilience, readability and reliability lenses approved it with
  no findings. The issue moved to `status/ready` and the draft pull request is
  #59.
- **L5** — Review fixes on the PR candidate: `NewMailer` now validates
  `SMTP_FROM` only when a transport is set, so a malformed sender no longer
  stops an API that only logs the reset link (dev mode keeps working without a
  mail server); the adapter's display-name guard moved onto the contract as
  `mail.SafeName`, deleting the duplicate `headerSafeName`. Tests cover both:
  the invalid sender still fails with a transport, and `SafeName` drops
  injected names. Format, vet, the full Go suite and the race run pass.
- **L6** — Review follow-up: the development delivery became a real adapter.
  New `internal/platform/mail/logger` implements `mail.Transport` by logging
  each validated message (subject, recipients, body) through the process
  logger; `function.go` injects it when `SMTP_HOST` is empty instead of nil.
  The auth mailer's nil-transport special path and its `logf` hook were
  deleted, `Transport` is now required in `MailerConfig`, and `SMTP_FROM` is
  validated at startup in every mode (the `.env.example` sender is valid, so
  local development boots out of the box). Docs and S6 updated; format, vet,
  the full Go suite and the race run pass.
- **L7** — The delivery is now chosen by `MAIL_ADAPTER`: `logger` (the
  default, the development delivery) or `smtp`, which requires `SMTP_HOST`;
  anything else stops startup. `SMTP_HOST` presence no longer selects the
  adapter, so deployments pair `MAIL_ADAPTER=smtp` with their `SMTP_*`
  settings. `function_test` covers the selection, `.env.example` and the
  README document it, and S6 reflects the variable. Full Go suite passes.
- **L8** — Renamed the sender setting to `MAIL_FROM` (and the config field to
  `MailFrom`): the sender belongs to the message, not to SMTP — the logger
  adapter issues it too. This is a breaking rename of the environment
  variable; acceptable because the repository has no deployments yet. README,
  `.env.example` and config validation/messages updated; full Go suite and
  lint pass.
- **L9** — Follow-up [#44](https://github.com/ailuracollective/sports/issues/44)
  (`feat: provide SMTP and test mailer adapters`): the SMTP and logger
  adapters shipped in `#59`; the missing piece was the test adapter.
  `internal/platform/mail/memory` is an in-memory `mail.Transport` that
  records messages for assertions without a network, with `FailWith` for
  provider failures and a copied `Messages` result. The auth adapter test now
  uses it instead of its private `recordingTransport`. `smtp_test` gained the
  TLS case: a mandatory TLS policy against a plaintext server fails as
  `ErrUnavailable` and delivers nothing. README and `api/AGENTS.md` list the
  test adapter. Go suite passes. Route: inline (trigger: none).
- **L10** — Follow-up [#47](https://github.com/ailuracollective/sports/issues/47)
  (`improvement: migrate password reset to shared mailer`): the auth mailer
  became `adapter.PasswordResetNotifier`, which composes the message in the auth
  slice and calls `outbox.Dispatcher.SendNow`; `auth.Register` now receives the
  shared dispatcher the composition root builds once. Direct dispatch is
  deliberate: reset tokens expire after `PASSWORD_RESET_TTL`, so a deferred link
  could arrive dead, and the request logs an immediate failure. The development
  `logger` transport no longer logs the body (recipients, subject and body size
  only), so reset tokens and links never reach the logs; local end-to-end
  testing uses the SMTP adapter against a catcher such as Mailpit. Tests cover
  immediate dispatch, no enqueue, dispatcher failure, sender validation, unsafe
  display names, the real dispatcher composition and the body-free logger.
  Route: inline (trigger: none).
- **L11** — RDD review of L10 at `high` (risk, resilience, readability,
  reliability) approved with no blocker or critical finding
  (`review-5f8f0e4d2b09665b`); the four advisory
  findings drove this follow-up: the README still said features depend on
  `mail.Transport` while the slice now takes the dispatcher, the local catcher
  recipe omitted Mailpit's `SMTP_PORT=1025`, the `newMailTransport` comment and
  a config test still claimed the logger records the link, and the body-free
  logger test only covered a plain-text body. The docs and comment are
  corrected, the local recipe includes a runnable Mailpit command, and an
  HTML-only logger test now pins the same rule. Format, vet and the full Go
  suite pass; route: inline (trigger: none).
