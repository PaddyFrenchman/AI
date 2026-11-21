# 01 — Baseline and contracts

[Practical example](README.md) | [Next](02-grounded-banking-knowledge.md)

## Objective

Create a repeatable Simple Banking workload so every AI claim has independent ground truth. Read the banking specification at an immutable commit. Classify each feature as implemented, specified, proposed or unverified. Use the optional [implementation reviewer](../Capstones/Simple%20Banking%20reviewer.md) to check that distinction.

## First lab: a Go simulator

Implement a simulator with accounts, integer-cent transfers, status history, an outbox, an inbox and a journal. Generate deterministic IDs and timestamps from a fixture seed and virtual clock. Support pause, duplicate, reorder, drop, crash and restart hooks. Persistence must be explicit: an in-memory run cannot demonstrate process-restart recovery.

Model the specified flow: Received → In process → Completed or Rejected. Keep Validated and Rejection pending decisions distinct from lifecycle. Published describes an event's delivery, not a transfer's completion. Keep user ownership and operational identity separate.

Use a table-driven scenario runner with explicit checkpoints so concurrency failures are reproducible. Avoid timing-only sleeps. Save the initial state, injected fault, emitted events, authoritative final state and expected incident label. Establish what the simulator cannot prove about actual SQL locks or Kafka offsets.

## Application contracts

| Contract | Minimum information |
|---|---|
| Transfer snapshot | Transfer ID, authorized owner scope, status/decision, revision, observed time, latest durable history and journal references |
| Operational observation | Event ID, transfer correlation, source/service, event time, observed time, schema version, sequence/revision if available and evidence reference |
| Evidence item | Stable ID, source revision/time, query scope, retrieved time, redacted data and completeness/freshness limitations |
| Incident | Incident ID, deduplication key, generation/revision, affected scope, lifecycle, evidence, hypotheses and latest checked time |
| Model finding | Observations, cited evidence IDs, hypothesis, uncertainty, requested next checks and proposed severity |
| Usage record | Run/attempt/provider IDs, operation, model, usage source, token breakdown, rate version, cost state and outcome |

Use typed Go structs and strict decoding. Validate evidence IDs, allowed enum values and required fields. A model-generated probability is not a measured failure probability. Require a severity explanation and calibrate classification separately.

## Initial acceptance scenarios

A normal transfer completes with one journal and no incident. An insufficient-funds decision has no posting. A duplicate event causes no second effect. A stale publication acknowledgment does not regress terminal status. A missing observation produces an uncertainty note, not proof that the bank lost money.

Feed one fixture to the model and request a typed incident summary. Ask it to identify missing evidence before selecting a next read. Independently check each cited fact against the fixture.

**Deliver:** baseline inventory, data dictionary, simulator source, deterministic replay command, fixture truth and five manually reviewed model outputs. Record versions, commands, outputs and limitations.
