# Provider-neutral logger abstraction

Issue: (design task) — `feat: introduce provider-neutral logger abstraction`.

## Specs

- **S1** — `internal/platform/logger` exposes the logger contract: `Logger`
  with `Debug`, `Info`, `Warn`, `Error`, `Fatal`, `Write` (io.Writer) and
  `Flush`, plus `Level`, `Fields` and `Entry`. Callers never import a
  concrete backend (issue Scope, acceptance 1).
- **S2** — Provider failures are reported through the backend; a cancelled or
  expired context returns an error matching `ctx.Err()` where the backend
  surfaces one. The terminal and memory backends never fail (acceptance 2).
- **S3** — The terminal implementation lives in `internal/platform/logger/terminal`
  and writes human-readable, colorized lines to an `io.Writer` (Gin's
  `DefaultWriter` by default) — the local development delivery
  (acceptance 3).
- **S4** — The Sentry implementation lives in `internal/platform/logger/sentry`,
  the only package that imports `github.com/getsentry/sentry-go`. It
  initializes the SDK in `New` from a DSN, so a missing DSN fails startup
  instead of silently dropping events (acceptance 3).
- **S5** — An in-memory `Logger` in `internal/platform/logger/memory` records
  entries so tests assert on what a caller logged without a terminal or
  network (acceptance 4).
- **S6** — The composition root selects the backend with `LOG_ADAPTER`
  (`terminal`, the default, or `sentry`, which requires `SENTRY_DSN`);
  anything else stops startup (acceptance 5).
- **S7** — Unit tests cover levels, fields, context, io.Writer, flush and
  concurrent use for the terminal and memory backends, and DSN validation for
  Sentry (acceptance 6).
- **S8** — `api/README.md` documents the contract and `api/AGENTS.md` lists the
  new platform package.

## Tasks

| ID  | S#     | Path                                              | Commit  |
| --- | ------ | ------------------------------------------------- | ------- |
| T1  | S1-S2  | `api/internal/platform/logger/logger.go` + test    | pending |
| T2  | S3, S5, S7 | `api/internal/platform/logger/terminal/`, `memory/` + tests | pending |
| T3  | S4     | `api/internal/platform/logger/sentry/` + test      | pending |
| T4  | S6, S8 | `api/function.go`, `api/internal/platform/config/config.go`, docs | pending |

## Log

- **L1** — Original request (Spanish): "usando odd y tdd crea una abstraccion
  para el logger, en local usar el loger del terminal de gin en prod de usara
  sentry". Route: inline.
- **L2** — Scope: contract plus terminal, memory and Sentry adapters, config
  selection, tests and docs. The existing zerolog request logging stays
  unchanged; the new abstraction is additive.
- **L3** — Verification: `make format`, `make lint`, `make test`.
