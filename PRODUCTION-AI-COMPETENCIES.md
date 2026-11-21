# Production AI competencies and integrated assessment

[Course index](README.md) | [Roadmap](AI-Roadmap.md)

## Scope

This map integrates the five technical requirements from the supplied AI Engineer Course image into the existing Go curriculum. All five are required learning outcomes. The image's “deprecated” career statements are promotional claims, not course facts: prompting, coding assistants and existing backend skills remain useful. The course assesses demonstrated systems engineering, without an eight-year entry requirement or implied affiliation with the companies pictured.

Required source code, orchestration, clients, load drivers and evaluation commands are Go. Shell, SQL, JSON and deployment configuration retain their natural formats. LangGraph and CrewAI are conceptual architecture comparisons in Stage 12; learners do not need to install their runtimes or write Python.

## Coverage and evidence

| Requirement from the image | Lessons and exercises | Required completion evidence |
|---|---|---|
| RAG pipeline design for production systems | Stages 5-8; evaluation in 13; permissions in 14; deployment in 17 | Ingestion-to-answer design; versioned chunks/index; labeled retrieval and groundedness results; access/deletion/freshness checks; failed-ingestion recovery and index cutover/rollback |
| Multi-agent orchestration (LangGraph, CrewAI) | Go bounded loops in 9; persisted transitions in 10; framework comparison, router/supervisor/delegation/handoff in 12 | Typed role/task contracts; isolated context/tools; global budget; disagreement/timeout handling; persisted resume; same-task single-agent comparison and framework decision record |
| LLM observability, guardrails and eval loops | Stages 13-15, integrated with 17 | Correlated traces/metrics; deterministic permission gates and adversarial matrix; calibrated semantic evaluation; versioned regression set; demonstrated alert → diagnosis → fix → evaluation → release/rollback |
| MCP architecture and tool integration | Stage 11 with data contracts in 5, controller in 9-10 and security in 14 | Host/client/server/backend diagram; discovery and typed call; negotiated capabilities; authenticated tenant scope; transport/tool/business errors; real host/backend integration evidence |
| AI systems that hold up at production scale | Index operations in 7; durable jobs in 10; telemetry/security/quotas in 13-15; service/load lab in 17 | Declared workload/objectives; bounded queues/concurrency; shared multi-replica quotas; tenant fairness; load/fault report; recovery without duplicate effects; rollback/runbook and measured capacity limits |

## Integrated assessment: one Go system, five outcomes

Use [Practical example — Simple Banking](Practical%20example/README.md) as the required common application. Reuse the stage labs and datasets. Its 48-72-hour allowance includes the load/failure assessment and supporting repository review; do not add those again. The optional company-brain capstone is a separate generic extension. Missing banking-backend construction and substantial troubleshooting require separate time.

1. **Freeze the candidate.** Record code commit, model/prompt/tool versions, source corpus/index manifest, dependencies, infrastructure and evaluation dataset. Declare quality, security, latency, capacity and cost gates before tuning.
2. **Prove RAG behavior.** Run grounded, conflicting-source, no-evidence and revoked-access tasks. Show provenance, honest abstention, freshness/deletion behavior and recoverable ingestion/index migration.
3. **Prove orchestration.** Run the same cases with one agent and bounded specialists. Account for all retries/tokens, test timeout/disagreement/budget exhaustion, and resume persisted work after a crash. A justified single-agent deployment is acceptable, but the orchestration exercise remains required.
4. **Prove MCP integration.** Call an actual discovered Go tool through a host/client/server session into the scoped backend. Exercise authentication failure, tool error, malformed result, timeout and out-of-scope denial. Separate local stdio from authenticated remote evidence.
5. **Close the feedback loop.** Diagnose a run using correlated traces and metrics, add the failure to a versioned regression set, fix it and compare against baseline. Demonstrate promotion blocking or rollback for a bad candidate. Measure guardrail false positives/negatives and actual enforcement violations separately.
6. **Prove operating limits.** Use the Stage 17 Go load driver with at least two replicas, shared durable work/state and shared quota control. Run steady/burst/noisy-tenant/cancellation/slow-provider scenarios, kill a worker after action dispatch and reconcile its uncertain outcome. Record actual counts, latency distributions, queue behavior, quality samples and cost.
7. **Review the release.** Map each requirement to code, command, raw result, trace/report and limitation. Make a pass/blocked/fail decision per competency and retain the previous known-good version for rollback.

## Token and cost requirement

Stage 1 introduces token accounting; Stage 12 measures coordination overhead; Stage 13 supplies quality/latency/cost gates and telemetry; Stage 15 requires a Go usage ledger, versioned rate cards, per-operation/incident costs, budget enforcement, alerts and provider reconciliation. Complete its Simple Banking operations workload exercise, including typical/worst-case monitoring, incident coalescing/reuse, retries and cost per accepted diagnosis. Stage 17 verifies shared quotas under load.

## Asynchronous banking requirement

Complete the practical section's event deduplication, out-of-order/stale observations, durable investigations, cancellation/posting races and uncertain-action reconciliation. AI must proactively detect and investigate failures, update incidents as evidence changes and verify controlled recovery. Ledger correctness and deterministic alerting remain available without AI. Treat the cancellation lifecycle as a proposed extension until bank contracts and handlers implement it.

## Evidence checklist

- [ ] Production RAG architecture, manifest, per-case scores and freshness/rebuild evidence.
- [ ] Go orchestration source, framework comparison, role/scope table, global limits, recovery and baseline results.
- [ ] MCP architecture, actual session/backend evidence and authenticated denial/error cases.
- [ ] Evaluation dataset/rubric, guardrail matrix, redacted traces/metrics and a complete feedback-loop incident.
- [ ] Workload/objectives, Go load driver, multi-replica measurements, shared quotas and restart/rollback evidence.
- [ ] Per-attempt/incident token and cost ledger, rate-card tests, Simple Banking operations workload comparison, alert/budget enforcement and billing reconciliation.
- [ ] Exact versions/commands, raw outputs and a runbook allowing another engineer to reproduce the conclusion.

A heading, passing fixture or screenshot alone cannot complete a competency. Mark work not started, in progress, demonstrated, blocked or failed, with evidence. Local fake models prove controller behavior, not semantic model quality or provider capacity. Never invent a live/cloud result to fill a missing integration.

## Preparation versus learner completion

This update adds curriculum requirements and assessment instructions. It does not claim the learner has run them, nor that a new capstone, load driver, production deployment or benchmark has already been implemented. Existing runnable examples and their verification limits remain documented in [VALIDATION.md](VALIDATION.md).
