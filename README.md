# AI engineering in Go: practical self-study course

All required examples and projects use Go. This course builds on your backend experience: explicit interfaces, context deadlines, HTTP/SQL clients, concurrency, tests and recoverable workflows. You do not need to learn another programming language to follow it.

The 18 stage folders correspond to M01-M18 in [AI-Roadmap.md](AI-Roadmap.md). Each course contains explanations, a worked Go example or review exercise, guided projects, failure cases, assessments and completion criteria. Source and tests are committed, so you can run them without reconstructing a program from copied snippets.

## Start here

Install Go 1.26 or newer to run all committed modules. The standard-library core targets Go 1.24; integrations declare their precise minimum versions in their own module files. See [VALIDATION.md](VALIDATION.md) for the actual compiler and checks used. Check `go version` before starting.

From the repository root:

```bash
go -C examples test ./...
go -C examples test -race ./...
go -C examples vet ./...
```

These tests use synthetic data, local HTTP servers and temporary files. They do not require an OpenAI key or incur model API charges. The first live model exercise is [Stage 1](Stage%201/Model%20and%20API%20fundamentals.md); it explains environment variables, account access and explicit live-call commands.

## Course index

| Stage | Go course | Estimated hours |
|---:|---|---:|
| 1 | [Model and API fundamentals](Stage%201/Model%20and%20API%20fundamentals.md) | 7 core; 2-4 optional |
| 2 | [Context engineering and memory](Stage%202/Context%20engineering%20and%20memory.md) | 8-10 |
| 3 | [AI architecture, specification and design](Stage%203/AI%20architecture%2C%20specification%20and%20design.md) | 8-12 |
| 4 | [Coding agents and verification-driven engineering](Stage%204/Coding%20agents%20and%20verification-driven%20engineering.md) | 10-12 |
| 5 | [Enterprise data and business context](Stage%205/Enterprise%20data%20and%20business%20context.md) | 8-10 |
| 6 | [RAG ingestion, embeddings and exact search](Stage%206/RAG%20ingestion%2C%20embeddings%20and%20exact%20search.md) | 12-16 |
| 7 | [Managed vector search and index operations](Stage%207/Managed%20vector%20search%20and%20index%20operations.md) | 10-14 |
| 8 | [Advanced retrieval, reranking and diagnostics](Stage%208/Advanced%20retrieval%2C%20reranking%20and%20diagnostics.md) | 10-14 |
| 9 | [Tool use and bounded agent loops](Stage%209/Tool%20use%20and%20bounded%20agent%20loops.md) | 10-14 |
| 10 | [Stateful workflows and recovery in Go](Stage%2010/Stateful%20workflows%20and%20recovery%20in%20Go.md) | 12-16 |
| 11 | [Model Context Protocol in Go](Stage%2011/Model%20Context%20Protocol%20in%20practice.md) | 10-14 |
| 12 | [Frameworks and multi-agent patterns](Stage%2012/Frameworks%20and%20multi-agent%20patterns.md) | 10-14 |
| 13 | [Evaluation, observability and regression engineering](Stage%2013/Evaluation%2C%20observability%20and%20regression%20engineering.md) | 12-16 |
| 14 | [Security, guardrails and permissions](Stage%2014/Security%2C%20guardrails%20and%20permissions.md) | 10-14 |
| 15 | [LLM gateway and AI governance](Stage%2015/LLM%20gateway%20and%20AI%20governance.md) | 8-12 |
| 16 | [Multimodal AI applications](Stage%2016/Multimodal%20AI%20applications.md) | 10-14 |
| 17 | [Serving, containers and cloud deployment](Stage%2017/Serving%2C%20containers%20and%20cloud%20deployment.md) | 14-20 |
| 18 | [Technical interviews and portfolio](Stage%2018/Technical%20interviews%20and%20portfolio.md) | 8-12 |

Stages are a learning sequence, not fixed calendar weeks. Introduce small tests and permission boundaries from the beginning; Stages 13-14 deepen those practices rather than postponing them.

## Required production AI competencies

The five technical requirements in the supplied AI Engineer Course image are explicit course outcomes. Follow the [coverage map and integrated assessment](PRODUCTION-AI-COMPETENCIES.md) alongside the stage lessons.

| Competency | Required stages | Evidence for completion |
|---|---|---|
| Production RAG pipeline design | 5-8, 13-14, 17 | Versioned ingestion, scoped retrieval, labeled relevance/groundedness results, freshness and rebuild recovery |
| Multi-agent orchestration | 9-10, 12 | Typed routing/supervision, isolated roles, durable recovery, global limits and a measured single-agent comparison |
| LLM observability, guardrails and evaluation loops | 13-15 | Correlated traces, enforceable policy, adversarial cases and a regression-to-rollback loop |
| MCP architecture and tool integration | 11, with 5, 9-10, 14 | Host/client/server architecture, typed discovery/calls, authenticated scope, error handling and backend integration |
| AI systems at production scale | 7, 10, 13-15, 17 | Declared service objectives, multi-replica load/failure evidence, shared quotas and recovery/runbooks |

Token consumption and cost are explicit requirements too: Stage 15 adds a Go usage ledger, per-operation/model comparisons, a Simple Banking worst-case monitoring/incident workload exercise, budget alerts/enforcement and provider billing reconciliation. Stages 1, 12, 13 and 17 introduce accounting and evaluate it under orchestration and load.

LangGraph and CrewAI are included as architecture comparison topics in Stage 12. Required implementations, labs and assessments use Go. Prompting and coding assistants remain useful supporting skills; course completion requires demonstrated system behavior. The image's career claims and company logos are not prerequisites, endorsements or verified job-market findings.

## Executable material

| Location | What it contains | Local command from repository root |
|---|---|---|
| [examples](examples/README.md) | Standard-library stage packages, CLI, HTTP service, fixtures and behavior tests | `go -C examples test -race ./...` |
| [integrations/mcp](integrations/mcp) | Official Go MCP server/client tests over in-memory transport and a separate stdio process | `go -C integrations/mcp test -race ./...` |
| [integrations/openai](integrations/openai) | Official Go model-client adapter with the same contract as raw HTTP; httptest fixture | `go -C integrations/openai test -race ./...` |
| [integrations/otel](integrations/otel) | Real Go OpenTelemetry SDK with in-memory exporter and parent-span checks | `go -C integrations/otel test -race ./...` |

Modules are intentionally separate. Running only the core tests does not test the three nested integration modules. Initial SDK tests download pinned Go modules and therefore need network/package access, but do not call a paid model or managed cloud service. Keep committed `go.mod` and `go.sum` files when reproducing a result.

The Go SDK is an API client, not an agent framework. You own orchestration, authorization, durable job state, idempotency, recovery, evaluation and budget limits. Stage 10 implements typed Go transitions; Stage 11 uses the official Go MCP SDK. [GO-MIGRATION.md](GO-MIGRATION.md) explains how the original syllabus's named libraries map to this Go learning path.

## Practical example

The required [Practical example — Simple Banking](Practical%20example/README.md) applies the entire Go learning path to one project. Its eight chapters cover grounded banking knowledge, MCP tools, asynchronous evidence, strong idempotency, cancellation races, continuous AI monitoring, failure detection, specialist investigation, controlled recovery, evaluations and token costs.

Start with synthetic data and a Go simulator, then connect actual banking services as they are implemented. Allow 48-72 hours beyond stage labs; missing banking-backend implementation and substantial troubleshooting require separate time.

## Employer-facing examples

Use the [runnable Simple Banking demonstration](Practical%20example/EMPLOYER-DEMO.md) to reproduce incident detection, cancellation replay, stale-event handling, scoped evidence, model failure and token-budget behavior. The default is fully offline; optional real inference uses the existing Go model client.

Every stage now has a worked investigation in the [example workbook](Practical%20example/EXAMPLE-WORKBOOK.md), with source/tests, failure exercises, evidence to present and explicit limits. The [example quality standard](Practical%20example/EXAMPLE-STANDARD.md) defines the expected depth. Review [measured results](Practical%20example/MEASURED-RESULTS.md) and [design decisions](Practical%20example/DESIGN-DECISIONS.md) before making portfolio claims.

## Supporting capstones

- [Operational company brain](Capstones/Operational%20company%20brain.md): optional generic extension for a second business workflow. Allow 32-52 additional hours if undertaken separately.
- [Simple Banking implementation reviewer](Capstones/Simple%20Banking%20reviewer.md): supporting read-only issue/code/test/integration exercise. Its 16-24-hour scope can be reused within the practical section instead of counted twice.

Plan roughly 230-330 hours for the stage courses and required Simple Banking practical work, excluding the optional generic capstone, missing banking-backend implementation and major troubleshooting. Advance when you can demonstrate the completion criteria. Keep blocked integrations marked with their concrete reason rather than inventing measurements.

## Study method and implementation layout

Read the explanation, predict behavior, run the committed tests, then implement the guided extension. The small examples teach a mechanism; they are not complete capstone applications. Work under the relevant `examples/stageXX` package or create a separate stage `lab/` Go module. Keep reusable application interfaces small: model adapter, source repository, retriever, tool dispatcher, workflow store, action executor and evaluation runner.

Prefer `cmd/` for executables and `internal/` for application internals. Use `context.Context` at blocking boundaries, explicit error categories, table-driven tests, `httptest`, `t.TempDir` and the race detector for shared state. A context is cooperative cancellation; a goroutine is not a resource budget; a mutex protects one process, not a replicated deployment.

For every stage, retain fixture/data version, reviewed commit, toolchain/dependencies, command/request, actual result, interpretation and limitation. For comparisons, keep per-case results against the same baseline. Your progress states can be not started, in progress, demonstrated or blocked. Authoring checks are not your own course completion.

## Runtime configuration and live exercises

Use synthetic records and local fake services until an exercise explicitly needs live integration. A live OpenAI call needs a usable key/model permission and API credit/billing; a listed key alone proves neither. Keep credentials in runtime environment or a secret manager, never source files, prompts, screenshots or traces. Exclude `.env` files, build outputs and unredacted results from Git.

Embedding generation, managed vector search, remote MCP authentication, real vision/audio perception, distributed SQL/queue recovery and cloud deployment are separate integration exercises. You may use documented externally hosted models from Go; you do not need to install a training/runtime ecosystem to learn the required programming path.

The included HTTP service command uses a deterministic fake. Its tests verify HTTP boundaries, not model quality. The workflow file store demonstrates local POSIX checkpoint mechanics, not distributed exactly-once execution. Read [VALIDATION.md](VALIDATION.md) before interpreting a passing test as an end-to-end guarantee.

## Completion standard

Explain which source supports a claim, which code enforces a permission, what proves an action completed and how a failed or uncertain run recovers. Show a grounded success, honest missing-evidence response and controlled failure. The portfolio is a reproducible Go system whose behavior and limits you understand.
