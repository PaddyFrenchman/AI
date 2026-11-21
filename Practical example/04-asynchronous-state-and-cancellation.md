# 04 — Asynchronous state, idempotency and cancellation

[Practical example](README.md) | [Previous](03-tools-and-mcp.md) | [Next](05-monitoring-and-failure-detection.md)

## Objective

Teach the AI to reason about incomplete, delayed and duplicated observations without allowing its interpretation to corrupt authoritative state.

## Consistency and strong idempotency lab

Persist transfer GUID, event ID, consumer identity, incident ID, investigation run/attempt ID and recovery action ID as separate identities. A logical operation can have multiple transport attempts and several stage events.

Enforce transfer uniqueness and normalized-payload matching in PostgreSQL. The same GUID/payload returns the existing authorized operation; a changed payload conflicts. Commit consumer inbox records with their SQL effects and advance Kafka offsets afterward. Do not infer cross-topic ordering.

Exercise crashes before SQL commit, after SQL commit but before Kafka offset commit, and after publication acknowledgment but before the Published marker. Verify balanced entries and at most one economic posting despite transport redelivery. For the AI workflow, persist completed reads/findings and reconcile actions with receipts before replay.

Have the assistant explain each gap using snapshots and receipts. When the journal query fails, it must say posting is unverified rather than recommend another transfer.

## Out-of-order operational updates

Store event time and ingestion time separately. Use SQL revision/state to resolve facts, not message arrival order. Deduplicate observations; maintain a bounded reordering window for telemetry correlation. Late evidence may revise a hypothesis but cannot rewrite a terminal bank outcome. Open a new incident generation when a resolved condition recurs.

Return snapshot revision and checked-at time in incident updates. Before an action, reload authoritative state. Label inconsistencies and incomplete evidence; never infer a universal event order from local sequence numbers.

## Cancellation: three different operations

| Request | Required meaning |
|---|---|
| Cancel an HTTP/model request | Stop cooperative work; upstream charges/effects may remain uncertain |
| Cancel an AI investigation | Persist cancellation intent, stop new dispatches, retain evidence and reconcile any in-flight action |
| Cancel a bank transfer | A proposed new banking operation with explicit transaction rules; not implied by cancelling a browser request |

### Proposed bank-transfer cancellation extension

The current banking specification has no Cancelled lifecycle. Design a migration, versioned API/event contract and state table before implementing this extension. Persist an authenticated cancellation request with its own idempotency key, payload fingerprint and audit receipt. “Cancellation requested” is distinct from “Cancelled”.

In the proposed design, cancellation may win only before posting commits and before a terminal rejection, using the same request/lifecycle row-lock protocol as ledger posting. Cancel and post serialize on that lock. When cancellation commits first, persist Cancelled and its audit/outbox/inbox updates atomically; all validator, ledger, rejection and publisher handlers must recognize that terminal outcome. Stale queued events become acknowledged no-ops and cannot post.

If posting wins, return the authoritative Completed outcome and “too late to cancel”. A correction requires a separate authorized reversing transfer/journal; never delete posted entries. If a terminal rejection wins, report Rejected without inventing a cancellation. Define authorization rechecks and legal transitions for every decision, including Rejection pending.

A timeout after the cancel transaction leaves the caller uncertain. Retry the same cancellation operation and reconcile its receipt; do not treat a missing response as a failed cancellation. Never claim exactly-once delivery; prove the single economic effect with constraints and transactions.

## Required races and failure evidence

Use controlled barriers and real PostgreSQL integration tests for duplicate submit, changed-payload submit, duplicate cancellation, cancel-before-post, post-before-cancel, simultaneous cancel/post, rejection-before-cancel, stale validated event after cancellation, process restart and permission revocation. Cancellation of a waiting AI workflow must invalidate pending approval and block new dispatch; an action already accepted requires receipt reconciliation.

**Deliver:** original and extended state tables, migration/contract plan, transaction ownership, deterministic race tests, real database results and evidence-based AI explanations. Keep proposed rules clearly separate from the bank's current implementation.
