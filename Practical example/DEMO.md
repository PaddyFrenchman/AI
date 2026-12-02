# Simple Banking AI operations: integrated demonstration

[Practical example](README.md) | [Example quality standard](EXAMPLE-STANDARD.md) | [Stage workbook](EXAMPLE-WORKBOOK.md) | [Design decisions](DESIGN-DECISIONS.md)

## What the executable demonstrates

An asynchronous transfer is stalled while broker observations indicate a failure. A Go cancellation model commits cancellation, returns the same receipt on retry after a simulated lost reply, and rejects a stale posting attempt. The operations replay detects a change from stalled processing to delayed cancellation notification, suppresses repeated alerts, ignores stale observations and resolves from fresh evidence.

The executable composes the cancellation package, scoped evidence reads, incident controller, model interface, strict source-ID validation, token reservations, conservative cost estimates and JSON reporting. It demonstrates one coherent reference path instead of unrelated copied snippets.

The bundled bank and broker observations are synthetic. Fixture mode uses scripted analysis, not an LLM. Optional openai mode performs real model inference over that same synthetic evidence; it does not connect to a real bank. No paid calls were made during authoring.

## Reproduce the offline demonstration

Prerequisites: Git checkout and Go 1.24 or newer for the standard-library examples module. Record your exact toolchain. No model key, Docker, database or broker is needed for this mode.

From the repository root:

```bash
go version
go -C examples test -race ./...
go -C examples vet ./...
go -C examples run ./cmd/bankops-demo -mode fixture
```

The last command exits after a bounded replay. It is not a continuously deployed daemon. To save your own evidence, create a local results directory and redirect stdout:

```bash
mkdir -p /tmp/simplebanking-ai-demo
go -C examples run ./cmd/bankops-demo -mode fixture > /tmp/simplebanking-ai-demo/report.json
```

Compare with the [recorded fixture report](evidence/bankops-fixture-report.json). Ignore DurationMS when comparing; it is measured execution time, not a stable fixture value. All decisions and IDs should match.

## Explain the five observations

| Observation | Expected controller behavior | What to show |
|---|---|---|
| Sequence 1: In process, publication age 60 seconds, broker unhealthy | Open stalled_transfer; read four scoped evidence items; request analysis | Updates[0], Reads and first attempt |
| Sequence 2: Same condition, older publication | Coalesce instead of another analysis | Coalesced=true; no third model call |
| Sequence 3: Cancelled/version 2, notification still pending | Open notification_delay; investigate without claiming posting failure | Second analysis and cancellation receipt |
| Delayed sequence 2: In process/version 1 | Ignore stale/duplicate observation | ignored_stale_or_duplicate |
| Sequence 4: Fresh Cancelled, delivery caught up | Resolve based on fresh observed recovery | resolved_by_fresh_observation |

The 30-second trigger is a lab rule, not a bank service-level commitment. The fixture's observation sequence is a replay ordering aid; production must use source-specific revisions and fresh authoritative reads.

Cancellation.ReplayMatched must be true, StalePostingRejected true and Postings zero. These are computed by executing the cancellation model. Broker health and pending age remain deliberately injected fixture values.

## Show behavior under pressure

```bash
go -C examples run ./cmd/bankops-demo -mode fixture -token-budget 1
go -C examples test -v ./bankops
go -C examples test -v ./bankingcancel
```

With a token budget of one, no model attempt is admitted; deterministic incidents and recovery observations still appear. This budget is too small even for the conservative 20,000-token reservation per attempt.

The tests additionally demonstrate provider failure and deadlines, retained unknown-usage holds, malformed citations with known usage still accounted, cross-owner denial, state-version regression rejection, immediate invariant escalation, duplicate cancellations and competing posting/cancellation.

Read the tests and explain the assertions. A test title is not sufficient evidence; point to the action, observed receipt/state and invariant checked.

## Optional real model exercise

Set OPENAI_API_KEY securely in your environment and select an OPENAI_MODEL supported by your account. Live calls require API access and billing and may incur charges.

```bash
go -C examples run ./cmd/bankops-demo -mode openai -token-budget 60000 -timeout 20s
```

No key is printed or written by the command. Two analysis attempts are expected for the default replay. If the provider fails or output is invalid, the incident remains open and deterministic processing continues.

The model receives only synthetic status, journal count, delivery observations and runbook evidence. It may generate a grounded narrative; it cannot mutate banking state. This reference uses a fixed read plan. Model-directed tool selection, authenticated MCP, specialist orchestration and approved recovery are separate course integrations, not implemented features of this command.

Validate live answer support manually using the source facts and Chapter 07 rubric. JSON/source membership validation does not establish semantic truth or prompt-injection resistance.

## Token and cost interpretation

The report records Mode, Model, optional Rates, per-attempt duration, usage state, reported input/output totals, estimated micro-USD, spent tokens and held tokens.

Fixture mode emits synthetic_unmetered, null usage and null estimated cost. Zero spent means no paid API call occurred; it is not a prediction that live inference is free.

In openai mode, known input/output usage settles the token hold even if the answer fails validation. Unknown usage retains the conservative reservation. There is no automatic retry or hold expiry in this replay. Reconciliation is an explicit further integration.

To exercise **invented arithmetic fixture prices** of USD 1 per million input tokens and USD 4 per million output tokens:

```bash
go -C examples run ./cmd/bankops-demo -mode openai -token-budget 60000 -input-microusd-per-million 1000000 -output-microusd-per-million 4000000 -rate-version arithmetic-fixture-not-current-pricing
```

These rates are not current provider prices. For actual evaluation, supply a dated official rate card. The estimator rounds up to integer micro-dollars per attempt, prices all input at the supplied rate and excludes cached-input discounts, tool/storage/perception charges, taxes and currency conversion. It is an estimate, not invoice reconciliation. This adapter also does not retain provider request IDs or detailed cache/reasoning breakdowns; extend the ledger/adapter before claiming complete billing attribution. Missing rate cards produce null cost, not fabricated zero cost.

## Architecture and trade-offs

The controller owns detection, scope, incident decisions and budgets. The Analyst interface supplies uncertain language analysis. Cancellation uses its independent deterministic model. No model output authorizes a financial mutation.

The reference is synchronous, single-process and in memory. Outage/deadline handling keeps banking rules separate from model availability. Coalescing reduces repeated calls but does not implement periodic reanalysis of an unchanged failed incident. Add the durable scheduling and reconciliation described in Chapters 04-06 before claiming continuous recovery.

All sources are scoped fixture reads; there is no vector store or embedding computation in this executable. Use Chapter 02 to implement and measure genuine RAG. Use Chapter 03 for real MCP sessions and backend identity.

## Source walkthrough

| Source | Responsibility | Review question |
|---|---|---|
| [demo.go](../examples/bankops/demo.go): CancellationScenario | Execute idempotent cancellation and reject stale posting in the teaching model | Does the proof come from state/receipts or from generated text? |
| [demo.go](../examples/bankops/demo.go): Runner.Replay | Detect, coalesce, reject stale/conflicting observations and request bounded analysis | Which transitions require fresh evidence? |
| [demo.go](../examples/bankops/demo.go): Tools | Build the fixed, scoped evidence set | Can another actor's transfer reach model context? |
| [demo.go](../examples/bankops/demo.go): OpenAIAnalyst | Use the existing Stage 1 protocol client | What remains application-owned after the API call? |
| [demo.go](../examples/bankops/demo.go): Estimate | Calculate versioned integer cost estimates | How are missing usage and overflow handled? |
| [demo_test.go](../examples/bankops/demo_test.go) | Check lifecycle, boundaries, errors, accounting and protocol composition | What integration does each fixture leave unverified? |
| [main.go](../examples/cmd/bankops-demo/main.go) | Select fixture/live mode and expose a bounded CLI | Where are credentials obtained and costs enabled? |

```mermaid
flowchart TD
    O["Synthetic observations"] --> C["Go incident controller"]
    B["Cancellation model"] --> O
    C --> T["Scoped evidence reads"]
    T --> A["Fixture or model analyst"]
    A --> V["Output and usage validation"]
    V --> R["Incident and cost report"]
    C --> R
```

Bank mutation is performed by the deterministic scenario setup; the analyst has no mutation interface. Future durable/MCP/database integrations must preserve that separation.

## Five-minute presentation

1. **Problem, 30 seconds:** “An asynchronous bank needs to distinguish delayed processing, committed cancellation and delayed notification.”
2. **Architecture, 45 seconds:** Show the controller, deterministic bank boundary, evidence tools and model interface.
3. **Demonstration, 90 seconds:** Run offline replay, point out the two investigations, coalesced alert, stale update and resolution.
4. **Correctness, 60 seconds:** Show cancellation replay/post rejection and one race/rollback test.
5. **Failure and cost, 45 seconds:** Run the tiny-budget case, explain unknown holds and the optional live model.
6. **Judgment, 30 seconds:** State what is demonstrated and what real database, broker, model-quality and durability tests remain.

For a longer technical discussion, extend with a live model run prepared beforehand, a semantic-evaluation comparison and independently reproduced real integration results when available. Retain the offline path so credentials/network access are not prerequisites to reviewing the design.

## Evidence and honest portfolio wording

A supported initial description is:

“Built a Go reference demonstration of AI-assisted banking operations: scoped evidence collection, proactive incident detection, duplicate/stale observation handling, cancellation idempotency, bounded model analysis and explicit token accounting. Verified controller and cancellation behavior with race-detector tests and a reproducible synthetic failure replay.”

Add production-scale, live-model quality, PostgreSQL/Kafka recovery or deployment claims only after performing and retaining those checks. Attribute what you implemented yourself, explain code you adapted and show the decisions you can defend. The course is learning material; authorship claims should reflect your actual work.
