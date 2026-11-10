# Idempotency processing leases

Protected HTTP requests acquire a short-lived processing reservation through the provider-neutral `cache.IdempotencyStore` contract. While the operation runs, the service periodically renews the reservation at one third of its configured TTL. Renewal is conditional on the current owner and processing state; a stale owner cannot renew a replacement reservation or a completed response.

The Valkey implementation uses optimistic transactions to ensure the ownership check and expiration update are atomic. Completion and release also check ownership. Completed successful responses retain the existing replay policy.

## Guarantees and failure boundaries

Renewal reduces the chance that a long-running request loses its lease under normal cache operation. It **does not guarantee exactly-once execution**. A prolonged cache outage, a paused process, cancellation, a crashed worker, or expiration between heartbeats may still allow another claimant to execute while the original operation has side effects in progress. Cancellation does not guarantee that downstream business operations stop. No cache lease can atomically commit a SQLite mutation and its response record.

Critical mutations require domain-level uniqueness or transactional idempotency recorded with the business write. Do not treat lease renewal as a substitute for a database constraint or transactional fencing. A crashed process cannot renew; retry after expiration is expected. Clients should only rely on replay while the completed response remains retained in cache.

## Verification

Run the API unit suite and real-Valkey integration suite. Exercise slow operations, overlapping requests, stale owners, cache outages, cancellation, and crash/retry boundaries before treating this mitigation as production-ready.
