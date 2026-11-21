# 06 — Specialist agents and controlled recovery

[Practical example](README.md) | [Previous](05-monitoring-and-failure-detection.md) | [Next](07-evaluation-tokens-and-costs.md)

## Objective

Use AI extensively to investigate and plan recovery, while keeping dispatch and financial effects governed by explicit code.

## Specialist experiment

Build a Go supervisor with three scoped specialists: transfer lifecycle investigator, infrastructure investigator and evidence/policy reviewer. Specialists receive only the incident question, allowed evidence/tool scope and bounded budget. Return typed observations, hypotheses, contradictory evidence, missing evidence and suggested next checks.

The supervisor reconciles disagreements and cites the underlying records. It cannot promote agreement into proof. Persist task IDs and findings so restart does not repeat every investigation. A timeout may produce a partial report, but never silently removes an unresolved financial concern.

Compare the same fault set using one agent, sequential specialists and bounded parallel specialists. Measure detection/diagnosis quality, unnecessary calls, latency, total tokens and implementation complexity. Apply Stage 12's LangGraph/CrewAI architecture comparison to these Go control/state designs.

## Proposed recovery policy

| Operation | Baseline permission | Mandatory condition |
|---|---|---|
| Read fresh snapshots and traces | Automatic within scope | Validated bounded read |
| Run a bounded reconciliation query | Automatic read-only | No mutation or hidden replay |
| Propose an incident/runbook correction | Draft only | Reviewed before publication |
| Retry a bank-owned outbox operation | Operator-approved simulation first | Same logical event ID and current state/claim checks |
| Restart an allowlisted simulated worker | Operator-approved | Exact target, effect and rollback plan |
| Submit a bank cancellation | Operator-approved after Chapter 04 exists | Current authorization/eligibility and idempotent bank API |
| Change balances, edit journals or arbitrary replay | Unavailable | Outside the recovery interface |

Do not send raw Kubernetes or shell commands from model output to a privileged runner. Implement typed recovery operations with a fixed allowlist. An action is allowed only after its adapter and behavior are implemented and verified.

## Durable action lab

Persist a canonical plan containing incident revision, action ID, scope, target, parameters, expected effect, preconditions, permissions, expiry and rollback/verification steps. Hash the approved content. Approval is tied to that exact plan; changed parameters, state or policy require revalidation and, where required, a fresh approval.

Before dispatch, reload state and permissions and reserve cost/capacity. Write the execution intent durably. Send the same action idempotency key to the executor, then store its receipt. A timeout becomes Unknown outcome until reconciliation. Cancellation or approval expiry before dispatch blocks it; expiry after dispatch does not prove the action never happened.

Crash the coordinator after executor acceptance but before receipt storage. Resume by querying the executor's durable receipt, not blindly repeating a restart, replay or cancellation. Separate plan validation, approval, accepted execution and verified recovery in the incident timeline.

## Post-recovery AI work

Have the assistant retrieve fresh evidence, explain whether the expected effect occurred, preserve unresolved uncertainty and draft a postmortem. Require trigger, timeline, impact within observed scope, confirmed facts, hypotheses, actions/receipts and regression proposals. The reviewed case joins Chapter 07's dataset.

**Deliver:** role/tool matrix, specialist comparison, durable plans/approval records, simulated executor, crash/reconciliation evidence, denied unauthorized action and postmortem. Label all simulation-only effects.
