# 05 — Monitoring and failure detection

[Practical example](README.md) | [Previous](04-asynchronous-state-and-cancellation.md) | [Next](06-agents-and-controlled-recovery.md)

## Objective

Run AI continuously as an operations investigator, including proactive pattern detection, incident updates and post-incident learning. Do not require a person to paste logs into a chat.

## Monitoring architecture

Instrument Go services with OpenTelemetry and structured logs. Preserve HTTP/Kafka trace context, including outbox metadata. Collect SQL lifecycle facts, outbox age, retries, dead letters, group lag, process/dependency health and accounting invariant checks. Prometheus/Jaeger/Loki/Grafana follow the banking target architecture; prove actual ingestion separately.

Use deterministic rules for hard violations and known thresholds. Add an AI detector for bounded redacted observation windows to identify cross-signal patterns not captured by one rule. It emits candidate incidents with cited evidence and next checks, never a proven root cause by assertion. Measure that detector against labeled faults and healthy windows.

A proposed event flow is:

1. Collect observations into a durable stream/store and assign source/time/scope metadata.
2. A rule alert or scheduled bounded AI window creates or updates a deduplicated incident.
3. Persist the investigation job and enqueue its ID transactionally. Coalesce repeated alerts.
4. The agent retrieves the current snapshot and runbook, chooses bounded tools and evaluates competing hypotheses.
5. Validate its evidence references and publish a redacted incident update.
6. Recheck after a new observation, an explicit follow-up deadline or a controlled action.
7. Resolve only when declared durable-state/metric checks pass; otherwise retain uncertainty or escalate.

The recurring detector is an application deliverable, not a ChatGPT automation to create during this lesson. Set configurable scan interval, window, maximum incidents, concurrency and shared token budget.

## Detection and diagnosis scenarios

| Signal combination | Candidate hypothesis to investigate | Evidence needed before asserting cause |
|---|---|---|
| Pending outbox age rises; broker health fails | Publisher blocked by Kafka outage | Connection/publish errors and durable event state |
| Group lag rises; consumer restarts grow | Consumer instability or poison record | Partition progress, restart history and failure evidence |
| Transfer remains In process; lag is low | Downstream decision, posting or acknowledgment gap | SQL history, inbox/outbox and journal receipts |
| Lock waits rise; throughput falls | Database contention | Lock/transaction observations and workload |
| Repeated rejection-pending decisions | Rejection pipeline delayed | Rejection outbox and consumer state |
| Journal invariant failure | Accounting inconsistency | Authoritative invariant check; immediate escalation |
| Old telemetry but normal SQL | Observability outage rather than failed transfer | Fresh SQL reads and collector health |
| Repeated unrelated service errors after rollout | Possible configuration regression | Deployment revision, timing and bounded comparison |

Have the AI rank hypotheses, state contradictory evidence and request the next discriminating tool call. A correlation is a hypothesis, not proof. Treat malformed, missing and sampled-out telemetry as incomplete evidence.

## Incident lifecycle and operator experience

Use Open, Investigating, Awaiting approval, Mitigating, Verifying, Resolved and Escalated states, separate from transfer status. Store idempotency key, condition generation, evidence revision and last checked time. Coalesce duplicate alerts, bound reopen behavior and retain prior conclusions when later evidence changes them.

Provide an incident timeline and queue in a local UI/CLI: affected services, redacted transfer references, observations, hypotheses, confidence limitations, proposed checks/actions, actual receipts, current freshness and cost. Only deterministic policy assigns immediate escalation for hard invariants; AI may propose additional priority.

## Verification

Inject a fault, start the loop without a manual question, observe detection, inspect chosen tools and recover the dependency. Show the incident updates and resolves after verification. Then feed a healthy burst, a telemetry outage and delayed observations to measure false positives and avoid premature resolution.

Disable the model provider: collectors, rules, banking and alerts must continue; investigations become explicitly degraded/pending. Bound retries and queues so a provider outage does not become a bank outage.

**Deliver:** runnable Go monitor, rule configuration, AI detector contract, incident store, dashboards, three complete incident timelines, model-outage demonstration and measured detection/diagnosis delay.


## Supplied runnable reference

The [bankops replay](EMPLOYER-DEMO.md) supplies a complete local detection/analysis composition with scoped reads, duplicate/stale observation handling, incident updates, fixture/real model selection and budget degradation. Run and inspect it before implementing the continuous durable monitoring service described here. The replay's fixed read plan, memory state and injected telemetry are explicit boundaries, not deployed monitoring claims.
