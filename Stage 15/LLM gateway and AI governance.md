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

Save this single-process concurrency exercise as `budget_ledger.go`:

```go
package stage15

import (
	"errors"
	"sync"
)

type Budget struct {
	mu                 sync.Mutex
	limit, spent, held int64
	holds, settled     map[string]int64
}

func New(limit int64) *Budget {
	return &Budget{limit: limit, holds: map[string]int64{}, settled: map[string]int64{}}
}
func (b *Budget) Reserve(id string, maximum int64) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if id == "" || maximum <= 0 {
		return errors.New("invalid reservation")
	}
	if _, ok := b.holds[id]; ok {
		return errors.New("duplicate reservation")
	}
	if _, ok := b.settled[id]; ok {
		return errors.New("request already settled")
	}
	if maximum > b.limit-b.spent-b.held {
		return errors.New("budget exhausted")
	}
	b.holds[id] = maximum
	b.held += maximum
	return nil
}
func (b *Budget) Settle(id string, actual int64) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if old, ok := b.settled[id]; ok {
		if old == actual {
			return nil
		}
		return errors.New("conflicting settlement")
	}
	maximum, ok := b.holds[id]
	if !ok || actual < 0 || actual > maximum {
		return errors.New("missing reservation or usage exceeds bounds")
	}
	delete(b.holds, id)
	b.held -= maximum
	b.spent += actual
	b.settled[id] = actual
	return nil
}
func (b *Budget) Totals() (int64, int64) { b.mu.Lock(); defer b.mu.Unlock(); return b.spent, b.held }
```

Units are invented integer budget units, not a real provider invoice. A production multi-process ledger needs durable transactions, idempotent settlement, reconciliation and verified pricing bounds. A Go mutex protects one process only. The committed concurrent goroutine test proves one reservation wins when two compete for the remaining budget. Port the ledger to transactional shared storage for several service replicas.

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

## Required Go lab - Token accounting, cost evaluation and monitoring

Build a usage ledger and a pricing evaluator in Go. The existing in-memory budget example uses invented units; this lab supplies the real token/currency accounting extension. Use integer currency subunits or decimal arithmetic with an explicit rounding rule, not accumulated binary floating-point amounts.

### Per-attempt accounting contract

Record incident/job ID, run ID, attempt ID, provider request ID when available, provider/model, pricing version/effective date, prompt/configuration version, operation, timestamps, outcome and usage source. Capture input/output tokens and supported breakdowns such as cached input and reasoning. Missing breakdowns remain unknown. Keep individual attempt IDs distinct even when the business investigation has one idempotency key.

For an explicitly hypothetical rate card priced per million tokens:

| Usage category | Tokens | Rate per million | Estimated charge |
|---|---:|---:|---:|
| Uncached input | 8,000 | EUR 1.00 | EUR 0.0080 |
| Cached input | 2,000 | EUR 0.25 | EUR 0.0005 |
| Output | 1,000 | EUR 4.00 | EUR 0.0040 |
| Total | 11,000 | — | EUR 0.0125 |

Here total input is 10,000 and cached input is a subset of that input, so uncached input is 10,000 minus 2,000. The token-only estimate is:

`((input - cached_input) * input_rate + cached_input * cached_rate + output * output_rate) / 1_000_000`

Apply this formula only when the selected provider's usage and pricing semantics match those categories. Do not double-count reasoning tokens already included in billed output; treat tools, embeddings, audio/image usage, storage and other separately priced operations as separate line items. Fetch and version the actual official rate card for live experiments; the numbers above are arithmetic fixtures, not current prices.

Implement table-driven Go tests for the EUR 0.0125 fixture, invalid cached > input counts, missing usage, changed rate cards, duplicate settlement, retry attempts and a timeout with unknown usage. Aggregate every attempt, including invalid answers, evaluator calls, failed calls with reported usage and retries. A business failure does not imply zero spend; nor does every rejected HTTP request necessarily incur a token charge.

### Evaluation experiment and Simple Banking operations exercise

Compare at least two permitted models/configurations on the same frozen cases with repeated trials. Record quality, latency, tokens and estimated cost per attempt, per incident report and per accepted-quality report. Include retrieval embeddings, reranking/judge calls and specialist fan-out where applicable. Display unknown-cost cases separately so incomplete accounting cannot make a candidate appear cheaper.

For a Simple Banking workload, label scheduled monitoring windows, incident triage, tool-guided investigation, specialist review, recovery verification and postmortems separately. Trace incident/result reuse versus new generation, record application cache hits separately from provider prompt-cache usage, and attribute shared detection-window costs once in aggregate accounting. State any amortization method used for per-incident comparisons.

Estimate typical and worst-case daily/monthly spend for continuous supervision, including quiet healthy periods, an incident burst, redelivered observations, retries, specialist fan-out and cache misses. Derive counts from monitoring intervals, transfer volume, incident deduplication, follow-up policy and actual regeneration rules. Compare a model call per transfer with rule-triggered and periodic-window AI investigation, then measure cost per useful diagnosis and per 1,000 transfers. Keep deterministic bank processing available when the AI budget is exhausted. Complete the [Simple Banking cost experiment](../Practical%20example/07-evaluation-tokens-and-costs.md).

### Monitoring, alerts and enforcement

Export token/cost counters by bounded dimensions such as model, operation/incident type and outcome; keep user/job/request IDs in access-controlled ledger/traces rather than metric labels. Provide per-incident and authorized per-user drill-down through the ledger. Show daily/monthly spend, forecast-to-budget, retry overhead, cache savings, unknown reservations and cost per accepted result.

Test a synthetic cost spike, increasing tokens per incident, excessive retries and a nearing-budget condition. Trigger alerts using declared thresholds; enforce hard run/user/shared budgets before dispatch with transactional reservations. Show the distinction between an alert that notifies and a limit that blocks admission.

Reconcile ledger totals with provider usage/billing records available to the account, matching request IDs where supported or documented time/model aggregates otherwise. Explain currency, tax, delayed reporting, credits and other differences. Mark estimates, provider-reported usage, reconciled totals and unknown amounts distinctly. Keep conservative holds for uncertain charges until a documented reconciliation decision; do not fabricate zero spend.

**Completion evidence:** Go ledger/evaluator source and behavior tests, versioned rate-card fixture, per-incident comparison table, normal/worst-case workload model, dashboard or exported time series, triggered alert, enforced budget denial and a reconciliation report. Live model/billing access remains a separately recorded integration boundary.

## Assessment and completion

Explain why reserve-before-dispatch matters, why an in-process lock does not protect several replicas, and why provider fallback is a governance decision. **Answer guide:** concurrency can consume the same available budget; replicas need shared atomic state; data destination and required capabilities remain policy constraints during failure.

- [ ] Deny unapproved requests before provider dispatch.
- [ ] Enforce user/team budgets under concurrency.
- [ ] Retain and reconcile unknown usage without treating it as zero.
- [ ] Protect credentials and produce a useful nonsecret audit trail.
- [ ] Evaluate a migration and demonstrate controlled rollback.

Use the selected provider's official authentication, limits and model-capability documentation when implementing adapters. The ledger example is provider-independent and makes no assertion about current prices.


## Go lab: source, tests and extension

The complete implementation is [examples/stage15/budget.go](../examples/stage15/budget.go); its [table/behavior tests](../examples/stage15/budget_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage15
go test -race ./stage15
```

Keep your own extension under `examples/stage15` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Measure continuous monitoring/incident tokens and costs, shared budgets, alerts and billing reconciliation. Follow [practical chapter 07](../Practical%20example/07-evaluation-tokens-and-costs.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 15 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
