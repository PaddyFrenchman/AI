# 08 — Deployment and acceptance

[Practical example](README.md) | [Previous](07-evaluation-tokens-and-costs.md)

## Objective

Demonstrate the Simple Banking AI operations application under asynchronous load and faults. A green health endpoint does not establish any of these outcomes.

## Deployment progression

1. Run the deterministic Go simulator, fake provider and MCP session locally. Verify contracts and fixture ground truth without paid calls.
2. Connect the Go AI operations service to actual PostgreSQL/Kafka banking components as they are implemented. Record missing dependencies as blocked. Use the banking Minikube profile, OTLP Collector and configured Grafana data sources where available.
3. Run at least two operations-service replicas sharing durable incident/workflow/usage state and work queues. Use leases with fencing/conditional updates or another documented ownership mechanism so expired workers cannot overwrite newer results.
4. Verify HTTP and Kafka trace propagation, authenticated read tools, bounded data access and redaction. Store secrets at runtime and keep accounting commits independent of telemetry/model delivery.
5. Exercise model-provider calls only with an explicit lab budget. Keep fake-provider capacity results separate from actual provider latency/quality/cost.
6. Complete Stage 17's separate deployment/cloud exercise if claiming cloud competence. A local single-broker profile is not a highly available bank.

Proposed Go commands live in the learner's lab module: simulator, operations service, replay/load driver and evaluation runner. Document exact runnable commands after implementing them; do not present them as existing course binaries.

## Required acceptance demonstrations

| Demonstration | Evidence required |
|---|---|
| Continuous supervision | Injected fault creates an incident and AI investigation without a manual question |
| Useful diagnosis | Supported hypothesis, discriminating tool reads, cited current evidence and uncertainty |
| Alert storm | Coalescing, bounded queue, per-tenant fairness and a visible shared token limit |
| Asynchronous updates | Duplicate/delayed observations do not regress authoritative state or spam duplicate incidents |
| Economic idempotency | Real SQL/Kafka replay leaves one journal/economic effect |
| Cancellation races | Implemented extension serializes cancel/post and gives truthful terminal/uncertain outcomes |
| Approved recovery | Exact plan, fresh preconditions, durable intent, executor receipt and verified effect |
| Coordinator restart | One incident/action is resumed or reconciled without duplicate mutation |
| Model/telemetry outage | Bank and deterministic rules continue; AI and evidence freshness degrade explicitly |
| Security boundary | Cross-user read, malicious evidence and arbitrary action attempts are denied |
| Cost accounting | Per-attempt/incident totals, unknown usage, alerts, hard limit and reconciliation |
| Regression and rollback | Bad candidate blocked or rolled back with repeatable checks |

## Load experiment

Use a Go driver with bounded concurrency and contexts. Run the same normal, burst, cancellation, consumer-redelivery and slow-dependency workloads against one and two replicas. Declare duration, partition count, worker count, request mix, dataset, service objectives and budget before running.

Measure accepted/rejected/completed transfer counts, consumer lag, oldest outbox/incident age, investigation throughput, detection/diagnosis delay, queue depth, unexpected errors, quality, token/cost totals and resource limits. Include latency of rejected/failed work, not just successful investigations. More AI workers cannot fix a partition or provider quota bottleneck.

Deliberately crash after SQL commit before offset commit, after action acceptance before receipt storage and during shutdown/cancellation. Verify invariants independently of the model's report. Add a worker handoff/lease-expiry race with stale-worker writes rejected.

## Optional multimodal banking input

For Stage 16, supply a synthetic screenshot of a banking operations dashboard and a spoken incident question. Require confirmation of ambiguous IDs and retrieve authoritative tool evidence before conclusions/actions. Evaluate perception errors separately; image/audio content cannot authorize a transfer or recovery.

## Release evidence

Deliver a quickstart, immutable revisions, Go source/module versions, state/tool contracts, threat model, actual test commands/results, labeled fixtures, incident timelines, dashboards/traces, cost report, capacity table and teardown/rollback runbook. Include limitations and blocked live checks.

Use the [five-competency assessment](../PRODUCTION-AI-COMPETENCIES.md). The optional implementation reviewer verifies repository changes and integration claims. Show a five-minute demonstration: healthy processing, injected failure, AI investigation, approved controlled recovery, verification and resulting token cost.


## Employer-reviewable evidence package

Use the [demonstration guide](EMPLOYER-DEMO.md), [quality standard](EXAMPLE-STANDARD.md), [workbook](EXAMPLE-WORKBOOK.md), [design decisions](DESIGN-DECISIONS.md) and [recorded results](MEASURED-RESULTS.md) as the reference evidence package. Replace or extend its local measurements with your actual integrations. Give a reviewer a clean-checkout command, expected behavior, a failure test, an architecture decision and a precise limitation for every claim.
