# Stage-by-stage example workbook

[Practical example](README.md) | [Example standard](EXAMPLE-STANDARD.md) | [Integrated demo](DEMO.md)

For each stage, read the source and assertions, predict behavior, run it, inject a failure, implement the extension and retain your own evidence. Supplied references and learner assignments are explicitly different. All implementation work is Go. Use the stage lesson for full prerequisites, definitions and integration setup.

## Stage 1 — Model/API contract

**Problem:** Classify a synthetic banking issue and inspect the request, response envelope, source-ID validator and usage pointer.

**Read:** [implementation](../examples/stage01/summary.go) and [tests](../examples/stage01/summary_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage01
```

**Worked investigation:** Predict how absent/null/duplicate fields, invalid evidence IDs, incomplete generation and an HTTP timeout differ. Execute the tests, then add one ambiguous issue with a justified abstention.

**Supporting evidence:** Retain raw HTTP fixture and validated result separately. Demonstrate why valid JSON can still contain an unsupported claim.

**Limit to explain:** A successful fake HTTP request verifies transport/validation, not real inference, account access or semantic accuracy.

## Stage 2 — Context and memory

**Problem:** Assemble incident context from rules, a transfer snapshot, history and optional logs with explicit priority.

**Read:** [implementation](../examples/stage02/context.go) and [tests](../examples/stage02/context_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage02
```

**Worked investigation:** Compute the selected context before running. Make mandatory evidence exceed the budget, then prove the controller rejects rather than silently dropping a permission rule.

**Supporting evidence:** Show before/after selected source IDs and explain what information was deliberately excluded.

**Limit to explain:** The reference budget mechanism is not a model-compatible tokenizer or a tested semantic compactor.

## Stage 3 — Architecture and specification

**Problem:** Map cancellation, monitoring and controlled recovery requirements to owning components and checks.

**Read:** [implementation](../examples/stage03/spec.go) and [tests](../examples/stage03/spec_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage03
```

**Worked investigation:** Write one measurable invariant and its owner before code. Remove its verification field and observe the contract failure. Draw the transaction and trust boundaries.

**Supporting evidence:** Explain one alternative design and the failure it introduces; connect requirements to actual tests.

**Limit to explain:** A complete requirements struct does not establish that the architecture satisfies those requirements.

## Stage 4 — Coding-agent verification

**Problem:** Review a banking change with explicit authorization and evidence gates.

**Read:** [implementation](../examples/stage04/gate.go) and [tests](../examples/stage04/gate_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage04
```

**Worked investigation:** Supply a candidate with correct formatting but missing test evidence; ensure the gate fails. Add a proposed unsafe test command and explain why read-only credentials do not authorize it.

**Supporting evidence:** Retain the reviewed commit, proposed/executed commands and reviewer findings; show one avoided false positive.

**Limit to explain:** The gate trusts supplied evidence flags; real agent/code review must establish their truth.

## Stage 5 — Scoped business data

**Problem:** Retrieve a transfer under a trusted actor and preserve source provenance.

**Read:** [implementation](../examples/stage05/business.go) and [tests](../examples/stage05/business_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage05
```

**Worked investigation:** Try a different owner's transfer, cancel a read context and inspect parameterized SQL. Add a revoked permission case in the actual repository adapter.

**Supporting evidence:** Show authorization before model context and distinguish denied, missing, stale and unavailable data.

**Limit to explain:** The fixture is not an authenticated identity service or a real PostgreSQL execution.

## Stage 6 — Embeddings and exact retrieval

**Problem:** Index a versioned banking runbook and compare exact vector neighbors with labeled operational relevance.

**Read:** [implementation](../examples/stage06/search.go) and [tests](../examples/stage06/search_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage06
```

**Worked investigation:** Predict dimension/zero-vector failures. Preserve chunk/model versions, then compare two chunking strategies on the same questions.

**Supporting evidence:** Present recall separately from grounded answer quality and record embedding usage.

**Limit to explain:** Synthetic vectors and local HTTP fixtures do not prove real semantic embeddings or production ingestion.

## Stage 7 — Vector-store operations

**Problem:** Query a banking runbook collection with authenticated scope.

**Read:** [implementation](../examples/stage07/vectorstore.go) and [tests](../examples/stage07/vectorstore_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage07
```

**Worked investigation:** Inspect the outgoing filter; return an out-of-scope payload and verify rejection. For real integration, ingest with stable IDs, induce a partial failure and reconcile.

**Supporting evidence:** Retain server/configuration, exact versus approximate results, indexing lag and rollback evidence.

**Limit to explain:** The committed protocol test is not a running managed index or an HNSW benchmark.

## Stage 8 — Hybrid retrieval and diagnostics

**Problem:** Combine lexical error-code matches with semantic runbook matches.

**Read:** [implementation](../examples/stage08/fusion.go) and [tests](../examples/stage08/fusion_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage08
```

**Worked investigation:** Hand-calculate a fusion example, then run it. Evaluate retrieval with/without reranking against the identical frozen banking questions.

**Supporting evidence:** Show a query where ranking helps and one where it harms; include latency and extra model cost.

**Limit to explain:** A ranking formula alone does not prove improved groundedness.

## Stage 9 — Bounded tool loop

**Problem:** Investigate a stalled transfer through a small read-tool allowlist.

**Read:** [implementation](../examples/stage09/loop.go) and [tests](../examples/stage09/loop_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage09
```

**Worked investigation:** Attempt unknown tools, repeated ineffective calls, traversal and budget exhaustion. Record each proposal, validated dispatch, returned evidence and termination reason.

**Supporting evidence:** Contrast the integrated demo's fixed reads with a genuine model-selected loop you implement here.

**Limit to explain:** Scripted proposals prove controller behavior; model tool-choice quality needs separate trials.

## Stage 10 — Durable workflow and cancellation

**Problem:** Bind approval to an exact recovery plan and reconcile uncertain execution.

**Read:** [implementation](../examples/stage10/workflow.go) and [tests](../examples/stage10/workflow_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage10
```

**Worked investigation:** Change a plan after approval, reject it and crash after executor acceptance. Run the cancellation package too, then use Chapter 04 for real SQL races.

**Supporting evidence:** Show original versus current digest, dispatch intent, receipt lookup and outcome uncertainty.

**Limit to explain:** Local-file checkpoints and a mutex cannot establish multi-replica durability or database lock behavior.

## Stage 11 — MCP architecture

**Problem:** Expose the banking read repository through an actual typed MCP session.

**Read:** [implementation](../integrations/mcp/server.go) and [tests](../integrations/mcp/server_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C integrations/mcp test -v ./...
```

**Worked investigation:** Read the host/client/server/backend diagram. Discover and call a tool over stdio, stop the process mid-call and distinguish transport from tool/business errors.

**Supporting evidence:** Retain negotiated capability/version, source scope and authenticated remote integration results when implemented.

**Limit to explain:** A local session test does not prove remote authentication or real bank integration.

## Stage 12 — Specialist orchestration

**Problem:** Compare one bank investigator with scoped transfer/infrastructure/evidence specialists.

**Read:** [implementation](../examples/stage12/agents.go) and [tests](../examples/stage12/agents_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage12
```

**Worked investigation:** Inject contradiction, an out-of-scope citation, timeout and global-budget exhaustion. Define one owner for persisted workflow state.

**Supporting evidence:** Compare identical cases for quality, elapsed time, total tokens and coordination complexity; include the LangGraph/CrewAI conceptual comparison.

**Limit to explain:** Concurrent fixture specialists are not measured live multi-agent quality.

## Stage 13 — Evaluation and observability

**Problem:** Diagnose a failed banking answer from source/tool/workflow evidence.

**Read:** [implementation](../examples/stage13/evaluate.go) and [tests](../examples/stage13/evaluate_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage13
```

**Worked investigation:** Freeze cases, separate contract and semantic scoring, introduce a deliberate regression and block promotion. Exercise actual span export through the separate telemetry integration.

**Supporting evidence:** Show per-case deltas, a redacted incident trace and the decision to release or roll back.

**Limit to explain:** A supplied support flag or local span linkage does not establish semantic truth or collector delivery.

## Stage 14 — Security and guardrails

**Problem:** Keep bank identity, permissions and financial rules independent of model text.

**Read:** [implementation](../examples/stage14/auth.go) and [tests](../examples/stage14/auth_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage14
```

**Worked investigation:** Inject a request to change tenant, a malicious runbook and a revoked permission while an action waits. Test actual protected reads/effects, not merely the answer text.

**Supporting evidence:** Report false positives/negatives separately from unauthorized disclosures or execution.

**Limit to explain:** The small trusted-principal check is not complete authentication, secure deployment or injection evaluation.

## Stage 15 — Usage, cost and governance

**Problem:** Reserve before concurrent investigations, settle known usage and retain unknown charges.

**Read:** [implementation](../examples/stage15/budget.go) and [tests](../examples/stage15/budget_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage15
```

**Worked investigation:** Race two reservations for the same remaining budget; retry settlement, change the amount and simulate provider timeout. Run bankops cost/overage tests.

**Supporting evidence:** Show rate version, reported versus estimated tokens/cost, held amounts and cost per useful diagnosis.

**Limit to explain:** An in-memory token ledger and arithmetic fixture are not shared financial accounting or invoice reconciliation.

## Stage 16 — Multimodal interaction

**Problem:** Interpret a synthetic bank dashboard screenshot and a spoken incident question.

**Read:** [implementation](../examples/stage16/media.go) and [tests](../examples/stage16/media_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage16
```

**Worked investigation:** Introduce an ambiguous transfer ID and require clarification. Retrieve authoritative state before diagnosis or proposed action.

**Supporting evidence:** Evaluate perception errors separately from downstream reasoning, with time/cost by modality.

**Limit to explain:** Normalized extracted fields do not demonstrate actual vision/audio accuracy.

## Stage 17 — Serving and deployment

**Problem:** Serve the investigation through a typed authenticated API with bounded admission.

**Read:** [implementation](../examples/stage17/server.go) and [tests](../examples/stage17/server_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage17
```

**Worked investigation:** Test malformed/oversized input, overload, cancellation and worker restart. Build the image and run the real multi-replica queue/quota checks from Chapter 08.

**Supporting evidence:** Show accepted versus completed work, queue age, capacity limits and rollback evidence.

**Limit to explain:** A local handler or container build does not prove durable jobs or cloud operation.

## Stage 18 — Portfolio and technical defense

**Problem:** Turn the Simple Banking work into a reproducible evidence package.

**Read:** [implementation](../examples/stage18/portfolio.go) and [tests](../examples/stage18/portfolio_test.go). Identify which code owns state, validates inputs and handles failure before changing it.

```bash
go -C examples test -v ./stage18
```

**Worked investigation:** Run the integrated demonstration from a clean checkout, ask a reviewer to reproduce one failure, repair a discovered documentation gap and explain each decision without framework slogans.

**Supporting evidence:** Present your implementation commits, measured results, controlled failure, limitations and next integration step.

**Limit to explain:** Artifact presence checks cannot prove authorship, completeness, accuracy or technical relevance.

