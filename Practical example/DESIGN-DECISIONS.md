# Simple Banking demonstration: design decisions

[Practical example](README.md) | [Demonstration](EMPLOYER-DEMO.md)

These decisions describe the supplied reference, not a claim of production deployment.

## 1. Deterministic bank, uncertain analyst

**Problem:** a plausible model response cannot establish financial eligibility or undo a committed effect.

**Decision:** Go code controls cancellation/posting and scopes reads. The Analyst interface returns a narrative plus citations and usage. The monitoring controller owns incident state and immediate invariant escalation.

**Alternative:** allow a model to choose and execute financial actions directly. This would make permission, transaction and replay guarantees depend on generated text.

**Consequence:** the AI helps explanation/investigation while authoritative checks remain testable without a provider. Future action execution needs the approved durable workflow from Chapter 06.

## 2. Replay before live infrastructure

**Problem:** an interviewer needs a reproducible failure scenario without cloud credentials or a running bank.

**Decision:** bundle a deterministic synthetic observation replay and a cancellation model. Execute cancellation/replay/stale-post checks, while injecting broker and observation conditions explicitly.

**Trade-off:** this proves composition/control behavior but not PostgreSQL lock handling, Kafka offsets, latency under production load or durability. Chapters 04 and 08 specify those integration tests.

## 3. Interface before provider coupling

**Problem:** tests should not make paid requests or depend on non-deterministic wording.

**Decision:** separate Analyst from the controller. FixtureAnalyst is labeled scripted. OpenAIAnalyst reuses the existing Stage 1 Responses client and strict validation. The local HTTP test verifies protocol composition with synthetic credentials.

**Trade-off:** the reference has a fixed read plan and summarization boundary. Model-directed tool selection and MCP are distinct extensions; do not call this a fully autonomous operations agent.

## 4. Coalescing and fresh observations

**Problem:** repeated or out-of-order signals can create alert storms and misleading state regression.

**Decision:** track per-transfer observation sequence, state version and condition fingerprint. Coalesce unchanged conditions and reject stale/conflicting terminal-state observations. Resolve only on a fresh condition-clear observation.

**Trade-off:** the controller is per invocation, without durable offsets or periodic reanalysis. Production needs persisted incident generations, source-specific ordering, leases and a scheduled retry/reconciliation policy. Terminal conflicts escalate rather than being silently overwritten.

## 5. Reserve tokens and retain uncertainty

**Problem:** a provider timeout does not prove zero consumption.

**Decision:** reserve a conservative 20,000 token units per attempt. Known validated input/output usage settles; unknown usage holds. Fixture mode settles zero because it sends no provider request. Failed output validation still accounts for known usage.

**Trade-off:** a reservation can overstate actual usage, understate an unusual provider result or remain unresolved indefinitely. The reference blocks over-reservation settlement and preserves the hold; it does not provide invoice reconciliation. Shared durable budgets belong to Stage 15.

## 6. Integer estimated costs and explicit rate versions

**Problem:** fabricated prices and floating-point accumulation make cost claims hard to audit.

**Decision:** use integer micro-USD rate cards, checked large-integer multiplication, per-attempt rounding and null estimates when rates/usage are absent. Record the configured rate version.

**Trade-off:** cached-input discounts, other priced operations, tax and currency conversion are outside this estimator. Real estimates require actual official rates and provider billing comparison.

## 7. Scope and evidence validation before presentation

**Problem:** a correct-looking answer may cite a protected or nonexistent source.

**Decision:** actor/owner scope is checked before reads or replay output. Both fixture/live summaries pass the same allowed-source validator.

**Trade-off:** identity is a synthetic Principal, not authenticated user plumbing. Source membership is not semantic support. Use real identity integration and held-out semantic evaluation before making stronger claims.

## Questions for a reviewer

Which observation should create a new incident generation? How would multi-replica fencing work? Where would you insert a real MCP adapter? How would you reconcile unknown usage? What transaction/uniqueness constraints replace the mutex? What measurable benefit would justify a second agent?

Answer using code and evidence, then state the part that remains a design proposal.
