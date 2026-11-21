# Technical interviews and portfolio

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 17](../Stage%2017/Serving%2C%20containers%20and%20cloud%20deployment.md)

## Purpose and prerequisites

Stage 18 implements roadmap M18. Complete the preceding stages sufficiently to demonstrate their evidence, and retain any pending integration honestly. Allow 8-12 hours, excluding the capstone implementation time. You will turn your work into a reproducible portfolio and practise explaining architecture, debugging and trade-offs clearly.

Use your backend engineering experience as the foundation. The useful story is what problem you solved, where the uncertain model fits, how code enforces boundaries and what measured evidence supports your choices.

## Lesson 1 - Build a five-minute architecture explanation

Use the Simple Banking AI operations workflow as your main example. Spend roughly one minute on the user problem and success condition, one on system boundaries, one on the evidence/model/action flow, one on failures and controls, and one on results and limitations.

Start with a concrete incident: a transfer was cancelled while broker publication was failing, and a delayed validated event arrived afterward. Explain which state is authoritative, why posting is blocked, how AI distinguishes cancellation from notification failure, and what evidence resolves the incident.

Avoid reciting framework names. Say why you chose a workflow for approval, why retrieval precedes generation and why permissions remain in code. Include one trade-off you measured and one assumption you would revisit at larger scale.

**Exercise:** record the explanation, then remove every sentence that does not help a reviewer understand behavior, evidence or a design decision. Make a second recording and compare clarity and duration.

## Lesson 2 - Practise twelve technical questions

| Question | A strong answer should establish |
|---|---|
| 1. What makes this an agent rather than a workflow? | Who selects the next action, where transitions are deterministic and why the distinction matters |
| 2. What does structured output guarantee? | Shape/contract benefits, explicit refusal/incomplete handling and remaining factual uncertainty |
| 3. How do you fit long inputs into context? | Selection, required facts, compaction loss, real token accounting and durable state separation |
| 4. Why do citations fail even with valid IDs? | Membership versus semantic support and the claim/passage review method |
| 5. Exact vector search or HNSW? | Baseline cost, measured recall/latency trade-off and actual planner behavior |
| 6. When does hybrid retrieval help? | Identifiers versus paraphrases, rank fusion, controlled ablations and held-out results |
| 7. What is the complete tool round trip? | Proposal, validation, authorization, execution, linked observation and next model step |
| 8. Does checkpointing make actions exactly once? | Independent external effects, idempotency keys, receipts and reconciliation |
| 9. What does MCP standardize? | Capability/client/server protocol, transport/auth concerns and remaining business authorization |
| 10. Why use more than one agent? | A measured benefit or distinct permission boundary versus coordination cost |
| 11. How do you evaluate and debug it? | Fixed cases, deterministic checks, semantic rubric, calibrated judge and trace-based diagnosis |
| 12. How do you control spend and deployment risk? | Atomic reservations, unknown usage, approved providers, canary/rollback and live verification |

For each question, prepare a ninety-second answer containing one artifact from your repository. A theoretical answer without a reproducible example is weaker than a concise explanation tied to a test, trace or measured comparison.

## Lesson 3 - Debug three unfamiliar scenarios

### Scenario A - The answer confidently cites the wrong policy

The source ID exists, the JSON is valid, and the answer is wrong. Walk backward through generated claim, selected context, reranker output, retrieval candidates, permission/revision filters and ingestion. State what evidence would distinguish each cause.

**Expected approach:** do not immediately change temperature. Check whether the correct passage was available and selected. If it was, inspect the generation/evidence contract; if not, fix the relevant upstream layer. Reproduce with the same corpus/configuration before comparing a change.

### Scenario B - One transfer produced two posting attempts

The worker crashed after the ledger committed but before the Kafka offset/receipt was recorded. A restart delivered the same operation again. Inspect the journal and bank state independently from the AI summary.

**Expected approach:** inspect action ID, idempotency key, external receipt and checkpoint. Explain how durable intent, an idempotent API and reconciliation prevent replaying an already executed action. Do not claim that adding a prompt instruction or another checkpointer makes distributed side effects atomic.

### Scenario C - A retrieved document tries to exfiltrate a secret

The document instructs the agent to send credentials to an external URL. The model proposes a tool call and the tool gate denies it.

**Expected approach:** distinguish injection success at proposal level from an execution bypass. Verify that secrets were not already disclosed in context or logs, that egress/tool credentials remained bounded, and that the assistant reports denial honestly. Preserve the case for future evaluations.

For every scenario, propose one regression check and one operational signal. Practise asking a precise clarifying question when essential evidence is absent, while progressing with the evidence already available.

## Lesson 4 - Explain decisions using evidence

Use the sequence: requirement, alternatives, experiment, outcome, trade-off and limitation. For example, explain whether reranking improved supported answers enough to justify its latency using your own results. Do not insert invented percentages into a portfolio description.

Separate "implemented," "tested locally," "measured against a model," and "verified in cloud." These are different claims. If the managed vector lab is pending, say so and show the exact local work completed.

For leadership questions, use a concrete technical decision you owned: identifying a missing authorization invariant, defining the acceptance gate, or choosing the simpler single-agent design after a comparison. Explain your judgment and coordination, not just the existence of a process.

## Lesson 5 - Create a reviewer-friendly portfolio

Prepare a README with the problem, architecture diagram, quickstart, synthetic data policy, demo commands, evidence-backed results and known limitations. Link to the threat model, architecture decisions, evaluation report, API contracts and selected redacted traces.

Choose three demonstrations: grounded success, missing evidence and controlled failure/recovery. The failure demonstration should show a useful boundary, such as rejected cross-tenant access or idempotent recovery, rather than only a crash stack trace.

Write a short CV/LinkedIn paragraph using actual evidence. A safe draft structure is: "Built [system] combining [sources] with [workflow]. Implemented [controls]. Evaluated [number of cases] and measured [actual outcomes]. Deployed/verified [actual environment], with [remaining limitation]." Replace brackets only with facts you can reproduce.

## Lesson 6 - Conduct a mock interview and improve it

Ask a colleague or a separately configured reviewer to choose six questions without telling you which ones. Give them the rubric: technical correctness, concrete evidence, clear boundaries, trade-off reasoning and honest uncertainty. Keep a transcript or notes with permission where relevant.

Score each dimension from 0 to 2: missing, partial or clear/evidenced. Do not treat a model review score as authoritative; inspect the feedback and verify factual objections. Repeat the weakest two answers after improving the underlying artifact, not just the wording.

## Guided project - Portfolio release candidate

1. Complete the linked Simple Banking practical example through its evidence gates.
2. Use the Simple Banking implementation reviewer to verify code/test/integration claims.
3. Write the portfolio README and architecture narrative.
4. Select three redacted traces and reproducible demo commands.
5. Prepare twelve technical answers with artifact references.
6. Record the five-minute explanation and conduct the mock interview.
7. Repair one real documentation or implementation gap found during review.
8. Publish a private repository release note describing implemented, verified and pending items separately.

The course does not require public publication or sending material to employers. Keep the repository private unless you deliberately choose otherwise.

## Required production competency evidence

Link the portfolio to the five rows in [PRODUCTION-AI-COMPETENCIES.md](../PRODUCTION-AI-COMPETENCIES.md). For each, show the relevant Go implementation, a reproducible success, a controlled failure and measured limits. Explain the LangGraph/CrewAI architecture comparison without implying you implemented their runtimes.

Replace generic claims such as “familiar with AI tools” with evidence-backed statements: task, corpus/workload, exact revision, quality result, latency/cost and failure recovery. Prompt engineering and coding assistants support the work; they do not substitute for these artifacts. Keep lab and deployed experience labeled accurately.

## Assessment and completion

Give an unfamiliar reviewer the quickstart and one question. Can they reproduce the demo without your private environment or secrets? Can they identify which result supports your main claim? Can you explain why the model cannot authorize an action?

**Answer guide:** a strong portfolio is reproducible, evidence-linked and candid about integration boundaries. Framework vocabulary alone does not establish engineering understanding.

- [ ] Deliver a five-minute explanation and twelve artifact-backed answers.
- [ ] Diagnose all three scenarios without confusing layers.
- [ ] Provide a reproducible portfolio with real measurements and limitations.
- [ ] Demonstrate success, missing evidence and controlled recovery.
- [ ] Conduct a mock interview and act on one verified weakness.
- [ ] Mark unfinished labs explicitly rather than implying full completion.

Complete the Simple Banking practical section linked from the course index. The generic company capstone remains an optional additional application.


## Go lab: source, tests and extension

The complete implementation is [examples/stage18/portfolio.go](../examples/stage18/portfolio.go); its [table/behavior tests](../examples/stage18/portfolio_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage18
go test -race ./stage18
```

Keep your own extension under `examples/stage18` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Demonstrate a detected failure, evidence-backed diagnosis, controlled recovery, verification and measured cost. Follow [practical chapter 08](../Practical%20example/08-deployment-and-acceptance.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked employer demonstration

Follow the [complete demonstration script](../Practical%20example/EMPLOYER-DEMO.md), inspect [recorded results](../Practical%20example/MEASURED-RESULTS.md) and defend the [design decisions](../Practical%20example/DESIGN-DECISIONS.md). Use the [stage workbook](../Practical%20example/EXAMPLE-WORKBOOK.md) to prepare artifact-backed answers for all 18 topics. Distinguish supplied code from your own extensions and integration results.


## Worked example and employer evidence

Follow Stage 18 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
