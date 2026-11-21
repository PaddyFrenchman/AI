# Practical example

## Simple Banking: an AI operations assistant in Go

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Competency assessment](../PRODUCTION-AI-COMPETENCIES.md)

This section uses only [Simple Banking](https://github.com/PaddyFrenchman/simplebanking). Build a Go AI operations service that continuously investigates asynchronous transfer processing, detects and explains failures, tracks incident changes, and proposes controlled recovery. It is a working application assignment, not a chatbot pasted over the UI.

The AI consumes scoped operational evidence and runbooks, calls typed tools, maintains durable investigations, compares hypotheses, and produces evidence-backed incident updates. Deterministic Go/SQL code owns banking invariants, authorization, posting, deduplication and cancellation eligibility. Monitoring and banking continue if the model is unavailable.

## Starting point and implementation boundary

The [full specification](https://github.com/PaddyFrenchman/simplebanking/blob/main/docs/full-specification.md), inspected on 21 November 2026, describes the target PostgreSQL/Kafka pipeline. Its stated implementation status is service scaffolds and an in-memory web mock. Infrastructure manifests alone do not establish functioning service integration, telemetry or dashboards.

Start with a deterministic Go banking simulator and synthetic telemetry. Then replace simulator adapters with actual services as the banking pipeline is implemented. Record the exact banking commit used. Never report a simulated recovery as a real Kafka/PostgreSQL test.

The [cancellation implementation lesson](04-asynchronous-state-and-cancellation.md) provides the chosen state policy, HTTP/idempotency contract, SQL teaching schema, transaction steps, handler changes, a runnable Go model and race/rollback tests, AI incident diagnosis and a real PostgreSQL/Kafka verification plan. Cancellation remains an extension to build in the bank; the course supplies detailed implementation material without silently changing the banking repository.

## Runnable reference and employer presentation

Start with the [employer demonstration](EMPLOYER-DEMO.md): complete Go source, commands, a five-observation failure replay, actual cancellation/duplicate/stale-post checks, a fixture/live model switch, token holds, meaningful tests and a five-minute presentation script.

Use the [18-stage workbook](EXAMPLE-WORKBOOK.md) and [example standard](EXAMPLE-STANDARD.md) to deepen each example. The [decision record](DESIGN-DECISIONS.md) explains trade-offs; [recorded measurements](MEASURED-RESULTS.md) separate verified local results from unfinished integrations.

The runnable reference composes supplied mechanisms. It does not replace the chapters' real database/broker/MCP, semantic-evaluation, durable-recovery and deployment assignments.

## Chapters and deliverables

| Chapter | Main task | Stage connection | Additional hours |
|---|---|---|---:|
| [01 — Baseline and contracts](01-baseline-and-contracts.md) | Build the synthetic bank and reproducible incident fixtures | 1-5 | 4-6 |
| [02 — Grounded banking knowledge](02-grounded-banking-knowledge.md) | RAG over versioned banking specifications and runbooks | 6-8 | 4-6 |
| [03 — Tools and MCP](03-tools-and-mcp.md) | Connect authenticated read tools to operational data | 9, 11, 14 | 6-8 |
| [04 — Asynchronous state, idempotency and cancellation](04-asynchronous-state-and-cancellation.md) | Handle redelivery, stale evidence, crash gaps and cancellation races | 10, 14 | 8-12 |
| [05 — Monitoring and failure detection](05-monitoring-and-failure-detection.md) | Run an event-driven AI investigation and alert loop | 13, 17 | 8-12 |
| [06 — Specialist agents and controlled recovery](06-agents-and-controlled-recovery.md) | Compare hypotheses and execute bounded approved recovery | 10, 12, 14 | 6-10 |
| [07 — Evaluation, tokens and costs](07-evaluation-tokens-and-costs.md) | Score failures and account for every AI operation | 1, 13, 15 | 6-8 |
| [08 — Deployment and acceptance](08-deployment-and-acceptance.md) | Prove multi-replica behavior, recovery and operating limits | 16-18 | 6-10 |

Allow 48-72 hours beyond the stage labs when reusing their interfaces. Implementing the missing banking backend, learning infrastructure and extensive troubleshooting require separate time. The optional [Simple Banking implementation reviewer](../Capstones/Simple%20Banking%20reviewer.md) supplies code-review evidence within this work; do not count its 16-24-hour allowance again if you reuse it here.

Create your implementation under a new Go module in this section's `lab/`, with `cmd/bank-simulator`, `cmd/bank-ai-ops`, `cmd/replay` and `cmd/evaluate`. Those lab commands remain proposed deliverables. The supplied executable is examples/cmd/bankops-demo, with its exact commands in the employer demonstration. Reuse the course examples and integrations; do not copy unrelated project code into the course. Keep runnable banking changes in the banking repository and record matching revisions.

## AI responsibilities

| Function | Required AI contribution | Authoritative control |
|---|---|---|
| Continuous supervision | Correlate alerts, prioritize incidents, summarize changing evidence | Deterministic collectors, rules and authenticated data |
| Failure detection | Identify suspicious cross-signal patterns and propose testable hypotheses | Verified evidence checks and measured detection quality |
| Investigation | Select read tools, inspect histories and retrieve relevant rules | Tool scope, query limits, deadlines and snapshots |
| Recovery | Draft a concrete plan with preconditions, expected effects and uncertainty | Operator approval plus deterministic executor |
| Follow-up | Recheck evidence, explain outcome and update incident | Stored receipts and current SQL state |
| Improvement | Propose regression cases and runbook corrections | Reviewed fixtures, evaluation gates and version control |

## Completion standard

Deliver a grounded assistant, continuous monitoring loop, incident lifecycle, durable workflows, cancellation implementation and race/recovery evidence, MCP tools, fault-injection suite, dashboards, usage ledger, cost report and runbook. Include actual simulator results and, separately, real Kafka/PostgreSQL integration evidence. The [release gate](../PRODUCTION-AI-COMPETENCIES.md) applies to this application.

Begin with one agent. The specialist comparison is required learning work; adopt several agents in the deployed design only when quality, cost, latency or permission isolation justify them.
