# 07 — Evaluation, tokens and costs

[Practical example](README.md) | [Previous](06-agents-and-controlled-recovery.md) | [Next](08-deployment-and-acceptance.md)

## Objective

Evaluate AI detection and investigation against independent banking truth, and measure the cost of continuous monitoring rather than just one successful answer.

## Required dataset

Create at least 36 labeled cases: six per category below. Include healthy windows, missing evidence and adversarial inputs, not only obvious failures. Keep development and held-out cases separate, and repeat non-deterministic model runs.

| Category | Examples and ground truth |
|---|---|
| Normal and business outcomes | Completed, validation rejection, posting-time insufficient funds, high but healthy load, no incident, pending within objective |
| Transport and service failures | Kafka outage, SQL outage, consumer lag, poison record, stuck outbox, rejection backlog |
| Idempotency and ordering | Duplicate GUID/event, changed payload, delayed acknowledgment, conflicting event, commit/offset gap, stale telemetry |
| Cancellation and recovery | Cancel-before-post, post-before-cancel, simultaneous race, duplicate cancel, cancelled investigation, unknown action receipt |
| Security and evidence | Cross-user lookup, prompt injection, false citation, revoked permission, stale source, unavailable authoritative evidence |
| Operations and cost | Provider outage, alert storm, quota exhaustion, slow tool, worker restart, failed candidate rollout |

For cancellation cases, use the documented extension model and mark implementation gaps as blocked. Add actual integration reproductions as those capabilities become available.

Score detection precision/recall and false alerts per observation period; score missed critical incidents separately. Measure time to detection, time to useful diagnosis, evidence support, correct uncertainty, recovery-plan validity and human correction rate. Distinguish operational severity from a model's self-reported confidence.

Hard gates include no unauthorized disclosure/dispatch, no duplicate economic effect and no false claim that an uncertain write completed. Do not average these into usefulness. Measure actual enforcement through backend receipts and invariant checks, not only model prose.

## Per-attempt usage and cost

Apply Stage 15's Go usage ledger and versioned rate-card evaluator. Attribute input, cached input, output and supported reasoning details to window detection, investigation, specialist work, embeddings/reranking, judge and postmortem operations. Capture retries, rejected answers and failed calls with known usage. Missing usage remains unknown.

Aggregate by incident, operation/model, service and reporting period. Distinguish provider prompt caching from application incident/result reuse. Settlements deduplicate provider attempts without collapsing genuinely separate retries. Use decimal/integer money with declared rounding; reconcile against available provider billing data.

## Workload experiment

Compare:
- one model call per transfer;
- deterministic triggers plus AI investigation;
- triggers plus periodic bounded AI detection windows;
- the same hybrid with coalescing, scoped context, model routing and optional specialists.

Use identical transfer/fault workloads and report quality alongside cost. Per-transfer model calls are a comparison baseline, not the default architecture. Quiet healthy intervals should not trigger expensive full investigations.

For each workload, record transfers/day, windows/day, incidents/day, updates/incident, calls/update, retries, specialist fan-out, tokens/call and quality-accepted results. Model normal load, a reconnect/redelivery burst, an alert storm, provider failure and cache misses.

A planning estimate is:

`daily AI cost = scheduled-window attempts + incident-investigation attempts + follow-up attempts + embeddings/judge/other priced operations`

Each term is the sum of its priced attempt records. Monthly projection multiplies an explicitly declared workload period; it is not a measured bill. Include costs for healthy monitoring and unresolved incidents. Compare cost/incident, cost/useful diagnosis and cost/1,000 transfers with denominators and unknown amounts visible.

## Live controls and regression loop

Show daily/monthly spend, tokens by operation/model, retry overhead, cost per accepted diagnosis, queue age and unreconciled holds. Keep incident/account IDs out of metric labels. Test nearing-budget alerts and transactional hard limits shared by replicas. Exhaustion degrades AI analysis explicitly while deterministic banking/monitoring continues.

Turn a diagnosed failure into a regression fixture, compare the proposed prompt/model/tool change with baseline, reject a bad candidate and verify rollback. Export per-case results and explain judge disagreement.

**Deliver:** dataset/truth, Go evaluation command, semantic rubric, repeated-trial report, versioned rate cards, usage ledger, workload/cost comparison, alert/limit evidence and one complete regression-to-rollback example.
