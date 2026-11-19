# Building AI Agents: a Practical Roadmap

Prepared 19 November 2026. A detailed learning path for an experienced backend engineer. Estimated pace: 10–12 weeks at 6–8 hours per week; adjust by demonstrating the exit criteria rather than following dates rigidly.

## The working definition

An agent is an application in which a model can choose actions, receive observations from tools, and continue toward a bounded goal. Your application owns the loop, permissions, state, error handling, and stopping conditions. A fixed sequence of model calls is a workflow; often it is the better choice. Start with one agent and a narrow task.

```
request → policy/context → model → (tool proposal → validation → tool execution → observation → model)* → validated answer
```

The model proposes; code decides what is allowed. A prompt is not an authorization boundary.

## Setup and learning stack

- Use Python for the first exercises because the current OpenAI Agents SDK examples are concise. Reimplement the core loop in Go afterward to connect this work with your existing backend skills.
- Use a recent Python environment, Git, pytest, and a small CLI. Keep API credentials in environment variables, never source control. Set a modest API budget and log per-run token use and estimated cost.
- Start with the OpenAI Responses API to understand model requests and tool calls. Then compare the Agents SDK for sessions, handoffs, guardrails, and tracing. Pin dependency versions and verify model names and prices when you start; these change.
- A local model through Ollama can be a later comparison, but verify its tool-calling and structured-output behavior before treating it as a drop-in replacement.
- Repository layout: `src/agent/`, `src/tools/`, `tests/`, `evals/cases.jsonl`, `docs/decisions.md`, `.env.example`, and `README.md`.

## Stage 1 — Model and API fundamentals (week 1)

Learn messages, instructions, context windows, token usage, sampling, structured outputs, retries, timeout handling, and the difference between model output and trusted application state. Make one direct API call and validate a typed response such as `{summary, confidence_note, source_ids}`. Inspect failure modes: invalid JSON, unsupported claims, missing context, and long inputs.

**Mini-project 1: issue triage CLI.** Feed a local JSON file containing five fictional GitHub issues to a CLI. Ask it to classify each as bug, feature, or question, explain the classification, and return schema-valid JSON. No external actions yet. Write ten examples, including ambiguous issues, and compare expected versus actual classifications.

**Exit criterion:** explain exactly where instructions, user text, model output, and trusted data enter the program; reject malformed output without silently inventing fields.

## Stage 2 — Build the tool loop yourself (weeks 2–3)

Learn tool schemas, typed arguments, tool-call identifiers, observation messages, stop conditions, and idempotency. Implement a bounded loop: request model output; parse proposed call; allowlist tool; validate arguments; execute; return a compact result; repeat or finish. Set maximum turns, tool calls, wall time, and output size. Distinguish a tool error from an empty result.

**Mini-project 2: read-only repository assistant.** Give the agent only `list_files`, `read_file`, and `search_text` over a small fixture repository. Ask “Where is this feature implemented?” It should cite paths and relevant lines. Deny path traversal, hidden secrets, and reads outside the fixture root. Add a task where the answer is absent and require an honest “not found.” First implement in Python, then optionally implement the same loop in Go using your preferred model API.

**Exit criterion:** trace one full request with two tool calls; prove that an invalid tool name, bad arguments, and excessive calls fail safely.

## Stage 3 — Context, retrieval, and memory (week 4)

Separate source documents, conversation history, working notes, and durable user preferences. Learn chunking, metadata, keyword versus vector retrieval, provenance, citations, and stale-source handling. Begin with exact or keyword search; add embeddings only if recall warrants it. Limit the material passed to the model and show what was retrieved.

**Mini-project 3: project documentation question-answerer.** Index a small set of architecture notes and issue descriptions. Answer questions with document references and a “not established” outcome when evidence is missing. Test two conflicting document versions and prefer an explicit authoritative version. Compare keyword retrieval with a vector index on twenty questions.

**Exit criterion:** no answer is presented as sourced unless the cited passage supports it; changing a document changes the answer on the next run.

## Stage 4 — Planning and controlled action (weeks 5–6)

Learn task decomposition, checkpoints, dependency handling, read versus write tools, and human approval for irreversible or externally visible actions. A plan is useful only when execution and verification use real evidence. Keep actions narrow and record before/after state. Prefer deterministic code for calculations and business rules.

**Mini-project 4: draft-only GitHub issue assistant.** Read an issue and local source files, produce a proposed implementation plan, suggested test cases, and a draft issue comment in a local Markdown file. Do not publish during the exercise. Add a separate explicit approval gate for any future posting. Test duplicate requests and a misleading instruction embedded in an issue body.

**Exit criterion:** the agent can distinguish issue content from operating instructions, explain its proposed actions, and stop before a write without authorization.

## Stage 5 — Evaluation and observability (weeks 7–8)

Create an evaluation set before tuning prompts. Include straightforward, ambiguous, adversarial, missing-evidence, and tool-failure cases. Record correctness, supported citations, task completion, tool-call count, latency, token cost, and unsafe-action rate. Save redacted traces with model version, prompt version, tool inputs and outputs, decisions, and final answer. Compare a simple baseline with each proposed improvement on the same cases.

**Mini-project 5: agent regression harness.** Build a command that runs at least thirty fixed tasks against the repository and document assistants. Assert machine-checkable outputs where possible, and score evidence and usefulness with a documented rubric where judgment is necessary. Introduce a broken tool response and verify the agent reports uncertainty instead of claiming success.

**Exit criterion:** a prompt or tool change produces a reproducible before/after report; you can identify the cost and failure mode of a bad run.

## Stage 6 — Security and production engineering (weeks 9–10)

Treat retrieved pages, repository files, emails, and tool observations as untrusted data. Learn prompt injection, least-privilege credentials, secret redaction, sandboxing, network egress restrictions, output encoding, rate limits, circuit breakers, audit logs, and retention. Apply per-tool authorization in code. Use a queue and idempotency keys for long-running jobs; persist checkpoints if a run can resume.

**Mini-project 6: hardened read-only agent service.** Expose the repository assistant through an HTTP endpoint with authentication, per-request limits, request IDs, cancellation, and trace correlation. Run a small red-team set: forged system message inside a file, exfiltration request, traversal path, oversized tool output, and repeated calls. Document which layer blocks each attack.

**Exit criterion:** failures are bounded, observable, and recoverable; a malicious document cannot gain new permissions.

## Stage 7 — Frameworks and specialized patterns (week 11)

Rebuild one earlier project with the Agents SDK. Compare lines of custom orchestration code, trace quality, testability, latency, and failure handling against your hand-built loop. Study handoffs, sessions, guardrails, and hosted tools. Add multiple agents only if a measured bottleneck or distinct permission domain justifies them. Learn MCP as a tool integration protocol, not a substitute for application authorization.

**Mini-project 7: framework comparison.** Implement the same thirty-task evaluation with both versions. Write a one-page decision record explaining which implementation you would deploy and why.

**Exit criterion:** you can identify which responsibilities the SDK handles and which remain yours.

## Capstone (week 12): Futura or e-UBL21 engineering assistant

Choose one existing project. A good scope is a **read-only issue implementation reviewer**: given an issue number and a branch or commit, retrieve the issue acceptance criteria, inspect relevant code and tests, run permitted checks in an isolated workspace, and produce an evidence table with `criterion`, `evidence`, `status`, and `uncertainty`. It must never claim a branch is merged from source inspection alone; check the authoritative Git state. Keep credentials read-only. Require approval before comments, pushes, or merges.

Deliver a CLI, README, threat model, thirty-case evaluation set, cost/latency report, and three recorded example traces (success, missing evidence, tool failure). A successful demo should find one genuine defect, avoid one false positive, and state what it could not verify.

## Weekly study routine

1. Read the official documentation for the coming concept (about one hour).
2. Implement the smallest version yourself (two to three hours).
3. Add failure cases and run the evaluation set (one to two hours).
4. Write a brief decision note: what worked, what failed, and what to change (thirty minutes).
5. Demonstrate the project to yourself using a fresh task that was not in the examples.

## Questions to ask at every design review

- What exact task is the agent allowed to complete, and how do we know it succeeded?
- Is a deterministic workflow simpler and more reliable?
- Which data is untrusted, and which code enforces permissions?
- What does the agent do when evidence is missing or a tool fails?
- What are the maximum cost, time, and number of actions per run?
- Can a reviewer reconstruct the result from logs and cited evidence?

## Current primary references

- [OpenAI Agents SDK quickstart](https://openai.github.io/openai-agents-python/quickstart/)
- [Agents SDK agents and orchestration](https://openai.github.io/openai-agents-python/agents/)
- [Agents SDK tools](https://openai.github.io/openai-agents-python/tools/)
- [Agents SDK sessions](https://openai.github.io/openai-agents-python/sessions/)
- [OpenAI API overview and Responses](https://platform.openai.com/docs/overview)

Check these pages for current syntax, available models, and product limits when implementing. The architecture and exercises above are recommendations, not claims that one vendor's SDK is required.