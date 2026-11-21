# Review and Go migration

All 23 original Markdown files were reviewed at commit `a6c0ff870cdc7964f4e555e1542969fe71d6b19a`. The 18 courses, roadmap, index, both capstones and validation report have been revised as one Go learning path. Every required executable example is Go; shell commands, JSON payloads, SQL and Docker configuration remain in their natural non-programming formats.

## Technology mapping

| Earlier implementation | Required Go path | Preserved learning objective |
|---|---|---|
| Python environments and package installers | Go modules, explicit toolchain requirements, go.mod/go.sum | Reproducible setup/dependencies |
| Pydantic models | Structs, exact JSON-field checks and explicit semantic validation | Typed outputs without treating shape as truth |
| httpx and unittest/pytest | net/http, context, testing, httptest and race checks | HTTP protocol, cancellation, retries and boundary testing |
| SQLite Python fixture | Typed Go fixture plus database/sql PostgreSQL query | Parameterization, authenticated scope and provenance |
| FAISS/Sentence Transformers lab | Exact normalized kNN in Go and typed HTTP embedding client | Vector mathematics, dimensions, normalization and retrieval evaluation |
| Python Qdrant client | Go REST query client and managed-service exercises | Filtering, HNSW comparison and index operations |
| LangGraph exercise | Go state/transition functions, action digests, persisted intents and reconciliation | Stateful workflows, approvals and safe recovery |
| FastMCP | Official MCP Go SDK with typed handlers and actual session tests | Discovery, transports, typed tools and error boundaries |
| Agents SDK example | Official OpenAI Go model client behind a Go controller | Separate transport convenience from orchestration responsibility |
| OpenTelemetry Python | Official OpenTelemetry Go SDK | Actual exported spans and parent linkage |
| Python threading/async | Goroutines, mutexes, channels and contexts | Concurrency, cancellation and shared budgets |
| FastAPI/uvicorn | net/http handlers, explicit validation, HTTP timeouts and graceful shutdown | Typed serving, admission control and operational checks |
| Python container runtime | Compiled Go binary and minimal runtime image | Repeatable deployment and runtime secrets |

This is a conceptual syllabus adaptation, not a claim that those earlier libraries have Go APIs or that the course now teaches their literal internals. Named tools are implementation choices; the Go exercises preserve the underlying topics. Externally hosted embedding/perception services can be called from Go without learning their implementation language.

## Review corrections beyond syntax

- Removed the requirement to learn another language before using Go.
- Replaced setup, test commands, dependency guidance and executable snippets, not just their code-fence labels.
- Renamed Stage 10 to `Stateful workflows and recovery in Go.md` and updated all navigation.
- Added runnable source/test files and separate pinned SDK modules.
- Made required/missing/null/duplicate/trailing JSON behavior explicit in Stage 1.
- Distinguished mocked REST checks from real model/cloud tests.
- Retained global budget, permission, provenance and uncertain-execution requirements in the exercises.
- Replaced the prior validation report, including its malformed leading-plus formatting, with actual Go check results and remaining limits.

See [README.md](README.md) for the course path and [VALIDATION.md](VALIDATION.md) for what was actually verified.


## Practical application

The dedicated [Practical example](Practical%20example/README.md) uses Simple Banking only. All monitoring controllers, incident tools, MCP adapters, workflow/cancellation logic, evaluation harnesses and load drivers are Go implementation assignments. Existing runnable stage examples remain unchanged. The bank's currently specified cancellation extension and unimplemented backend integrations must not be reported as existing functionality.
