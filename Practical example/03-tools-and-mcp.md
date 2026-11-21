# 03 — Tools and MCP

[Practical example](README.md) | [Previous](02-grounded-banking-knowledge.md) | [Next](04-asynchronous-state-and-cancellation.md)

## Objective

Let the AI investigate through narrowly scoped Go tools while preserving the bank's authoritative controls.

## Read-tool contracts

| Proposed tool | Purpose | Required boundary |
|---|---|---|
| get_transfer_snapshot | Read lifecycle, decision and revision | Authorized transfer scope and observed time |
| get_transfer_history | Inspect durable state transitions | Bounded pagination and source/version |
| get_outbox_status | Inspect attempts, claims and publication | No payload/credential leakage |
| get_consumer_progress | Inspect group/partition lag and offsets | Lag is an observation, not proof of posting |
| get_journal_receipt | Verify whether posting committed | Authorized SQL query; no model-supplied arbitrary SQL |
| query_service_health | Read bounded metrics and dependency state | Approved services/time windows and freshness |
| get_trace_evidence | Correlate relevant processing spans | Redaction and missing/sampled telemetry disclosure |
| search_bank_runbooks | Retrieve scoped procedural guidance | Source revision and citation IDs |
| get_incident | Load current investigation and revision | Operational role and incident scope |

Define typed arguments, results and errors in Go. Record requested/returned scope, source timestamp, receipt or query reference, and whether evidence is partial. Identify schema mismatches separately from empty business results.

## Guided implementation

1. Put repositories behind small interfaces. First supply simulator adapters, then authenticated HTTP/SQL/telemetry adapters.
2. Expose read operations with the official Go MCP SDK. Draw host, client, server and backend trust boundaries.
3. Discover and invoke actual tools through a local stdio session, then an authenticated remote session.
4. Derive identity from verified session/service credentials. A model-supplied transfer ID is a lookup target, never an authorization grant.
5. Bound call count, result size, lookback window, pagination and overall deadline. Prevent expensive scans disguised as harmless reads.
6. Make the model choose tools to investigate a stuck transfer and preserve each evidence result. Validate its final findings against those results.
7. Inject timeout, revoked permission, oversized/malformed result, stale snapshot and one tool-level business error.

The AI receives no arbitrary shell, unrestricted SQL, Kubernetes administration or Kafka publication tool. Those are unnecessary for the baseline investigation task.

## Future action boundary

Keep proposed recovery commands in a different interface and credential scope. The model may propose a plan; a controller validates and persists it before approval. Re-reading an incident must not execute a pending action. Chapter 06 specifies the controlled executor.

**Deliver:** Go interfaces and MCP schemas, actual discovery/call evidence, identity/permission matrix, cancellation/deadline tests, negative scope tests and a trace linking a model proposal to its authenticated backend read.
