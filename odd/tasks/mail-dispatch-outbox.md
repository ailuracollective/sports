# Hybrid mail dispatch and durable outbox

Issue: [#45](https://github.com/ailuracollective/sports/issues/45) —
`feat: add hybrid mail dispatch and durable outbox`.

## Specs

- **S1** — `internal/platform/mail/outbox` exposes a `Dispatcher` contract with
  two outcomes: `SendNow(ctx, mail.Message) (mail.Result, error)` invokes the
  transport and returns the provider's acceptance or error, and
  `Enqueue(ctx, Request) (JobID, error)` persists the message and returns a
  durable job identifier only after the write succeeds (issue Goal, acceptance
  1 and 2).
- **S2** — A deferred message is a `Job` with a unique identifier, a state
  (`pending`, `sending`, `sent`, `failed`), retry metadata (`attempts`,
  `max_attempts`, `last_error`, `next_attempt_at`) and timestamps. Jobs live in
  the SQLite database, never in the cache, a goroutine or process memory, so
  pending jobs survive restarts (issue Scope and Constraints, acceptance 3).
- **S3** — `Store.Enqueue` is atomic: a rejected message or a failed insert
  stores nothing and returns no identifier. `EnqueueInTx` joins a caller-owned
  transaction handle (Bun's `bun.Tx`) so a business write and the enqueue commit
  or roll back together; the contract keeps the handle opaque so no storage
  driver leaks to callers (issue Scope, acceptance 4).
- **S4** — Enqueueing is idempotent through an optional caller key: the same key
  returns the original job identifier instead of a second job. Claiming is
  atomic, so concurrent workers never receive the same job, and state
  transitions are compare-and-set (issue Scope, acceptance 4).
- **S5** — Lifecycle and retry edges are enforced by SQL guards, not by a
  decorative state-machine instance: a claim only takes `pending` jobs that are
  due and under `max_attempts`; `MarkSent`, `MarkRetry` and `MarkFailed` only
  accept `sending` jobs; `MarkRetry` fails a job that exhausted its attempts.
  The shared `statemachine` contract is not used because nothing would read it
  before the background processor exists, which is an explicit non-goal; the
  future processor can add a `Definition` without changing persisted state.
- **S6** — The package never logs message content: it takes no logger, and
  errors carry job identifiers and causes, not bodies or recipients. Retention
  is `DefaultRetention` (30 days) for terminal (`sent`, `failed`) jobs through
  `Store.Purge`; pending and sending jobs are never purged, so a deferred
  message is not lost while it is still deliverable. The README documents the
  policy and that stored bodies may hold one-time secrets (issue Scope,
  acceptance 5).
- **S7** — Tests cover immediate acceptance and provider failure, an identifier
  only after persistence, a rejected message storing nothing, enqueue
  idempotency under concurrency, transaction commit and rollback, restart
  durability, concurrent claims without duplicates, retry scheduling,
  exhaustion, terminal transitions and purge. The migration is registered by
  the composition root; `api/README.md` and `api/AGENTS.md` document the
  package (acceptance 1-5, S8).

## Tasks

| ID  | S#     | Path                                                                 | Commit    |
| --- | ------ | -------------------------------------------------------------------- | --------- |
| T1  | S1, S6 | `api/internal/platform/mail/outbox/outbox.go`, `dispatcher.go` + tests | `73ecdac` |
| T2  | S2-S5  | `api/internal/platform/mail/outbox/sqlite/` + migration + tests       | `9413924` |
| T3  | S7     | `api/function.go` (merged migrations), `api/function_test.go`         | `9413924` |
| T4  | S7     | `api/README.md`, `api/AGENTS.md`                                      | `9413924` |

## Log

- **L1** — Original request: the user pasted issue #45. Chosen scope: the
  platform contract, the SQLite outbox adapter and its migration, plus docs.
  No background processor and no new endpoint: password reset keeps using the
  immediate transport, and the deferred path is ready for the caller that needs
  it (the issue's non-goals).
- **L2** — Route: inline (trigger: none). The change is one cohesive platform
  unit; tests and docs ship with it.
- **L3** — Verification: `gofmt -l .` and `go vet ./...` are clean,
  `go test ./...` passes for the whole module, `go test -race
  ./internal/platform/mail/outbox/...` passes, and `make format`, `make lint`
  and `make test` pass from the repository root. The SQLite tests cover the
  migration, restart durability against a reopened pool, transaction commit
  and rollback, idempotent and concurrent enqueue, concurrent claims without
  duplicates, retry scheduling and exhaustion, and retention purge.
- **L4** — RDD: `review-22e24957875961bb` froze the 12-file, 1485-line
  candidate at `9c7c896` with risk, resilience, readability and reliability
  lenses and a 200-line correction budget. The native policy only requires
  correction for candidate-caused BLOCKER or CRITICAL findings; the review
  approved with none and was acknowledged. Three non-blocking findings were
  recorded as follow-ups:
  - **WARNING (reliability)** — a job claimed by a process that dies stays
    `sending`: `Claim` only takes `pending` jobs and the contract exposes no
    reclaim operation. Add a lease or `ReclaimStale` with the processor.
  - **SUGGESTION (resilience)** — `Purge` deletes every terminal job before the
    cutoff in one statement; batch it if a deployment's outbox grows large.
  - **SUGGESTION (readability)** — `ValidateRequest` measures the raw key
    before `NormalizeKey`; a padded key whose trimmed form fits is rejected.
    Fixed in `4e72a9a` on the contract branch: `ValidateRequest` validates the
    normalized key, so the raw form never decides.
- **L6** — Second review pass corrected two more edges: the dedupe fallback
  select no longer fails when the conflicting row was purged between the
  conflict and the read (the store retries the insert instead), and
  `errorText` now truncates `last_error` on a rune boundary.
- **L5** — The composition root merges the auth and outbox migrations with one
  helper, `allMigrations`, and a startup test asserts both sets are present, so
  a slice cannot silently stop applying its schema.

