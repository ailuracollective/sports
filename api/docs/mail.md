# Mail delivery

The API has two mail paths over one provider-neutral transport: a direct send
that happens during the request, and a durable outbox that a worker delivers
later. Features build a `mail.Message` and depend on the injected contract;
only the adapters import an SMTP client or SQL.

Password reset sends during the request through the injected `mail.Transport`,
because a reset link expires after `PASSWORD_RESET_TTL` and a deferred message
could arrive dead. No slice enqueues yet: the queued path, its store and its
worker are implemented and tested, and the worker endpoint is mounted
independently of any caller.

## Packages

```
internal/platform/mail/                 Transport contract, Message, validation, errors
internal/platform/mail/smtp/            SMTP adapter (one session per Send)
internal/platform/mail/logger/          development adapter (logs the envelope, never the body)
internal/platform/mail/memory/          in-memory adapter for tests
internal/platform/mail/outbox/          Dispatcher, Request, Job, Store contract
internal/platform/mail/outbox/sqlite/   Bun/SQLite Store adapter
internal/platform/mail/outbox/processor/ retry policy, worker and its protected endpoint
```

## Choosing a path

| | Direct (`SendNow`) | Queued (`Enqueue`) |
| --- | --- | --- |
| Runs during the request | Yes | No |
| Returns | Provider result or error | Durable `JobID` |
| Survives a restart | No | Yes, in `mail_outbox` |
| Retries | None; one attempt | Exponential backoff, bounded by `max_attempts` |
| Caller sees delivery failure | Yes | Only through the worker report and the job row |
| Fits | A message whose failure the caller must know about now | A message that may go later, or that must commit with a business write |

A direct send is one attempt; it never retries. Use it when the caller must
react to a provider failure, or when the message is only useful immediately.
Use the outbox when the request must not wait for the provider, and be explicit
that delivery is at least once, not exactly once.

A slice that only ever sends now depends on `mail.Transport` directly, as the
password reset notifier does. The dispatcher is for a call site that needs both
paths, so it does not have to know the choice at construction time.

## Direct dispatch

`Dispatcher.SendNow` invokes the transport and returns its acceptance or error:

```go
dispatcher, err := outbox.New(transport, store) // transport is a mail.Transport
if err != nil {
	return err
}

msg := mail.Message{
	From:    mail.Address{Name: "Sports", Email: "no-reply@sports.local"},
	To:      []mail.Address{{Name: "Ada", Email: "ada@example.com"}},
	Subject: "Welcome to Sports",
	Text:    "Your account is ready.",
}
if _, err := dispatcher.SendNow(ctx, msg); err != nil {
	return err
}
```

The contract applies to both paths:

- `mail.ValidateMessage` runs before any provider is contacted. A malformed
  message (missing sender, no recipient, control characters in a header, no
  body, too many recipients or oversized attachments) returns an error wrapping
  `mail.ErrInvalidMessage`; nothing is sent or stored.
- A nil error means the provider accepted the message for delivery. Neither the
  contract nor `mail.Result` confirms inbox delivery: bounces and receipts are a
  separate concern.
- `mail.ErrUnavailable` marks a transient failure a retry may fix;
  `mail.ErrRejected` marks a permanent refusal such as an unknown recipient. A
  cancelled or expired context returns an error matching `ctx.Err()` and is
  never classified as retryable.

`outbox.New` requires both a transport and an enqueuer, so a wiring mistake
stops startup instead of panicking on the first request. Reuse the process-wide
transport and store; an adapter is safe for concurrent use.

## Queued dispatch

`Dispatcher.Enqueue` validates the request and persists it, returning the job
identifier only after the insert succeeded:

```go
id, err := dispatcher.Enqueue(ctx, outbox.Request{
	Message: msg,
	Key:     "welcome:ada", // optional deduplication key
})
if err != nil {
	return err
}
```

- A rejected message or a failed insert stores nothing and returns no
  identifier, so a returned `JobID` always names a stored job.
- The key is trimmed before it is stored, is limited to 128 bytes and may not
  contain control characters. An empty key never deduplicates.
- Enqueueing the same normalized key again returns the original job identifier
  instead of storing a second job. The new request's message is not compared:
  the key must identify the content, or a later message is silently dropped in
  favor of the stored one.
- Deduplication lasts as long as the row exists, including terminal states, so
  reusing a key after a job was sent still returns that job until it is purged.
- Jobs live in the `mail_outbox` table, never in the cache, a goroutine or
  process memory, so a pending job survives a restart and is visible to every
  instance sharing the database.

A job carries a unique identifier, a lifecycle state (`pending`, `sending`,
`sent`, `failed`), retry metadata (`attempts`, `max_attempts`, `last_error`,
`next_attempt_at`) and timestamps. The store enforces every transition with a
compare-and-set, so concurrent workers cannot claim the same job.

## Transaction boundaries

When the deferred message belongs to a business write, pass the caller's
transaction to `Store.EnqueueInTx`. The enqueue and the business row then
commit or roll back together:

```go
err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
	if _, err := tx.NewInsert().Model(&member).Exec(ctx); err != nil {
		return err
	}
	_, err := store.EnqueueInTx(ctx, tx, outbox.Request{Message: welcome})
	return err
})
```

- The handle is opaque to the outbox contract; the SQLite adapter accepts a
  `bun.Tx` and returns `outbox.ErrInvalidTransaction` for anything else.
- A rollback removes the job with the business row, so a failed request leaves
  no mail to send. A commit makes both durable before the response.
- Use `Dispatcher.Enqueue` outside a transaction and `Store.EnqueueInTx` when
  the caller already owns one. The dispatcher does not expose the transaction
  form: a caller that needs it depends on `outbox.Store`, not on the dispatcher.
- The transaction comes from the same `*bun.DB` the store wraps. Enqueueing
  inside a transaction on another database is not supported.

## Wiring

The composition root builds the transport once and shares it. Today it reaches
the auth slice and the worker directly. To adopt the queued path, build the
dispatcher once at startup from that transport and the store, and inject it:

```go
store := outboxsqlite.New(db)
dispatcher, err := outbox.New(transport, store)
if err != nil {
	return err
}
```

A feature never imports `mail/smtp`, `outbox/sqlite` or go-mail. The worker is
wired separately, from the same store and transport.

## Worker invocation

`POST /internal/mail/process` runs one batch:

```bash
curl -s -X POST "$API_URL/internal/mail/process" \
  -H "Authorization: Bearer $MAIL_WORKER_TOKEN"
```

The response is a JSON:API document (`application/vnd.api+json`) whose
primary data holds the run report as attributes:

```json
{"data":{"type":"mail-worker-report","id":"last-run","attributes":{"reclaimed":0,"claimed":3,"sent":2,"retried":1,"failed":0,"errored":0}}}
```

| Count | Meaning |
| --- | --- |
| `reclaimed` | Interrupted claims returned to the queue or failed because their attempts ran out. |
| `claimed` | Jobs this invocation took, at most `MAIL_WORKER_BATCH`. |
| `sent` | Jobs the provider accepted. |
| `retried` | Jobs rescheduled for another attempt. |
| `failed` | Jobs that will not be tried again. |
| `errored` | Jobs whose outcome could not be recorded because a store operation failed after the send attempt. The job remains `sending` until lease recovery. A non-zero value answers `200`, because the run itself completed. |

The endpoint is mounted only when `MAIL_WORKER_TOKEN` is configured, so an
unset secret exposes no worker at all. The token must be at least 32 bytes and
is compared in constant time; a wrong or missing token answers `401` with a
`Bearer` challenge. The route sits outside `/api/`, so it is not part of
the public OpenAPI contract. Rotating the token requires restarting the API and
updating the scheduler job; there is no in-process reload.

There is no in-process loop: one invocation reclaims, claims and delivers one
batch. Point Cloud Scheduler (or any authenticated HTTP caller) at the endpoint;
the schedule interval is the delivery latency and the failure recovery interval.
In production, require Cloud Run authentication on the service (do not deploy
with unauthenticated access) and call it with an OIDC service account, so Cloud
Run IAM is the outer layer and the Bearer token is the inner one. The scheduler
must send the same token in the request header.

## Retry semantics

A claim moves due `pending` jobs to `sending`, increments `attempts` and returns
them. One bad message never blocks its batch: each job's outcome is recorded
individually, while a store failure aborts the whole run.

- A transient failure (`mail.ErrUnavailable`, or an unclassified provider
  error) returns the job to `pending` with `next_attempt_at` set by exponential
  backoff: `MAIL_WORKER_BACKOFF_BASE` for the first attempt, doubled per
  attempt, capped at `MAIL_WORKER_BACKOFF_MAX`, spread by `MAIL_WORKER_JITTER`.
- A permanent refusal (`mail.ErrRejected`) or an invalid message marks the job
  `failed` immediately and it is never retried. Invalid messages are
  programming errors, not outages.
- `max_attempts` is 5 by default and is set when the job is created; every
  claim consumes one attempt. After the fifth failed attempt the job becomes
  `failed`, so the attempt budget bounds both transient and unclassified
  failures.
- An interrupted claim is recoverable. Once `MAIL_WORKER_LEASE` has passed
  since the claim, the next invocation returns stale `sending` jobs to
  `pending` (recording `lease expired` as the cause) or fails them if their
  attempts ran out. Each job is claimed immediately before its send, so waiting jobs do not
  consume a lease. A provider send longer than the lease may still be reclaimed
  by another worker. The attempt number fences stale completions: only the
  active claim can mark the job sent, retried or failed. This does not prevent
  duplicate provider sends.

## Failure recovery

| Failure | Effect |
| --- | --- |
| Provider unavailable for one job | Backoff, then another attempt; the rest of the batch continues. |
| Permanent refusal for one job | Job `failed`; the batch continues. |
| Store cannot reclaim or claim | The run fails, answers `500` and changes nothing; the next scheduled invocation retries. |
| Store cannot record an outcome after a send | Counted as `errored`; the job stays `sending` until its lease expires, then may be sent again. |
| Process dies after the provider accepted, before `MarkSent` | Lease recovery requeues the job; it may be delivered a second time. |
| Process dies after the claim, before the send | Lease recovery requeues the job; it is sent once when recovered, later than planned. |
| Run context is cancelled or times out | Unfinished jobs stay `sending` and the lease recovers them; the worker does not guess the provider's outcome. |
| Worker endpoint called without the token | `401`, nothing is processed. |

## At-least-once delivery

Delivery is at least once. The job is claimed before the transport is invoked
and marked sent only after the provider accepted the message. If the process
dies in that window, the message is sent again after the lease expires.
Exactly-once delivery is not guaranteed by SMTP or by the worker, and the
enqueue deduplication key does not prevent it: deduplication prevents a second
*row*, not a second *send* of the same row. Keep message content safe to
duplicate and rely on idempotent recipients or content (for example a link that
stays valid) rather than on a single send.

## Retention

`DefaultRetention` is 30 days. `Store.Purge` deletes `sent` and `failed` jobs
whose `updated_at` is older than a cutoff; `pending` and `sending` jobs are
never purged, so a deliverable message is never lost to retention. The worker
does not purge: nothing calls `Purge` today, so an operator (or a scheduled job
added for this purpose) chooses the cutoff and the cadence.

Rows are sensitive. The rendered message, including its body, is stored as JSON
in `message`; a password reset link or another one-time secret is in that body.
`last_error` stores a bounded failure cause, which for a provider refusal can
include an address returned by the provider. Purge more often than 30 days when
the deployment does not need the history, and treat database access control and
at-rest encryption as deployment responsibilities.

## Security

- The worker logs only the job identifier, attempt and outcome: never
  recipients, subjects, bodies, attachments or provider error text. The outbox
  package takes no logger at all. The development `logger` adapter logs the
  envelope (recipients, subject and body size) and never the body; deployments
  use the SMTP adapter so a reset link never depends on log access.
- The worker endpoint is absent unless `MAIL_WORKER_TOKEN` is set, and set
  tokens shorter than 32 bytes stop startup. The comparison is constant time.
- The route is outside `/api/` and outside the OpenAPI document. Keep it
  protected at the platform layer as well: Cloud Run authentication, not only
  the shared secret.
- `last_error` and the stored body make the outbox table as sensitive as the
  secrets it carries; restrict database access and set a retention cutoff.
- The SMTP adapter holds no connection between sends and opens, authenticates,
  delivers and closes one session per attempt under a 10 second timeout.

## Configuration

The authoritative variable list with defaults is the
[Configuration](../README.md#configuration) table in the API README. For the
mail paths, the values that matter at deployment are:

| Variable | Use |
| --- | --- |
| `MAIL_ADAPTER` | `logger` (development, default) or `smtp` (delivery). |
| `SMTP_HOST`, `SMTP_PORT` | SMTP server; `SMTP_HOST` is required when `MAIL_ADAPTER=smtp`. Port defaults to 587. |
| `SMTP_USERNAME`, `SMTP_PASSWORD` | SMTP AUTH; an empty username disables auth. |
| `SMTP_TLS` | Require STARTTLS; disable only for a local catcher. |
| `MAIL_FROM` | Sender for both adapters. |
| `MAIL_WORKER_TOKEN` | Enables the worker endpoint; at least 32 bytes. |
| `MAIL_WORKER_LEASE` | How long a claim may stay `sending` before recovery; should outlast a single provider send. |
| `MAIL_WORKER_BATCH` | Jobs per invocation, 1–100. |
| `MAIL_WORKER_BACKOFF_BASE`, `MAIL_WORKER_BACKOFF_MAX`, `MAIL_WORKER_JITTER` | Retry delay, its cap and the random spread. |

Invalid values stop startup: a port outside `1-65535` when `SMTP_HOST` is set,
an invalid `MAIL_FROM` in the same case, a non-positive lease or batch, a max
backoff shorter than the base, or a jitter outside `[0, 1)`. A token shorter
than 32 bytes also stops startup because the handler refuses to mount.

A deployment that switches from the default logger adapter sets, at minimum:

```bash
MAIL_ADAPTER=smtp
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=sports
SMTP_PASSWORD=...
SMTP_TLS=true
MAIL_FROM=no-reply@example.com
MAIL_WORKER_TOKEN=<32 or more random bytes>
```

## Local development and tests

The default `logger` adapter keeps local development self-contained: each
message is validated and its envelope logged, and the body (with any reset
link) never reaches the log. To inspect real delivery, run a catcher and point
the SMTP adapter at it:

```bash
docker run --rm -p 1025:1025 -p 8025:8025 axllent/mailpit
# in api/.env
MAIL_ADAPTER=smtp
SMTP_HOST=localhost
SMTP_PORT=1025
SMTP_TLS=false
```

Messages appear at `http://localhost:8025`. To exercise the worker locally, set
`MAIL_WORKER_TOKEN` (32+ bytes) and call the endpoint with the same value; the
route is mounted at startup and processes one batch per call. The in-memory
transport in `mail/memory` records messages for tests without a provider; use
`FailWith` to simulate an outage.

`go test ./internal/platform/mail/...` covers the contract, the adapters, the
outbox, the worker and the handler. The examples in
`internal/platform/mail/outbox/example_test.go` exercise the dispatcher, the
enqueue and the transactional enqueue, and run with
`go test ./internal/platform/mail/outbox -run Example`.
