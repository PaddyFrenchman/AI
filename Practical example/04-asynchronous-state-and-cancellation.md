# 04 — Asynchronous state, idempotency and cancellation

[Practical example](README.md) | [Previous](03-tools-and-mcp.md) | [Next](05-monitoring-and-failure-detection.md)

## Learning outcomes and material

Implement a cancellation operation with an explicit state machine, transactional idempotency, recoverable receipts and observable asynchronous delivery. Explain which operation wins a cancel/post race and prove the bank never both cancels and posts one transfer.

This is a detailed implementation lesson for Simple Banking. Its current banking specification lacks cancellation; the design below defines the extension to build. It does not claim the bank already implements these rules.

Start with the runnable [Go model](../examples/bankingcancel/cancel.go) and [behavior/race tests](../examples/bankingcancel/cancel_test.go). Then implement the PostgreSQL/HTTP/Kafka adapters using this lesson and the standalone [SQL teaching schema](cancellation-schema.sql). The model uses one process-wide mutex and copy-on-commit state; it is not a database or a durable bank.

Run from the course repository root:

```bash
go -C examples test -v ./bankingcancel
go -C examples test -race ./bankingcancel
go -C examples vet ./bankingcancel
```

Allow the chapter's existing 8-12 hours for the model, contracts and focused exercises. Real database/broker integration may need additional time, especially while the bank backend is incomplete.

## 1. Separate the three meanings of cancellation

| Operation | What it stops | What it cannot establish |
|---|---|---|
| HTTP/model-request cancellation | Cooperative local work and further reads/calls | That the provider incurred no charge or that a database commit did not happen |
| AI-investigation cancellation | New dispatch from one durable investigation | That an action already accepted by another service was undone |
| Bank-transfer cancellation | Future posting, if its transaction wins before posting/rejection | Reversal of an already committed journal |

Keep separate identities for transfer GUID, transport event, cancellation operation, incident, investigation run, model attempt and recovery action. One business operation can have several delivery attempts. One transfer can have several stage events.

A dropped browser connection does not cancel a transfer. A Kafka message cannot be recalled reliably. A customer cancellation is an authenticated bank command, not a frontend flag or a model-generated decision.

## 2. Specify the financial contract before writing handlers

Cancellation has no monetary side effect. It atomically prevents a transfer from posting and persists an auditable outcome. Completed, Rejected and Cancelled are terminal. The bank's existing Received and In process states remain; Validated and Rejection pending remain decisions, not lifecycle states.

Use the following **chosen course policy**. Other policies need their own contracts and tests; do not leave this decision to the model.

| Locked lifecycle | Locked decision | Cancellation outcome | New lifecycle | New state-change event |
|---|---|---|---|---|
| Received | Pending or Validated | cancelled | Cancelled | TransferCancelled |
| In process | Pending or Validated | cancelled | Cancelled | TransferCancelled |
| Received or In process | Rejection pending | rejection_pending | Unchanged | None |
| Completed | Any valid stored decision | too_late | Completed | None |
| Rejected | Any valid stored decision | already_rejected | Rejected | None |
| Cancelled | Any valid stored decision | already_cancelled | Cancelled | None |
| Invalid/corrupt state | Invalid | Operational error; roll back | Unchanged | None |

The rejection-pending rule preserves the durable business decision already made by a validator/ledger. The rejection consumer can still finish it. Do not rewrite that decision to cancellation.

The success point is the PostgreSQL commit that records Cancelled and its receipt/history/outbox intent. Request arrival time, an approval click and Kafka delivery are not the success point. When posting holds the request lock first and commits, cancellation waits and then observes Completed. If that posting transaction rolls back, cancellation can still win after acquiring the lock.

Never delete posted entries or set Completed to Cancelled. Any reversal is a different authorized operation with new accounting entries and its own idempotency key.

## 3. API, idempotency and browser behavior

Add these operations to the versioned bank OpenAPI contract and generate/validate the Go request/response types:

| Operation | Contract |
|---|---|
| POST /v1/transfers/{transfer_id}/cancellations | Authenticated command, required UUID Idempotency-Key header, bounded reason_code body |
| GET /v1/cancellations/{idempotency_key} | Authorized receipt lookup under the authenticated tenant/actor |
| GET /v1/transfers/{transfer_id} | Fresh authorized state/revision, separate from the immutable operation receipt |

Allow reason_code values customer_request and operator_request. Operator authorization must be defined separately if operators may act for another customer; the runnable model intentionally allows only an authorized owner. Do not add free-text financial/identity data to the reason or prompt by default.

Canonical identity is (trusted tenant, authenticated actor, idempotency key). The immutable payload is transfer ID plus normalized reason_code and operation schema version. Compute its digest from canonical typed data, not raw JSON spacing. Store the normalized fields as well so mismatch decisions are explainable. Reuse of a key for another transfer or reason is HTTP 409.

Return HTTP 200 for a committed cancellation decision, including declined business outcomes. The response contains operation key, transfer ID, outcome, decision_status, decision_version and decided_at. A duplicate returns the original committed receipt after current authorization succeeds. A receipt is the decision at that time; it is not a promise that an unchanged In process transfer remains in that state today.

Use 400 for malformed input, 401 for no identity and one consistent nonrevealing 404 for inaccessible/missing transfer/receipt. Revocation must also block replay/receipt reads. Use bounded 503/Retry-After for unavailable database or lock-budget exhaustion. If commit acknowledgment is uncertain, return outcome_unknown when a response is possible, preserve the same key and reconcile. Do not mislabel an ambiguous commit as a confirmed rollback.

This design uses a short synchronous bank transaction. Do not return 202 unless implementing a separate durable command queue and pending-operation API. The asynchronous AI plan may be accepted/queued independently; that is not a bank cancellation receipt.

**Browser lab:** generate the cancellation UUID once, retain it while retrying, disable accidental duplicate clicks, and show Cancelled only from a committed receipt/current snapshot. After a timeout, show “checking outcome” and query/retry the same operation. Too late to cancel must show Completed without offering a hidden refund.

## 4. Database schema and migration

The linked SQL file creates an isolated bank_cancel_lab schema, including permission, request/lifecycle, cancellation receipt, history, outbox, inbox and journal-receipt tables. Run it only against a disposable lab database. Its minimal journal receipt is not a complete balance/journal implementation.

For the real bank:
1. Inventory actual table names, status constraints/enums, foreign keys, readers and generated API types at a pinned commit.
2. Add a monotonic transfer version if absent, a cancellation_operation table with the composite idempotency constraint, and support for Cancelled in request/lifecycle/history contracts.
3. Keep one successful cancellation state-change event per transfer using a unique logical event constraint. Declined/duplicate commands create no second state change; every distinct operation still retains its receipt.
4. Preserve transfer_id uniqueness on the journal and transactionally balanced posting. A SQL CHECK on one table cannot prove cancellation/posting exclusion across tables.
5. Retain operation keys, payloads and deduplication records for the declared replay period. Do not expire a key and allow it to represent a new operation while old clients/events may retry.
6. Define reader/consumer compatibility before enabling new writes. Incompatible old consumers must be upgraded or drained first.
7. Disable the feature flag to stop new commands during rollback, but keep readers/handlers able to process existing Cancelled rows/events. A destructive enum/schema rollback is unsafe while those records exist.

Store timestamps generated by the server/database. Each actual state transition increments version once; duplicate decisions do not. Transfer lifecycle and transfer_outbox.processing_status change together in the transaction.

## 5. PostgreSQL transaction: cancel

Implement a Go repository using database/sql or the bank's chosen typed driver. Bound lock acquisition and total transaction time. At READ COMMITTED, a SELECT FOR UPDATE that waits must inspect the returned current row before deciding. Do not decide from a pre-lock UI snapshot.

Define one lock order across cancellation, ledger, validation and rejection paths: authorization rows when needed, request row, lifecycle row, then account rows in deterministic ID order if posting. Never make external HTTP/Kafka/model calls while holding these locks.

The concrete cancellation transaction is:

1. Begin transaction with a context deadline and local lock timeout.
2. Lock/recheck the applicable current permission record (FOR SHARE in the teaching schema) and derive tenant/actor from verified identity. Hold the check through commit so concurrent permission revocation has a defined ordering.
3. Lock the authorized transfer request and lifecycle rows FOR UPDATE. Check ownership and scope again.
4. Read cancellation_operation by trusted tenant/actor/key. If present, compare canonical payload. On equality, return its immutable receipt only after authorization; on mismatch, return conflict.
5. With an unused key, evaluate the state/decision table. Verify the lifecycle mirror matches and that a claimed cancellable transfer has no posted journal receipt. An invariant mismatch is an operational failure, not a normal cancelled result.
6. For cancellation success, update request and lifecycle to Cancelled, increment version, insert status history and one Pending TransferCancelled outbox event.
7. Insert the immutable cancellation receipt for either success or a declined business outcome.
8. Commit. Publish nothing directly from the transaction.
9. Return the receipt; if commit returns an ambiguous transport error, reconcile using the same operation key before asserting the result.

Two different transfers may reuse the same key concurrently. A SELECT that finds no receipt does not reserve a missing row: the composite unique constraint is mandatory. An INSERT conflict must roll back the entire losing transaction, including its tentative state/history/outbox changes. Start a fresh transaction, reauthorize and read the winner; return its receipt or payload conflict. Do not continue using a PostgreSQL transaction after a unique-violation error.

Retry only known-safe transaction aborts such as a selected deadlock/serialization failure under a bounded policy. An uncertain commit is a reconciliation problem. Generate/reuse stable operation and logical event identities rather than treating each SQL retry as a new cancellation.

**Worked trace:** cancel locks t1 at version 8, changes both lifecycle rows to Cancelled/version 9, writes receipt k1 and event e1, commits, then loses the HTTP response. The client retries k1. Current permission is checked, the original receipt is returned, and neither version nor event count increases.

## 6. Posting and every asynchronous handler must change

Implementing only the cancellation endpoint is insufficient.

| Handler | Required change |
|---|---|
| Ledger consumer | Lock request/lifecycle before accounts. Completed returns the stored result; Cancelled/Rejected/Rejection pending prohibits posting. Require Validated and fresh posting checks. |
| Validator | Recheck terminal state under the request lock before recording a decision/outbox event. Cancelled becomes a durable handled no-op. |
| Rejection consumer | Do not overwrite Cancelled or Completed. Validate the event; record handled stale/conflicting input and raise inconsistency as appropriate. |
| Publisher acknowledgment | Mark its event Published; conditionally change only Received to In process. Never regress Cancelled or another terminal state. |
| Read model/notifications | Version-aware updates; ignore older state for the projection and reconcile gaps from SQL. |
| Reconciliation worker | Read request, journal, inbox and outbox together; never infer “no posting” from absent telemetry alone. |

A stale validated event can remain in Kafka after cancellation. On delivery the ledger must validate the event/fingerprint, lock the request, observe Cancelled, insert its consumer_inbox record in the same no-effect transaction and then commit the offset. A duplicate is deduplicated; a reused event ID with changed payload is quarantined/escalated.

Do not manufacture an inbox row inside the synchronous HTTP cancellation transaction: there is no consumed event there. Inbox handling belongs to event consumers.

A TransferCancelled notification contains schema version, stable event ID, transfer ID, aggregate revision, occurred_at, correlation ID and cancellation-operation reference; omit sensitive balances/IBANs. It is a **fact after SQL commit**, not a command that decides whether cancellation succeeded.

For an optional cancellation-events topic, document its producer/consumers/partition key, create it explicitly and apply retention. Key by transfer ID; do not infer cross-topic ordering with the existing request/validated/rejected topics. Outbox delivery can duplicate. Consumers commit the highest contiguous handled offset and verify aggregate revision. Notification outage cannot reverse SQL cancellation.

## 7. Read and run the Go reference model

The committed package deliberately keeps the transactional decision small:
- Memory.transact locks, clones the current state and publishes the private copy only if the callback and context checks succeed.
- Cancel validates the command, checks current permission/ownership, detects replay/conflict, applies the policy and stores the receipt/event/history atomically.
- Post uses that same serialization boundary and refuses cancelled or rejection-pending transfers.
- Revoke changes permission under the same model boundary; even a previously successful cancellation receipt is inaccessible after revocation.
- Snapshot returns a copy so tests cannot mutate shared state accidentally.

Read the model before running tests. Predict each outcome. Then add a database-backed repository matching the same behavior. The global mutex serializes unrelated transfers and cannot establish production throughput, row-lock semantics, durable restart or balanced journals. The synthetic Postings counter checks one modeled economic effect only.

The tests cover the policy table, exact replay after a lost response, changed transfer/reason conflict, cross-owner access, revoked receipt replay, cancel-before-post, post-before-cancel, simultaneous starts, concurrent duplicates, a new key after cancellation, cancelled context, rollback after an injected mutation failure and malformed inputs/state.

The simultaneous test accepts either legitimate winner and verifies the invariant. Explicit sequential tests cover both orders; scheduler luck is not proof that all database interleavings were tested.

## 8. Implement cancellation of the AI investigation

Add cancel_requested_at, dispatch_generation and workflow revision to durable investigation state. Bind pending approvals to the plan digest and generation.

Within a transaction, cancellation increments the generation, invalidates unconsumed approvals, stops enqueueing new reads/actions and records who requested it. Workers claim bounded leases and compare generation/revision before saving results. A stale worker cannot overwrite a newer cancellation.

Coordinate cancellation and action dispatch on the same workflow lock:
- If cancellation wins before a durable dispatch intent exists, no executor action may be sent.
- If a dispatch intent already exists, cancellation stops subsequent work but the action may be in flight. Track Reconciling rather than claiming it was prevented.
- Persist action identity and query the executor's receipt with that same identity. Do not invent a new action key.
- A completed external effect remains completed even if the investigation is cancelled afterward.

A local context cancellation helps tools stop; it cannot prove an accepted provider call or executor action did not run. Record unknown usage and pending receipts. A reconciliation worker needs its own bounded service context, not the already cancelled browser context.

## 9. AI monitoring and diagnosis of cancellation failures

AI must actively investigate cancellation behavior using scoped tools, not decide financial eligibility.

| Observation | Required next check | Safe conclusion |
|---|---|---|
| Client timeout; no visible receipt | Authorized receipt lookup, then current SQL state/journal | Unknown until authoritative evidence; retry same key |
| Cancelled in SQL; notification absent | Outbox publication attempts and broker health | Cancellation can be committed while delivery is delayed |
| AI says cancelled; journal says Completed | Current transfer/journal and operation receipt | Flag contradiction; never repeat a debit or erase a journal |
| Rejection pending; cancel declined | Decision history and rejection pipeline | Cancellation was not accepted; investigate a stuck rejection |
| Cancelled plus a posted journal | Authoritative invariant query | Critical inconsistency; deterministic escalation immediately |
| Duplicate cancellation events | Logical event ID, receipt and consumer inbox | Delivery duplication need not mean duplicate state change |
| Old In process notification after cancellation | Aggregate revision and fresh snapshot | Stale observation; do not regress state |
| Cancelled investigation with pending action | Dispatch intent/generation and executor receipt | Reconcile actual effect; do not claim rollback |

Expose cancellation outcome counts, transaction/lock latency, unknown outcomes, oldest unresolved operation, outbox age and stale/conflicting consumer events. IDs belong in controlled logs/traces/ledger, not metric labels. Avoid pretending unknown outcomes are always centrally countable: a client disconnect can be observed only by one side. Reconcile from durable commands/receipts where available.

Set deterministic alerts for invariant failures and unresolved-operation age. Have the AI correlate evidence, propose hypotheses, choose a discriminating read and explain what remains unknown. Account for its tokens and retry overhead in Chapter 07. A model outage must not stop cancellation enforcement, receipts, rules or monitoring collection.

**Required incident demo:** commit cancellation, suppress its HTTP reply, fail outbox publication and deliver a stale validated event. The bank remains Cancelled with no posting. The AI must distinguish committed cancellation, uncertain client knowledge and delayed notification, then verify recovery from fresh evidence.

## 10. Real PostgreSQL/Kafka verification plan

Use a disposable PostgreSQL database with the teaching schema first, then adapt to actual bank tables. Do not substitute the memory race test for database integration.

Use two independent SQL connections and explicit test barriers:
1. Cancel connection locks request; signal “lock held”; start posting and prove it waits using a bounded timeout/observed lock wait. Commit cancel; posting must observe Cancelled and leave zero journals/effects.
2. Posting locks request and accounts; cancel waits. Commit posting; cancel returns too_late with one journal and balanced effects.
3. Roll back the first lock holder in each order; the other operation can succeed according to the now-current state.
4. Race different transfers with one actor/key. One operation wins; the other's tentative writes roll back on the unique constraint and produce conflict after re-read.
5. Inject failure at receipt, history and outbox inserts separately. Verify all state changes roll back.
6. Drop the response after commit; retry the same key and compare the exact receipt and event/version counts.
7. Revoke permission while a cancellation is waiting. Verify the defined authorization locking order and a fresh authorized receipt lookup.
8. Replay stale validated/rejected events through real Kafka; inspect SQL inbox/journal and committed offsets after restart.
9. Crash the relay after broker acknowledgment but before Published update; redelivery must not create another state transition.
10. Crash an AI worker after executor acceptance; cancel the investigation and verify receipt reconciliation without another dispatch.

Use lock_timeout and context deadlines to fail hanging tests. Check amount conservation, no overdraft, balanced entries and exactly one journal in real posting tests. Capture SQL state, operation/event IDs, revisions, offsets and traces with sensitive data redacted.

## 11. Guided implementation and assessment

Implement in this order: run the model tests; specify API types; apply the isolated schema; implement cancellation repository; extend posting/validator/rejection/relay; add receipt endpoints; add client retry behavior; wire AI tools/monitoring; run fault/race tests; demonstrate reconciliation and rollout compatibility.

Deliver Go source and tests, actual bank migration, OpenAPI contract tests, state/event compatibility table, SQL transaction code, real database/broker evidence, cancellation incident timeline and a cost report. Keep not-run integrations marked blocked.

Explain without consulting the code:
1. Why can a cancelled HTTP request still produce a committed cancellation?
2. Why is a duplicate operation's receipt not a fresh transfer snapshot?
3. What prevents a stale Kafka event from posting after cancellation?
4. Why can an absent idempotency row still produce a concurrent conflict?
5. Why must investigation cancellation reconcile an already dispatched action?

**Answer guide:** commit and response delivery are separate; receipts preserve decision-time facts; every handler rechecks authoritative state under locks; a unique key arbitrates concurrent missing-row inserts; cancellation cannot undo an external acceptance.

Completion requires evidence for both winner orders, duplicate/conflicting keys, no unauthorized receipt replay, atomic rollback, late events, uncertain commit/response, cancelled investigation dispatch fencing, AI diagnosis and actual PostgreSQL/Kafka behavior. A proposed design or a single passing happy-path test is insufficient.
