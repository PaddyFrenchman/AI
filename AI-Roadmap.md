# AI Engineering: a Practical Roadmap

Prepared and expanded 19 November 2026 for an experienced backend engineer. This replaces `AI-Agent-Roadmap.md`: the scope now includes the AI engineering topics in the supplied Global Dev Experts **AI Engineer Course Syllabus**, while retaining the original agent exercises and applying them to Simple Banking in the dedicated practical section.

**Planning estimate:** approximately 230-330 hours for the detailed stage courses and required Simple Banking practical example. At 6-8 hours per week, plan roughly 7-13 months and adjust using the completion criteria. The previous 10-12-week estimate covered a narrower introduction to agents. Advance by demonstrating the completion criteria, rather than by calendar dates. This is a self-study plan, not a claim of equivalence to the provider's instruction, assessment, certificate, or career services.

The detailed courses are organized as `Stage 1` through `Stage 18`, matching modules M01-M18. Start with the [course index](README.md). The required [Simple Banking practical example](Practical%20example/README.md) integrates the modules; [supporting capstones](README.md#supporting-capstones) provide repository review and an optional generic extension.

## How to use this roadmap

Work through modules M01-M18 in order. Introduce tests, security boundaries, and basic traces in the first exercise; the later modules deepen them. Each module has a practical deliverable and a way to check understanding. Keep a learning log containing a hypothesis, experiment, result, failure example, and next decision.

Go is the required implementation language throughout the course. Use Go structs/interfaces, `encoding/json`, `net/http`, `context`, `testing`/`httptest`, `database/sql`, typed workflow transitions, the official MCP Go SDK and OpenTelemetry Go. Start with explicit HTTP, then compare the official OpenAI Go client. No secondary programming language is required.

The original syllabus names particular implementations such as LangGraph, FastMCP, Pydantic, FastAPI and FAISS. The revised course teaches their underlying workflow, protocol, validation, serving and retrieval concepts through Go implementations; it does not claim hands-on training in those named libraries. See [GO-MIGRATION.md](GO-MIGRATION.md) for the exact mapping and scope.

An **agent** lets a model choose actions, observe tool results, and revise its approach toward a bounded goal. A **workflow** follows application-defined transitions. A **RAG system** retrieves evidence to ground generation; it does not necessarily need an agent. Application code owns permissions, durable state, validation, recovery, and stopping conditions. A prompt is not an authorization boundary.

## Syllabus comparison and coverage map

Source: `GDE_AI_Engineer_Syllabus.pdf`, supplied by Patrick; PDF pages below count the cover as page 1. The technical topics occupy pages 11-18; the integrated course project is on page 10. The original roadmap was reviewed at commit `6f570d04163c9749b7bc9f60f78de5ca5ee4c954` in `PaddyFrenchman/AI`.

**Original coverage** means: covered = a substantial exercise already existed; partial = related concepts appeared but named techniques or practical verification were missing; missing = no meaningful learning activity. The last column identifies where the revised plan explicitly teaches and exercises each topic. These are curriculum coverage judgments, not evidence that the learner has completed the work.

| Syllabus topic | PDF page | Original coverage | Revised coverage and evidence to produce |
|---|---:|---|---|
| Prompt Engineering and Model Behavior | 11 | Partial | M01: instruction hierarchy, role and few-shot experiments, sampling/budget report |
| LLM APIs and Model Integration | 11 | Partial | M01: raw HTTP, SDK, streaming, replaceable provider adapters |
| Structured Outputs and Validation | 11 | Partial | M01: typed output validation; M06: the RAG/exact-search exercise actually listed under this heading |
| Context Engineering and Prompt Architecture | 11 | Partial | M02: context budgets, compaction, progressive disclosure, caching experiment |
| Coding Agents and Project Configuration | 12 | Missing | M04: investigation, instruction files, skills, subagents, hooks, debugging and review |
| Spec-Driven Development | 12 | Partial | M03-M04: incomplete repository, implementation specifications, reference behavior |
| Verification-Driven Loop Engineering | 12 | Partial | M04 and M13: predeclared gates, bounded improvement loop, regression and rollback |
| Enterprise Data and Business Context Integration | 13 | Partial | M05: permission-aware joins of SQL/API data, documents, and runtime context |
| RAG Architecture and Document Ingestion | 13 | Partial | M06: parser and chunking comparison, ingestion lifecycle, grounded answers |
| Embeddings and Vector Search | 13 | Partial | M06: dimensions, normalization, metrics, exact Go kNN and retrieval tuning |
| Managed Vector Search | 13 | Missing | M07: managed cloud index, HNSW, mappings, scalable ingestion and operations |
| Advanced Retrieval and Reranking | 14 | Partial | M08: metadata filters, hybrid search, reciprocal rank fusion, rewriting and reranking |
| RAG Quality and Retrieval Diagnostics | 14 | Partial | M08 and M13: separate retrieval, context-selection and generation failures |
| Tool Use and Function Calling | 14 | Covered | M09: complete validated tool round trip, error handling, truthful action status |
| Agent Loops and ReAct | 14 | Covered | M09: plan/act/observe/revise, feedback, bounded recovery, looping diagnostics |
| Stateful Workflow Orchestration | 15 | Partial | M10: Go typed state, transitions, checkpoints, approval and crash recovery |
| Model Context Protocol (MCP) | 15 | Partial | M11: official Go MCP server/client, discovery, contracts, transport and authentication lab |
| Multi-Agent Patterns | 15 | Partial | M12: router, supervisor, specialists, delegation, handoff and cost comparison |
| AI System Architecture | 15 | Partial | M03 and capstone: boundaries, interfaces, data flows, state and measurable constraints |
| Design-Driven Development | 16 | Partial | M03-M04: interfaces and design before code, conformance review afterward |
| Multimodal AI Applications | 16 | Missing | M16: text, visual and audio inputs, provenance and user experience evaluation |
| AI Observability and Tracing | 16 | Covered | M13: model/retrieval/tool/workflow spans, session attribution and failure forensics |
| AI Evaluation and Regression Testing | 16 | Partial | M13: golden sets, reference metrics, judge calibration and production sampling |
| AI Security and Guardrails | 17 | Partial | M14: injection, confused deputy, permission-aware retrieval, PII and fail-closed policies |
| LLM Gateway and AI Governance | 17 | Missing | M15: centralized keys, quotas, provider policy, audit and controlled migration |
| LLM Serving and API Design | 17 | Partial | M17: Go net/http/struct validation, streaming, bounded goroutine concurrency, queues and backpressure |
| Containers and Public-Cloud Deployment | 17 | Missing | M17: Docker, secrets, reproducible builds, cloud IAM and live verification |
| AI Engineering Technical Interview Preparation | 18 | Missing | M18: architecture, debugging, trade-offs, recorded explanations and portfolio |

**Source inconsistency:** page 11 labels one row "Structured Outputs and Validation", but its bullets describe RAG, embeddings, vector databases, kNN, named retrieval libraries/services, and document Q&A. This roadmap covers both the heading's natural subject in M01 and every listed retrieval subject in M06-M08.

## Production AI competency requirement

The [production competency map](PRODUCTION-AI-COMPETENCIES.md) makes production RAG, multi-agent orchestration, observability/guardrails/evaluation loops, MCP architecture/tool integration and production scaling mandatory demonstrated outcomes. Use its evidence checklist throughout M06-M17 and as a release gate for the required Simple Banking practical example. M12 includes a conceptual LangGraph/CrewAI comparison, implemented through Go orchestration exercises.

These requirements deepen existing stages rather than add a nineteenth stage. The Simple Banking practical section budgets 48-72 additional hours beyond stage labs, including its integrated load/failure assessment; missing bank-backend implementation requires separate time. Keep simulated results distinct from deployed measurements.

## Setup and evidence conventions

- Use the committed Go modules, CLI entry points, `go.mod`/`go.sum`, table-driven tests and `.env.example` without credentials. Pin actual dependency versions when implementing; verify API features, model availability, prices, and cloud limits at that time.
- Start with one public-cloud model API, then compare a second provider or a local Ollama endpoint through a replaceable adapter. Check structured-output and tool support rather than assuming compatibility.
- Set a small model budget, maximum run duration, and token/tool-call limits. Use synthetic company records and a small fixture repository for the labs.
- Suggested layout: `cmd/`, `internal/models/`, `internal/context/`, `internal/retrieval/`, `internal/agent/`, `internal/tools/`, `internal/workflows/`, `internal/api/`, `tests/`, `evals/`, `fixtures/`, `infra/`, and `docs/decisions/`.
- Store machine-checkable results in `evals/results/` and short explanations in `docs/learning/`. Record commit, dataset, prompt, model, embedding and configuration versions. Redact credentials and personal data from traces.
- Freeze a small evaluation set before tuning. Separate development cases from held-out cases. Do not treat one successful demonstration as proof of reliability.

## M01 - Prompt engineering, model APIs, and structured outputs

**Stage 1 course:** [Model and API fundamentals](Stage%201/Model%20and%20API%20fundamentals.md) - lessons, runnable examples, failure labs and assessment.

**Learn**

- System and role prompting, instruction hierarchy, delimiters, structured prompt patterns, and few-shot examples. Separate application instructions from quoted user or retrieved content.
- Context windows, input/output token accounting, output budgets, temperature and top-p where supported. Change one variable at a time and measure behavior across repeated runs; low temperature does not guarantee identical results.
- Authentication, message roles, request/response structure, raw HTTP requests versus SDK abstractions, public-cloud integration, streaming events, cancellation, timeouts and transient failures.
- Provider adapters that isolate request formats, streaming, usage reporting, errors and capability differences. Compare model behavior rather than only SDK syntax.
- Schema-constrained outputs, JSON Schema, explicit Go JSON/field validation, required fields, enums and semantic checks. Distinguish malformed output, refusal, truncation, unsupported evidence and valid-but-wrong data.

**Mini-project 1, retained: issue triage CLI.** Start with five fictional GitHub issues and expand to at least ten, including ambiguous cases. Classify bug/feature/question and return `{classification, rationale, source_ids}`. Make one raw HTTP call and an equivalent SDK call. Add streaming and route the same task through two model adapters. Compare zero-shot with few-shot prompts and supported sampling controls; report validity, correctness, latency and estimated cost.

**Completion criteria:** reject malformed or semantically invalid responses without inventing fields; handle a truncated response and API failure; explain exactly where instructions, untrusted text, model output and trusted state enter the application. Document which features each adapter supports.

## M02 - Context engineering and memory

**Stage 2 course:** [Context engineering and memory](Stage%202/Context%20engineering%20and%20memory.md).

**Learn**

- Treat context as a finite budget shared by instructions, user input, history, retrieved passages, tool results and output allowance.
- Conversation history selection, summarization and compaction; preserve unresolved tasks, source identifiers and constraints, and test information lost during summarization.
- Progressive disclosure: load tool descriptions, files or document sections only when needed. Dynamically assemble context from the user, task, business rules, retrieval and runtime state.
- Stable ordering of reusable context, prompt caching eligibility and invalidation, and measurement of actual cache usage where the provider exposes it.
- Separate durable application state and user preferences from model-visible context. Attach provenance, freshness and deletion/retention rules to memory.

**Lab:** extend the triage CLI into a twenty-turn conversation with a fixed context budget. Compare full history, recent-history selection and a summary plus selected evidence. Add a stable prompt prefix, change its order, and measure cache behavior without assuming a hit. Keep one critical constraint only in early history to expose compaction mistakes.

**Completion criteria:** fit the budget without silently dropping required constraints; reproduce the exact context assembled for a run; demonstrate that durable permissions and action state survive removal from model context.

## M03 - AI architecture, specification and design before implementation

**Stage 3 course:** [AI architecture, specification and design](Stage%203/AI%20architecture%2C%20specification%20and%20design.md).

**Learn**

- Translate a concrete business requirement into system boundaries, components, interfaces and data flows. Choose explicitly between a deterministic workflow, a finite-state system, RAG, and an autonomous loop.
- Decide which facts come from structured data, retrieved documents or tools, and where state, memory, context assembly and orchestration live.
- Define reliability, security, observability, evaluation, latency and cost constraints before implementation. Record trade-offs and rejected alternatives.
- Spec-driven development: acceptance criteria, data contracts, error behavior and reference outputs sufficiently clear for a human or coding agent to implement.
- Design-driven development: design components and interfaces first, derive an implementation plan, and review the result against architecture and requirements.

**Lab:** design an internal SaaS-access request workflow. It must combine a policy document with employee/team data, recommend an outcome, obtain approval where required, and execute a mock access change. Produce a component/data-flow diagram, state-transition table, typed contracts, permission matrix, threat assumptions and acceptance tests. Start from an intentionally incomplete fixture repository with missing ingestion, approval and action handlers.

**Completion criteria:** a second implementer could build the missing handlers from the specification; every acceptance criterion maps to a test or evaluation; the design identifies authorization enforcement and every side-effect boundary.

## M04 - Coding agents and verification-driven engineering

**Stage 4 course:** [Coding agents and verification-driven engineering](Stage%204/Coding%20agents%20and%20verification-driven%20engineering.md).

**Learn**

- Use coding agents to investigate a codebase before modifying it: ask for entry points, dependencies, invariants, evidence paths and unresolved questions.
- Project instruction files such as `AGENTS.md`, reusable skills, narrowly scoped subagents and hooks. Distinguish guidance from enforcement; test hooks separately from prompt instructions.
- Large-codebase navigation, defect diagnosis, focused refactoring, test generation and code review. Inspect generated code and ensure tests check behavior rather than copying implementation assumptions.
- Rebuild the incomplete repository from M03 using focused implementation prompts, architecture constraints and reference behavior.
- Verification-driven loops: define quality gates first, then build, test, evaluate, compare and improve. Bound iterations, time and cost; optimize prompts, tools, context, retrieval and workflows against measured failures. Keep regression checks and a rollback point.

**Lab:** write project instructions and one reusable investigation skill, configure a test hook, then use a coding agent to implement one missing component. Run a separate scoped reviewer/subagent experiment. Introduce a deliberate defect and one misleading repository instruction. Log each iteration's change, test/evaluation evidence, budget and decision; stop when the gate passes or the budget expires.

**Completion criteria:** demonstrate a useful generated test, a caught regression, a review finding you independently verified, and rollback of a failed change. Compare behavior with the specification and reference implementation. Explain which instructions were advisory and which restrictions were enforced by tools or code.

## M05 - Enterprise data and business context integration

**Stage 5 course:** [Enterprise data and business context](Stage%205/Enterprise%20data%20and%20business%20context.md).

**Learn**

- Enrich requests from databases, APIs, authenticated user context and current system state. Combine structured records with retrieved documents without blurring their provenance.
- Validate integrated schemas, identifiers, time zones, units, timestamps and version/freshness information. Resolve missing or conflicting information explicitly.
- Ground a decision across multiple sources and cite the source of each material fact. Enforce business-data access outside the model.

**Lab:** create synthetic employee, team, application and approval tables in PostgreSQL plus a mock operational API. Combine a policy passage, an employee record and application inventory to prepare an access recommendation. Use parameterized, bounded queries and application-selected read tools. Run the same request as two users with different permissions.

**Completion criteria:** each decision fact has a traceable source and timestamp; invalid records are rejected or marked uncertain; unauthorized records never enter the model context; an unavailable API does not become a fabricated business fact.

## M06 - RAG ingestion, embeddings and exact vector search

**Stage 6 course:** [RAG ingestion, embeddings and exact search](Stage%206/RAG%20ingestion%2C%20embeddings%20and%20exact%20search.md).

**Learn**

- Build the full pipeline: load and parse enterprise PDFs/Markdown, extract text and metadata, chunk, embed, store, retrieve, assemble context, generate and validate citations.
- Compare fixed-size, recursive, sentence-aware, semantic and overlapping chunking. Preserve document identity, page/section, version, permissions and ingestion time. Handle duplicate documents, updates, deletion and parsing failures.
- Embedding models, vector dimensions, normalization, cosine similarity, dot product and Euclidean distance. Keep embedding model/version and index dimensions consistent.
- Build an exact k-nearest-neighbour baseline in Go and obtain real embeddings through a documented HTTP API, including an externally served open-source model if chosen. Compare with keyword retrieval before adding infrastructure.
- Explain brute-force search cost as document count and dimensions grow. Tune top-k, chunk size, overlap and similarity thresholds against labeled questions, rather than arbitrary defaults.

**Mini-project 3, retained and expanded: project documentation question-answerer.** Index architecture notes and issue descriptions. Compare keyword search with exact vector search on at least twenty questions. Include missing evidence, conflicting document versions, paraphrases and exact identifiers. Return citations or "not established"; prefer explicitly authoritative versions when they disagree. Compare the five chunking strategies on the same corpus and report retrieval quality, ingestion time, context size and answer support.

**Completion criteria:** changing or deleting a document changes retrieval on the next ingestion cycle; every cited passage supports the associated claim; explain normalization and metric choices; diagnose one poor result by inspecting retrieved chunks before changing the prompt.

## M07 - Managed vector search and index operations

**Stage 7 course:** [Managed vector search and index operations](Stage%207/Managed%20vector%20search%20and%20index%20operations.md).

**Learn**

- Move from a local exact index to a managed public-cloud vector search service. Study HNSW approximate nearest-neighbour search and its recall, latency, memory and indexing trade-offs.
- Define index mappings, vector fields, document metadata and permission filters. Plan scalable batched ingestion, retries, idempotent updates and failed-item handling.
- Operate the index: authentication, capacity, monitoring, backups or source-based rebuilds, reindexing, embedding migrations and safe index switching.

**Lab:** ingest the M06 corpus into one managed service, using a small budget and synthetic data. Compare approximate retrieval with the exact Go baseline. Vary supported HNSW search/index parameters and record recall@k and latency. Simulate a partial ingestion failure, then change embedding dimensions using a separate index and controlled cutover.

**Completion criteria:** produce repeatable ingestion and rebuild procedures; explain measured recall loss; demonstrate filter correctness and a recoverable failed batch; document cloud resource teardown. A local HNSW experiment is useful preparation but does not complete the managed-cloud objective.

## M08 - Advanced retrieval, reranking and diagnostics

**Stage 8 course:** [Advanced retrieval, reranking and diagnostics](Stage%208/Advanced%20retrieval%2C%20reranking%20and%20diagnostics.md).

**Learn**

- Metadata filtering and hybrid lexical/semantic retrieval. Combine rankings using reciprocal rank fusion; distinguish rank fusion from mixing incompatible raw scores.
- Query rewriting that preserves identifiers and intent, broad candidate retrieval, and relevance reranking before final context selection.
- Separate retrieval failures from context-selection failures and generation failures. Inspect whether a source was indexed, retrieved, filtered, reranked, included and correctly used.
- Evaluate context relevance, groundedness, faithfulness and completeness. Establish retrieval baselines and regression gates, and compare quality, latency, cost and implementation complexity.

**Lab:** add metadata filters, a lexical branch, reciprocal rank fusion, rewriting and a reranker to M06-M07 one change at a time. Freeze at least thirty questions with relevant-source labels, including conflicting sources and unanswerable questions. Report recall@k and a ranking metric such as MRR or nDCG, plus citation support, answer completeness, p50/p95 latency and cost.

**Completion criteria:** identify at least one failure in each pipeline layer from traces; justify whether reranking improves held-out results enough to pay for its overhead; prove that filtering does not expose forbidden documents; retain the simpler baseline if it wins.

## M09 - Tool use, function calling and agent loops

**Stage 9 course:** [Tool use and bounded agent loops](Stage%209/Tool%20use%20and%20bounded%20agent%20loops.md).

**Learn**

- Tool schemas/descriptions, selection, dispatch, typed arguments, validation and tool-call/result identifiers. Follow the complete model proposal, application validation, execution, observation and next-model-call round trip.
- Plan, act, observe and revise (ReAct-style control), external feedback, bounded autonomy and fallback paths. Inspect observable decisions and outcomes; do not depend on hidden model reasoning.
- Allowlisted tools, idempotency, deadlines, retry classification, output-size limits and safe error reporting. Distinguish an empty result from a failed tool and an uncertain write from a confirmed failure.
- Maximum turns, tool calls, time and spend; detect repeated ineffective calls, silent looping and confident failure. Measure tool-choice quality and loop efficiency.

**Mini-project 2, retained: read-only repository assistant.** Implement the loop yourself with only `list_files`, `read_file` and `search_text` over a fixture repository. Locate a feature with file/line evidence. Deny traversal, secret reads and access outside the root. Add an absent answer and a broken tool response. Implement the controller and contracts directly in Go; verify boundary behavior with scripted model proposals and HTTP fixtures before live model trials.

**Completion criteria:** trace two tool calls end to end; invalid names and arguments fail safely; repeated calls terminate within budget; final reporting separates completed, blocked, rejected, recommended and failed actions, with "unknown outcome" where execution cannot be confirmed.

## M10 - Stateful workflows and recovery in Go

**Stage 10 course:** [Stateful workflows and recovery in Go](Stage%2010/Stateful%20workflows%20and%20recovery%20in%20Go.md).

**Learn**

- Go typed state and transition functions, canonical action digests, conditional transitions and durable checkpointing. Compare the graph with a deterministic state machine and the M09 autonomous loop.
- Approval gates, interrupts, resumable execution and explicit action status. Persist approvals against a concrete proposed action and invalidate approval if its material parameters change.
- Continue safely after approval or rejection; implement fallbacks, termination, cancellation and failure recovery. Use idempotency and reconciliation when a crash occurs after a side effect but before its checkpoint.

**Mini-project 4, retained: draft-only GitHub issue assistant.** Read an issue and local files, then generate an implementation plan, suggested tests and a draft comment in local Markdown. Represent drafting, pending approval, rejection and completion as explicit graph states. Exercise posting only against a local mock service; keep real publishing behind a separately authorized action.

**Lab extension:** implement M03's SaaS-access workflow using the same graph skills. Test rejection, changed parameters, duplicate requests, a malicious instruction in an issue, restart while awaiting approval, and crash immediately after the mock action.

**Completion criteria:** resume without duplicating the action; show rejection prevents execution; distinguish proposed from completed work; compare workflow/state-machine/agent designs using the same acceptance cases.

## M11 - Model Context Protocol in practice

**Stage 11 course:** [Model Context Protocol in practice](Stage%2011/Model%20Context%20Protocol%20in%20practice.md).

**Learn**

- MCP client/server architecture, capability discovery and tool invocation. Understand tools and, where useful, resources and prompts as distinct capabilities.
- Build an MCP server using the official Go SDK and typed contracts around the existing repository and synthetic business-data tools. Connect a standalone client and an agent/coding environment.
- Compare local stdio with a supported remote HTTP transport; study authentication, identity propagation, timeouts, retries and error handling. Verify current transport/authentication guidance when implementing.
- Enforce authorization at the server and underlying data/action layers. Tool discovery is not permission to execute an action.

**Lab:** expose `search_documents` and `get_access_request` through the Go MCP server; invoke them from a separate client and from the workflow. Test malformed arguments, an unauthorized identity, unavailable server, expired authentication and an incompatible contract version. Trace the request through client, server and backend API/database.

**Completion criteria:** demonstrate discovery and typed invocation; distinguish transport failures from tool errors; document which calls can be retried safely; show that attaching another client does not bypass data permissions.

## M12 - Frameworks and multi-agent patterns

**Stage 12 course:** [Frameworks and multi-agent patterns](Stage%2012/Frameworks%20and%20multi-agent%20patterns.md).

**Learn**

- Compare raw HTTP with the official OpenAI Go client behind the same Go controller. Implement sessions, handoffs, guardrails, hosted-tool policy and tracing in application code; a model SDK is not an orchestration engine.
- Supervisor, router, specialist, delegation and handoff patterns. Use distinct specialist roles or permission domains only when benefits justify coordination.
- Context isolation, shared-state ownership, typed cross-agent contracts, result aggregation, disagreement handling and provenance across agents.
- Reliability, latency, observability and cost trade-offs, including compounded errors, duplicated work, cancellation and overall budgets.

**Mini-project 7, retained and expanded: framework comparison.** Run the same thirty-task evaluation on the custom loop and SDK version. Then compare one agent with a bounded researcher/reviewer arrangement, using a router or supervisor. Demonstrate delegation and a handoff, and return a schema-validated result with evidence identifiers. Keep credentials and context isolated by role.

**Completion criteria:** compare quality, code complexity, testability, latency and spend; demonstrate a failed specialist and conflicting results; explain what the framework owns and what remains application responsibility. Write a one-page deployment decision even if the single-agent solution wins.

## M13 - Evaluation, observability and regression engineering

**Stage 13 course:** [Evaluation, observability and regression engineering](Stage%2013/Evaluation%2C%20observability%20and%20regression%20engineering.md).

**Learn**

- Golden datasets, reference-based metrics, structured rubrics and LLM-as-judge evaluation. Calibrate judges against human labels, test order/verbosity bias and avoid judging solely with the same prompt that generated the answer.
- Evaluate schema validity, semantic correctness, relevance, groundedness, faithfulness, completeness, safety, tool choice/arguments and workflow transitions. Combine deterministic assertions with qualitative scoring.
- Offline baselines, held-out regression checks and redacted production sampling. Record repeated runs and uncertainty; model outputs are not guaranteed to be deterministic.
- Trace model, retrieval, context selection, tool and workflow activity with parent/child spans and correlation IDs across sessions and users. Attribute token use, cost, retries, latency and failures to individual operations.
- Use traces for failure forensics; avoid logging secrets or unnecessary personal information. Build quality gates before attempting further optimization.

**Mini-project 5, retained: agent regression harness.** Run at least thirty fixed tasks against the repository and document assistants, plus held-out cases. Include straightforward, ambiguous, adversarial, missing-evidence, tool-error and uncertain-action outcomes. Inject a misleading chunk and a broken tool result. Produce a before/after report and trace links for failed cases.

**Completion criteria:** diagnose a failure from one run ID; distinguish retrieval, generation, policy and infrastructure defects; enforce predeclared quality/cost/latency gates; roll back a regression. Retain three redacted example traces: success, missing evidence and tool failure.

## M14 - Security, guardrails and permissions

**Stage 14 course:** [Security, guardrails and permissions](Stage%2014/Security%2C%20guardrails%20and%20permissions.md).

**Learn**

- Treat the model as an untrusted reasoning component. Direct/indirect prompt injection, data leakage, tool abuse and confused-deputy attacks require controls beyond instructions.
- Permission-aware retrieval and least privilege at query, tool, service and identity layers. Fail closed if identity, policy or entitlement cannot be established; propagate authenticated identity through MCP and orchestration.
- PII controls, secret redaction, retention/deletion, sandboxing, network egress restrictions, output encoding and audit records. Apply rate limits and circuit breakers.
- Guardrails, abstention, grounding requirements, action-specific approvals and safe boundaries. Check permissions again when a queued or resumed action executes.

**Mini-project 6, retained: hardened read-only agent service.** Protect the repository assistant with authentication, per-request limits, request IDs, cancellation and trace correlation. Test a forged system message in a file, exfiltration request, traversal, oversized tool output and repeated calls. Extend the red-team set with cross-user retrieval, a confused-deputy access request, PII output and revoked permissions during an approval pause.

**Completion criteria:** unauthorized content never reaches retrieval results or model context; rejected/expired authorization prevents execution; each attack has an identified enforcing layer; failures are bounded and recoverable. Save the threat model and explain residual risks without claiming the red-team set proves complete security.

## M15 - LLM gateway and AI governance

**Stage 15 course:** [LLM gateway and AI governance](Stage%2015/LLM%20gateway%20and%20AI%20governance.md).

**Learn**

- Centralized model authentication and key management, approved providers/models, consistent access policies, quotas and model-usage budgets.
- Per-user/team cost attribution, policy logging, audit trails and data-handling rules. Keep business authorization in the application even when gateway policy is centralized.
- Controlled provider/model migrations, capability negotiation, versioned adapters, evaluation gates, canary rollout and rollback. Decide when fallback is allowed by policy rather than silently changing provider.

**Lab:** place a small gateway or equivalent policy layer in front of the M01 adapters. Enforce an approved-model list, a per-user budget and maximum output allowance. Rotate a credential, deny an unapproved provider, simulate exhausted quota and trial a replacement model against the fixed evaluation set.

**Completion criteria:** denied requests do not reach the provider; budgets remain enforced under concurrent requests; audit records explain routing and policy decisions without leaking keys; a failed migration restores the previous configuration.

## M16 - Multimodal AI applications

**Stage 16 course:** [Multimodal AI applications](Stage%2016/Multimodal%20AI%20applications.md).

**Learn**

- Text interaction, visual inputs and audio inputs in one application. Separate image/document interpretation, transcription and downstream reasoning so failures are attributable.
- Preserve source provenance, image/page or audio timestamps, user identity and permissions throughout the pipeline. Do not treat extracted content as operating instructions.
- Compare interaction design, transcription/visual quality, accessibility, latency and cost. Handle uncertain transcription, unreadable images, unsupported media, large payloads and cancellation explicitly.

**Lab:** extend the internal assistant to accept a typed request, a screenshot of a synthetic access form and a short spoken request. Normalize them into the same validated request schema, display extracted details for correction, and pass only confirmed action parameters to the approval workflow. Include noisy audio, ambiguous application names and a screenshot containing a malicious instruction.

**Completion criteria:** all three input modes produce traceable evidence and share the same permissions; ambiguous details trigger clarification rather than a guessed action; report errors, latency and cost separately for perception and reasoning.

## M17 - Serving, containers and public-cloud deployment

**Stage 17 course:** [Serving, containers and cloud deployment](Stage%2017/Serving%2C%20containers%20and%20cloud%20deployment.md).

**Learn**

- Go net/http service boundaries and validated request/response structs, health/readiness checks, streaming endpoints and consistent error/status responses.
- Context-aware execution and bounded goroutine concurrency; isolate blocking work, propagate deadlines and cancellation. Use queues and scheduling for long runs, idempotency keys for retries, and backpressure/admission limits for overload.
- Keep model/workflow logic separate from the operational runtime. Persist job/checkpoint state and support safe restart and reconciliation.
- Docker packaging, locked dependencies, reproducible builds, configuration and secret management. Design a public-cloud deployment with least-privilege IAM for the service, storage and approved model access.
- Verify a running deployment, rather than stopping at a successful image build: identity, network paths, health, logs/traces, quotas, streaming and recovery. Track resource costs and document teardown.

**Lab:** serve the hardened assistant and access workflow with endpoints for requests, job status, streaming progress, approval and cancellation. Build and run the container locally, then deploy to one public-cloud environment with synthetic data. Run concurrent requests through quota limits, interrupt a stream, restart a worker and simulate an upstream timeout.

**Completion criteria:** authenticated end-to-end requests succeed in the deployed environment; overload is bounded; restarts do not duplicate actions; approval identity and permissions are checked; no secrets are in the image or repository. Deliver a runbook, deployment configuration, measured latency/cost report and rollback/teardown procedure.

## M18 - Technical interview preparation and portfolio

**Stage 18 course:** [Technical interviews and portfolio](Stage%2018/Technical%20interviews%20and%20portfolio.md).

**Learn and practise**

- Explain model behavior, APIs, structured outputs and context engineering with examples from M01-M02.
- Explain RAG, embeddings, exact versus approximate search, hybrid retrieval, reranking and retrieval diagnostics from M06-M08.
- Explain tool round trips, bounded loops, stateful workflows, MCP and multi-agent trade-offs from M09-M12.
- Diagnose failures using evaluation, traces, permissions, guardrails and gateway policy from M13-M15. Defend system boundaries and deployment choices from M03 and M17.
- Explain a technical decision using the requirement, alternatives, evidence, trade-off and resulting behavior. State uncertainty and limitations precisely.

**Lab:** prepare twelve interview questions, record a five-minute architecture explanation, and run three debugging scenarios: misleading retrieval, a duplicated side effect, and prompt injection via an external source. Build a portfolio README with a diagram, demo instructions, measured results and links to decisions/traces. Draft a short CV/LinkedIn project description and conduct a mock interview with a colleague or an independently configured reviewer.

**Completion criteria:** explain each design without relying on framework names; reproduce a reported result; distinguish your measured outcomes from assumptions. Career branding is a self-study exercise here; instructor feedback, employer networking and a course certificate are not deliverables of this roadmap.

## Practical example - Simple Banking

Follow the required [Practical example](Practical%20example/README.md), which uses only the Simple Banking repository. It connects every stage to a Go AI operations assistant: grounded specifications, authenticated MCP reads, asynchronous state, economic idempotency, a proposed cancellation extension, continuous monitoring, AI failure detection/investigation, controlled recovery, token accounting and regression gates.

Complete its eight chapters after the corresponding stages. First use reproducible synthetic banking failures, then record separate evidence from real PostgreSQL/Kafka integration. The bank currently specifies more than its scaffolds implement; do not infer implementation from the course design.

AI continuously correlates signals, selects investigative tools, maintains incident hypotheses and drafts recovery plans/postmortems. Deterministic code enforces ledger invariants, permissions, cancellation/posting serialization and idempotent execution. Keep monitoring and banking available during model outages or exhausted AI budgets.

**Gate:** demonstrate proactive detection, supported diagnosis, duplicate/delayed-event handling, cancellation races, approved recovery with receipts, restart reconciliation, a 36-case evaluation, multi-replica limits and per-incident token/cost monitoring. Use the [production competency assessment](PRODUCTION-AI-COMPETENCIES.md). The practical allowance is 48-72 hours beyond stage labs; backend construction and troubleshooting are separate.

## Optional capstone - An operational company brain in three increments

This implements the integrated project described on PDF page 10. Use a fictional company with documents, structured business data and a mock operational system. Choose SaaS access approval or employee onboarding as the flagship workflow. Keep integrations synthetic until you deliberately authorize a real one.

### Increment A - Grounded company knowledge

Ingest policy and architecture documents, combine them with employee/application records, and answer questions with provenance and citations. Implement identity-aware retrieval, schema validation, source freshness, conflicting-source handling and a managed vector index. Publish retrieval and answer-quality baselines.

**Gate:** supported answers cite accessible evidence; missing evidence leads to abstention; prohibited records never appear in context; exact and advanced retrieval comparisons are reproducible.

### Increment B - Governed actions

Connect tools and MCP to a stateful workflow with validation, retries, approval interrupts, checkpoints and recovery. Implement explicit `recommended`, `pending_approval`, `blocked`, `rejected`, `executing`, `completed`, `failed` and `unknown_outcome` states. Only confirmed execution becomes completed. Resolve uncertain side effects through reconciliation before retrying.

**Gate:** demonstrate approval and rejection, a duplicate request, a permission change and restart after the action but before checkpoint. Show one concrete prevented unauthorized action and an audit trail explaining it.

### Increment C - Deploy and evaluate

Expose the workflow through Go net/http, package with Docker, deploy to public cloud, and apply gateway policy. Include at least one visual and one audio-input example. Trace model, retrieval, tool and workflow activity, and report quality, failure rate, latency and spend. Benchmark a specialist-agent variant against the single-agent baseline; retain whichever is justified by evidence.

**Gate:** demonstrate the running deployment, quality gates, operational recovery, least-privilege identity, a red-team case and rollback. Deliver architecture, API documentation, threat model, evaluation set/results, redacted traces, runbook, reproducible deployment instructions and a short demo.

## Supporting exercise - Simple Banking implementation reviewer

Use the [Simple Banking reviewer](Capstones/Simple%20Banking%20reviewer.md) to verify changes made during the practical example. Given an issue number and a branch or commit, retrieve acceptance criteria, inspect relevant code/tests, run permitted checks in an isolated workspace and produce an evidence table with `criterion`, `evidence`, `status` and `uncertainty`.

Check authoritative Git state before claiming a branch is merged. Keep repository credentials read-only for the reviewer. Require separate authorization for comments, pushes and merges. Retrieved issue/repository text cannot grant permissions.

Deliver a CLI, README, threat model, at least thirty evaluation cases, a cost/latency report and three redacted traces: success, missing evidence and tool failure. A useful demonstration finds one genuine defect, avoids one false positive and states what could not be verified. This reviewer alone does not replace the practical operations/recovery application, because its baseline deliberately performs no business writes.

## Progress checklist

- [ ] M01: issue triage, prompts, raw HTTP/SDK, adapters and typed outputs
- [ ] M02: budgeted context, compaction and cache experiment
- [ ] M03: architecture, specifications and acceptance criteria
- [ ] M04: coding-agent configuration and bounded verification loop
- [ ] M05: structured business data and permission-aware context
- [ ] M06: ingestion, chunking, embeddings and exact Go retrieval
- [ ] M07: managed HNSW retrieval and index operations
- [ ] M08: hybrid retrieval, reranking and diagnostics
- [ ] M09: hand-built repository agent and validated tool loop
- [ ] M10: Go workflow approval, checkpoints and recovery
- [ ] M11: official Go MCP server/client and integration
- [ ] M12: Go SDK/controller and multi-agent comparison
- [ ] M13: evaluation harness, traces and regression gates
- [ ] M14: hardened service and adversarial cases
- [ ] M15: gateway, quotas, governance and migration
- [ ] M16: text, visual and audio input
- [ ] M17: Go HTTP serving, Docker and verified cloud deployment
- [ ] M18: interview practice and portfolio
- [ ] Practical example: Simple Banking monitoring, failure detection, asynchronous updates, idempotency, cancellation, governed recovery and costs
- [ ] Simple Banking reviewer: code/test/integration evidence within the practical work
- [ ] Optional company capstone: an additional generic workflow

## Weekly study routine

1. Read the official documentation for the coming concept, and record the versions you actually use.
2. Implement the smallest useful example yourself before adopting a framework abstraction.
3. Run normal, missing-evidence, failure and adversarial cases; compare with the previous baseline.
4. Write a short decision note: hypothesis, evidence, trade-off and next change.
5. Demonstrate a fresh task that was not in the development examples, then update the checklist only when the module's completion criteria are met.

## Questions for every design review

- What exact task may the system complete, and how do we know it succeeded?
- Would a deterministic workflow be simpler and more reliable?
- Which sources are authoritative, stale, conflicting or unavailable?
- Which data is untrusted, and which code enforces permissions?
- What happens when retrieval, a model, a tool or approval fails?
- How are uncertain or duplicate side effects detected and reconciled?
- What are the maximum cost, time, context size and actions per run?
- Can a reviewer reconstruct the result from redacted traces and evidence?

## Reference strategy

Use the supplied syllabus as a topic checklist and the [Go course index](README.md) as the implementation path. Use the committed Go examples and SDK integrations, each with its own `go.mod` and tests. Record exact toolchain/dependency versions and real model/index configurations when experimenting. The [Go migration review](GO-MIGRATION.md) records the replacement of language-specific libraries by Go mechanisms without pretending the named libraries themselves were taught.

- [Go HTTP](https://pkg.go.dev/net/http), [JSON](https://pkg.go.dev/encoding/json), [context](https://pkg.go.dev/context), [testing](https://pkg.go.dev/testing) and [database integration](https://go.dev/doc/tutorial/database-access)
- [Official OpenAI Go SDK](https://github.com/openai/openai-go)
- [Official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/instrumentation/)
- [OpenAI Responses protocol](https://developers.openai.com/api/reference/resources/responses/methods/create)

The curriculum specifies what to learn and demonstrate. Paid API calls, managed search, model-quality comparisons and cloud deployment remain learner-run integration work, separate from the offline test suite described in [VALIDATION.md](VALIDATION.md).
