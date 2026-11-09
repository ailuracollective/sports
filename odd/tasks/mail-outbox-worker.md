# Retry-safe mail outbox worker

Issue: [#46](https://github.com/ailuracollective/sports/issues/46) —
`feat: process queued mail with retry-safe worker`.

## Specs

- **S1** — A job claimed by a process that dies stays `sending` forever with the
  current contract. `Store.ReclaimStale(ctx, before)` returns `sending` jobs last
  updated before the lease cutoff to `pending` for another claim, and turns an
  exhausted one (attempts at `max_attempts`) into `failed` instead, so an
  interrupted delivery is recoverable without losing the message (issue Scope,
  acceptance 2).
- **S2** — `internal/platform/mail/outbox/processor` drives the durable store:
  it reclaims stale leases, claims a bounded batch and sends every job through
  the configured `mail.Transport`. It is a plain function of `(store, transport,
  clock, jitter, logger)`, never a goroutine or an in-process queue (issue Goal).
- **S3** — A transient failure (`mail.ErrUnavailable`) schedules the next attempt
  with exponential backoff capped at the configured maximum and jitter from the
  injected source; the job's `attempts` already bounds the retries at
  `max_attempts`, so an exhausted job becomes `failed` (issue Scope, acceptance
  3).
- **S4** — A permanent failure (`mail.ErrRejected`, `mail.ErrInvalidMessage`)
  marks the job `failed` on the first attempt and it is never retried. An
  unknown transport error is treated as transient and stays bounded by the
  attempt budget (issue Scope, acceptance 3).
- **S5** — The worker is invoked through `POST /internal/mail/process`, mounted
  only when `MAIL_WORKER_TOKEN` is configured (at least 32 bytes). The handler
  compares the Bearer token in constant time and answers `401` otherwise; an
  unset token leaves no route, so a deployment cannot expose an unauthenticated
  worker by accident. Cloud Run IAM is documented as the outer layer (issue
  Constraints).
- **S6** — Every job outcome is logged with the job identifier, attempt and
  outcome only. Recipients, subjects, bodies and provider error text are never
  logged; the run returns a JSON `Report` (reclaimed, claimed, sent, retried,
  failed, errored) so a scheduler invocation is observable (issue Scope,
  acceptance 5).
- **S7** — Delivery is at least once: if the provider accepts and the process
  dies before `MarkSent`, the lease recovers the job and it is sent again. The
  risk is documented and covered by a test that reproduces the duplicate
  (issue acceptance 4).
- **S8** — Tests cover lease recovery, retry scheduling with jitter, bounded
  exhaustion, permanent failure, the crash-after-acceptance duplicate, the
  protected handler and the log-safety rule. `api/README.md`,
  `api/AGENTS.md` and `.env.example` document the worker.

## Tasks

| ID  | S#    | Path                                                                 | Commit |
| --- | ----- | -------------------------------------------------------------------- | ------ |
| T1  | S1, S8 | `api/internal/platform/mail/outbox/outbox.go`, `sqlite/store.go` + tests | `8cb5b76` |
| T2  | S2-S4, S6-S8 | `api/internal/platform/mail/outbox/processor/` + tests          | `2ff253f` |
| T3  | S5, S8 | `api/internal/platform/config`, `api/function.go` + tests            | `2ff253f` |
| T4  | S8     | `api/README.md`, `api/AGENTS.md`, `api/.env.example`                 | `2ff253f` |

## Log

- **L1** — Original request: the user pasted issue #46. Chosen scope: lease
  recovery on the existing SQLite store, a processor that delivers claimed jobs,
  a token-protected invocation endpoint for Cloud Scheduler/Cloud Run, and the
  docs for the at-least-once semantics. No new dependency: the provider remains
  behind `mail.Transport` and the secure invocation uses a shared secret plus
  Cloud Run IAM.
- **L2** — Route: inline (trigger: none). One cohesive platform unit; tests and
  docs ship with the behavior.
- **L3** — Verification: `gofmt -l .` and `go vet ./...` clean, `go test ./...`
  passes, `go test -race ./internal/platform/mail/...` passes, and `make
  format`, `make lint` and `make test` pass from the repository root.
- **L4** — RDD on `8cb5b76` (140 lines, 4 lenses, 70-line correction budget):
  `review-29f792e358bce101` approved with no blocker or critical finding, then
  acknowledged. Advisory findings, all non-blocking and recorded as later work:
  the reclaim overwrites `last_error` with `lease expired` (so an exhausted
  job loses its provider cause), it reclaims in one unbounded statement, there
  is no concurrent-reclaim test, the lease is measured from the claim rather
  than a per-job heartbeat, `next_attempt_at` is set even on a failed row, and
  the `lease expired` literal is unnamed.
- **L5** — RDD on `2ff253f` (1173 lines, 4 lenses, 200-line correction budget):
  `review-d9486d6733ccbafd` approved with no blocker or critical finding, then
  acknowledged. The non-blocking findings drove the follow-up guard tests:
  `processor.New` now has a table test for every rejection branch, and the
  handler's 500 body is pinned to the generic `internal_error`. The remaining
  advisories stay as later work: the endpoint answers 200 with a non-zero
  `errored` count, the processor is validated even when the token disables the
  endpoint, token rotation is undocumented, a crash loop consumes one attempt
  per tick, the README does not define `errored`, the outcome log fields repeat,
  and direct construction defaults differ from `config.Load` for zero values.
- **L6** — Over-budget note: `2ff253f` is one work unit of 1173 authored lines,
  above the 400-line review budget, because the worker, its protected endpoint,
  the configuration and the docs are one deliverable behavior; it was reviewed
  as a single candidate with a 200-line correction budget instead of being
  split into commits whose intermediate state would not serve the feature.
- **L7** — Delivery: the three commits were cherry-picked onto `origin/main` as
  `feat/mail-outbox-worker` so the pull request carries only this feature; the
  full 1374-line range was reviewed as `review-20b4ecd3087df29d` (4 lenses,
  200-line correction budget) and approved with no blocker or critical finding.
  The issue moved from `status/needs-review` to `status/ready` so the pull
  request policy gate can resolve it.
