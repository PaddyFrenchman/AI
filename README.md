# AI engineering: practical self-study course

A complete course sequence for an experienced software engineer learning to design, build, evaluate and deploy AI applications. The 18 folders map directly to M01-M18 in [AI-Roadmap.md](AI-Roadmap.md). Stage 1 retains the original Model and API fundamentals course, now in its own folder.

Prepared 19 November 2026. Use synthetic data throughout the labs. The courses teach one connected system: a grounded company-knowledge assistant with a governed access-request workflow. A second capstone applies the same components to reviewing Futura or e-UBL21 issue implementations.

## Course index

| Stage | Course | Estimated hours |
|---:|---|---:|
| 1 | [Model and API fundamentals](Stage%201/Model%20and%20API%20fundamentals.md) | 7 core; optional 2-4 |
| 2 | [Context engineering and memory](Stage%202/Context%20engineering%20and%20memory.md) | 8-10 |
| 3 | [AI architecture, specification and design](Stage%203/AI%20architecture%2C%20specification%20and%20design.md) | 8-12 |
| 4 | [Coding agents and verification-driven engineering](Stage%204/Coding%20agents%20and%20verification-driven%20engineering.md) | 10-12 |
| 5 | [Enterprise data and business context](Stage%205/Enterprise%20data%20and%20business%20context.md) | 8-10 |
| 6 | [RAG ingestion, embeddings and exact search](Stage%206/RAG%20ingestion%2C%20embeddings%20and%20exact%20search.md) | 12-16 |
| 7 | [Managed vector search and index operations](Stage%207/Managed%20vector%20search%20and%20index%20operations.md) | 10-14 |
| 8 | [Advanced retrieval, reranking and diagnostics](Stage%208/Advanced%20retrieval%2C%20reranking%20and%20diagnostics.md) | 10-14 |
| 9 | [Tool use and bounded agent loops](Stage%209/Tool%20use%20and%20bounded%20agent%20loops.md) | 10-14 |
| 10 | [Stateful workflows and LangGraph](Stage%2010/Stateful%20workflows%20and%20LangGraph.md) | 12-16 |
| 11 | [Model Context Protocol in practice](Stage%2011/Model%20Context%20Protocol%20in%20practice.md) | 10-14 |
| 12 | [Frameworks and multi-agent patterns](Stage%2012/Frameworks%20and%20multi-agent%20patterns.md) | 10-14 |
| 13 | [Evaluation, observability and regression engineering](Stage%2013/Evaluation%2C%20observability%20and%20regression%20engineering.md) | 12-16 |
| 14 | [Security, guardrails and permissions](Stage%2014/Security%2C%20guardrails%20and%20permissions.md) | 10-14 |
| 15 | [LLM gateway and AI governance](Stage%2015/LLM%20gateway%20and%20AI%20governance.md) | 8-12 |
| 16 | [Multimodal AI applications](Stage%2016/Multimodal%20AI%20applications.md) | 10-14 |
| 17 | [Serving, containers and cloud deployment](Stage%2017/Serving%2C%20containers%20and%20cloud%20deployment.md) | 14-20 |
| 18 | [Technical interviews and portfolio](Stage%2018/Technical%20interviews%20and%20portfolio.md) | 8-12 |

Study in order. Stages 3-4 establish architecture/specification habits used in all later implementations; Stages 13-14 deepen evaluation and security that should already be present in small form from Stage 1. These are learning stages, not fixed calendar weeks.

## Capstones

- [Operational company brain](Capstones/Operational%20company%20brain.md): 24-40 additional hours; combines documents, business data, governed actions, multimodal input, evaluation and a deployed service.
- [Futura or e-UBL21 implementation reviewer](Capstones/Futura%20or%20e-UBL21%20reviewer.md): 16-24 additional hours; a read-only review assistant that distinguishes code, test evidence, integration and issue/PR status.

The combined planning range is approximately 220-310 hours, including both capstones and excluding optional extensions or major troubleshooting. At 6-8 hours per week, roughly 7-12 months is a reasonable starting plan. Existing experience and demonstrated completion matter more than dates.

## How to learn with this repository

Each course provides prerequisites, explanations, worked examples, a guided project, failure cases, assessment guidance and completion criteria. Save your implementations under that stage's `lab/` directory. A course's short example demonstrates one mechanism; the guided project integrates it with the earlier stages.

For every lesson, write a prediction before running the experiment. Afterwards record what happened, which evidence supports it and what remains unknown. When a result differs from your prediction, inspect the boundary that could explain it before changing several parameters at once.

Use four explicit activity states in your own progress log: not started, in progress, demonstrated, and blocked with a specific reason. Do not count authoring-time example checks as your own completion. [VALIDATION.md](VALIDATION.md) states what was checked while preparing the course and what still needs real model/cloud execution.

## Environment and dependency conventions

Use Python 3.12 for the provided examples unless a stage documents another requirement. Create an isolated environment per stage or compatible integration project. Keep dependency lockfiles and record model, embedding, corpus and configuration versions. Package versions drift; reproduce the tested configuration first, then upgrade through the evaluation gates.

The core local mechanics often use only the standard library. Integration exercises add Pydantic/httpx, FAISS, Sentence Transformers, Qdrant, LangGraph, MCP, FastAPI and OpenTelemetry where relevant. You do not need a GPU to begin. Embedding model downloads and managed services are separate integration steps.

Stage 11 deliberately uses the official MCP SDK v1 FastMCP compatibility track, with a migration exercise; do not mix its imports with current v2 or standalone FastMCP examples. The version distinction is explained in that course.

Before committing lab work, exclude virtual environments, bytecode, `.env` files, credentials and unredacted results. Commit synthetic fixtures, tests, configuration without secrets and curated/redacted evidence. Keep API keys in runtime configuration; never put them in prompts, screenshots, traces or Git history.

## A connected implementation plan

Use the same fictional two-tenant company through the stages. Begin with a summary/triage CLI, add bounded context and business records, then ingestion and retrieval. Build the tool controller, a resumable approval workflow and MCP integration. Compare frameworks before choosing one. Add deeper evaluation, security, gateway policy and multimodal requests, then serve and deploy the result.

Keep interfaces small: model adapter, source repository, retriever, tool dispatcher, workflow store, action executor and evaluation runner. Avoid one framework-specific object becoming the only representation of every concept. Reuse behavior contracts while allowing stage-specific experiments to remain independent.

The permission invariant remains constant: authenticated application state controls data/action access; generated text proposes an interpretation or action. The evidence invariant remains constant: distinguish a statement from a source fact, a proposed tool call from execution, and a completed local test from a deployed behavior.

## Evidence to retain

For each stage, keep the task/fixture, exact revision/configuration, command or request, actual outcome, relevant redacted trace, interpretation and limitation. For comparisons, retain per-case results against the same baseline, not only an average or a screenshot of the best run.

A useful learning note is one page: what you intended, what you built, one failure you reproduced, how you diagnosed it, the measured trade-off and the next justified change. Evaluation datasets need versioned labels and a held-out subset; do not edit expectations to make a candidate appear better.

## Costs and live work

Most boundary exercises can run locally. Live model calls, embedding downloads and cloud deployments are explicitly identified in the courses and can require accounts, network access and charges. Select current supported model IDs and set a small experiment budget before running them. Do not invent results when an integration is blocked.

Creating these course documents does not deploy services, call paid models or send messages to others. Those are learner-run exercises. Keep real repositories read-only in the reviewer capstone unless you separately authorize a write workflow.

## Working glossary

| Term | Meaning in this course |
|---|---|
| Model | Component generating candidate outputs from context |
| Workflow | Application-defined sequence/graph of states and transitions |
| Agent | System allowing a model to choose bounded actions and use observations |
| Context | Information actually visible to a model request |
| Memory | Retained information with explicit ownership, lifetime and provenance |
| RAG | Retrieval of evidence before grounded generation |
| Embedding | Model-defined vector representation used for similarity |
| Tool | Typed, authorized application operation proposed/invoked through a contract |
| Checkpoint | Saved workflow execution state; not an external transaction guarantee |
| Evaluation | Measurement of behavior against explicit expectations/evidence |
| Trace | Linked record of observable operations in a run |
| Guardrail | A behavioral/output control that complements authorization |
| Unknown outcome | Execution/usage cannot yet be confirmed; reconcile before assuming failure |

Use the stage assessments to explain these distinctions in your own words. The portfolio goal is a reproducible system whose behavior and limits you understand.
