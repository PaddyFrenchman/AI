# LLM gateway and AI governance

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 14](../Stage%2014/Security%2C%20guardrails%20and%20permissions.md) | [Next: Stage 16](../Stage%2016/Multimodal%20AI%20applications.md)

## Purpose and prerequisites

Stage 15 implements roadmap M15. Complete Stages 1, 13 and 14. Allow 8-12 hours. You will centralize model access policy, enforce budgets under concurrent requests and practise a controlled provider/model migration.

A gateway can centralize provider credentials, allowed models, accounting and audit. It cannot replace the application's authorization for business data or actions. Keep those responsibilities distinct.

## Lesson 1 - Define the policy contract

Require an authenticated caller identity, approved provider/model, task purpose or policy class, output allowance and request ID. Decide what data may leave the application and which providers may receive it. Denied requests must stop before reaching a provider.

Build an adapter interface with normalized request, response, usage, capability and error types. Preserve capability differences: a provider lacking typed output or tool calls must not silently masquerade as supporting them. An HTTP-compatible endpoint is not necessarily behavior-compatible.

Version gateway policy independently from model prompts. Audit the resolved provider/model and policy decision for each attempt without logging raw keys or unnecessary source content.

## Lesson 2 - Reserve budget before concurrent work

A check-then-increment counter can overspend when requests run concurrently. Reserve a bounded maximum before dispatch, then settle against verified usage. If a timeout leaves usage unknown, retain a conservative reservation until reconciliation according to the lab's declared policy. Do not silently record zero cost.

Save this single-process concurrency exercise as `budget_ledger.py`:

```python
from threading import Lock

class Budget:
    def __init__(self, limit):
        self.limit = limit
        self.spent = 0
        self.holds = {}
        self.lock = Lock()

    def reserve(self, request_id, maximum):
        if maximum <= 0:
            raise ValueError("Maximum must be positive")
        with self.lock:
            if request_id in self.holds:
                raise ValueError("Duplicate reservation")
            if self.spent + sum(self.holds.values()) + maximum > self.limit:
                raise PermissionError("Budget exhausted")
            self.holds[request_id] = maximum

    def settle(self, request_id, actual):
        with self.lock:
            maximum = self.holds[request_id]
            if not 0 <= actual <= maximum:
                raise ValueError("Usage exceeds reserved bounds; investigate")
            del self.holds[request_id]
            self.spent += actual

if __name__ == "__main__":
    ledger = Budget(100)
    ledger.reserve("a", 80)
    try:
        ledger.reserve("b", 30)
    except PermissionError:
        pass
    else:
        raise AssertionError("Concurrent hold could overspend")
    ledger.settle("a", 40)
    ledger.reserve("b", 30)
    assert ledger.spent + sum(ledger.holds.values()) == 70
    print("Reservation and settlement checks passed")
```

Units are invented integer budget units, not a real provider invoice. A production multi-process ledger needs durable transactions, idempotent settlement, reconciliation and verified pricing bounds. A Python lock protects one process only. Extend the lab with two threads competing for the remaining budget, then port the ledger to a transactional store.

## Lesson 3 - Credentials, quotas and failure handling

Keep provider secrets server-side, rotate them deliberately and scope them where the provider supports it. Separate caller authentication from upstream provider authentication. A user must not be able to supply an arbitrary provider URL and turn the gateway into an authenticated proxy.

Enforce per-user/team limits, concurrency limits and maximum output allowances. Record rate-limit versus insufficient-quota failures distinctly. Apply bounded retries without duplicating SDK policies. Every possible retry must fit the run's budget policy.

If a provider times out, distinguish model unavailability from uncertain usage. Decide whether another provider is allowed for this data class and task. Fallback must satisfy policy and capability requirements, not merely return some text quickly.

## Lesson 4 - Govern logs and audit

Audit who requested access, which policy version was applied, approved/denied routing, usage if known and outcome. Protect the audit trail from normal user edits. Apply retention and access controls to traces and sample content separately from accounting metadata.

Never log a bearer token to debug authentication. Use stable nonsecret identifiers and provider request IDs. For a denial, record the category and rule, not an unrestricted dump of the sensitive source material.

**Lab:** rotate a credential, attempt an unapproved model, exhaust one user's budget while another retains capacity, and inspect the audit trail. Confirm denied calls never reach a recording fake provider.

## Lesson 5 - Migrate models with evidence

Freeze the Stage 13 evaluation set and compare the current model/adapter with a replacement. Inspect schemas, tool behavior, context handling, error categories, latency and spend. A different tokenizer can change cost and context estimates.

Use a controlled rollout configuration: baseline, candidate, small allowed cohort, evaluation gate and rollback target. Keep sensitive-data/provider policy unchanged. When the candidate fails a critical case, route subsequent work back to the baseline and verify the failing case again.

Do not claim a migration succeeded because both endpoints accepted the same HTTP fields. Supported syntax, output behavior and operational reliability are separate requirements.

## Guided project - A policy-enforcing model gateway

1. Place a small gateway adapter in front of the Stage 1 model integration.
2. Add an approved provider/model registry and capability checks.
3. Authenticate callers and apply per-user/team quotas.
4. Implement budget reservations before dispatch and settlement/reconciliation afterward.
5. Use a recording fake provider to prove denied calls were not sent.
6. Test concurrent requests, retries, quota exhaustion and unknown usage.
7. Rotate one credential and verify old access stops according to provider behavior.
8. Compare and canary a second model, then demonstrate rollback.

Deliver policy/configuration schemas, adapters, ledger tests, redacted audit events, evaluation report and a migration runbook. Make unknown-cost handling explicit rather than silently freeing holds after an arbitrary timer.

## Assessment and completion

Explain why reserve-before-dispatch matters, why an in-process lock does not protect several replicas, and why provider fallback is a governance decision. **Answer guide:** concurrency can consume the same available budget; replicas need shared atomic state; data destination and required capabilities remain policy constraints during failure.

- [ ] Deny unapproved requests before provider dispatch.
- [ ] Enforce user/team budgets under concurrency.
- [ ] Retain and reconcile unknown usage without treating it as zero.
- [ ] Protect credentials and produce a useful nonsecret audit trail.
- [ ] Evaluate a migration and demonstrate controlled rollback.

Use the selected provider's official authentication, limits and model-capability documentation when implementing adapters. The ledger example is provider-independent and makes no assertion about current prices.

## Working directory and verification boundary

Create `Stage 15/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
