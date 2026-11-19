# Course authoring validation
+
+Checked 19 November 2026 on Linux with Python 3.12.14. These checks establish selected example mechanics and document consistency. They do not establish that every guided project, provider integration or cloud exercise is complete.
+
+## Local execution results
+
+Eighteen validation commands passed. One command runs Stage 1's ten unittest methods; the others execute local examples or the separate-process MCP integration. An additional FAISS smoke check passed using supplied numeric vectors without downloading an embedding model.
+
+| Stage | Check performed | Result and scope |
+|---:|---|---|
+| 1 | Ten offline unittest methods | Passed; parsing, contracts, missing evidence, bounded retries/timeouts and explicit semantic-validation limitation |
+| 2 | Context selection and required-item rejection | Passed with the documented toy counter; real token integration remains learner-run |
+| 3 | Requirement ownership and verification fields | Passed; not an architecture conformance proof |
+| 4 | Predeclared quality gate | Passed on synthetic evidence inputs |
+| 5 | Scoped SQLite lookup and parameterized identifier | Passed; PostgreSQL port remains learner-run |
+| 6 | Exact vector arithmetic and dimension check | Passed; separate installed-FAISS inner-product smoke check also passed |
+| 7 | Qdrant in-memory collection, query and tenant filter | Passed; not a managed-cloud or HNSW benchmark |
+| 8 | Reciprocal rank fusion and recall arithmetic | Passed; no measured retrieval-quality claim |
+| 9 | Scripted tool proposal/observation linkage | Passed; real model tool-choice behavior remains learner-run |
+| 10 | LangGraph interrupt and rejection | Passed with in-memory checkpointing; durable crash recovery remains learner-run |
+| 11 | Separate-process stdio MCP discovery, tool success and tool error | Passed on the explicitly selected official SDK v1 FastMCP track |
+| 12 | Cross-agent scope/status aggregation | Passed on synthetic results; multi-agent benchmark remains learner-run |
+| 13 | Evaluation gate and real in-memory OpenTelemetry spans | Both passed; collector/export/production sampling remain learner-run |
+| 14 | Tenant and operation authorization | Passed with a trusted-principal fixture; real identity integration remains learner-run |
+| 15 | Reservation and settlement | Passed for a single-process ledger; distributed/concurrent integration remains learner-run |
+| 16 | Common media normalization | Passed with synthetic extraction results; actual perception remains learner-run |
+| 17 | FastAPI authentication, request contract and fake response | Passed through TestClient; real model, overload, durable jobs and deployment remain learner-run |
+| 18 | Interview/portfolio curriculum | Reviewed for concrete scenarios, answer guidance and evidence criteria; no live interview performed |
+
+The tracing exercise initially inherited an environment sampling setting and did not record every span. It now selects always-on sampling explicitly for its deterministic local check; the corrected check passed. Production sampling is a separate design choice.
+
+## Syntax and document checks
+
+All 22 embedded Python blocks were parsed. Local examples were run in appropriate harnesses as described above; Stage 1's paid network entry point and Stage 6's real embedding-model example were not run. All 18 stage folders contain exactly one course Markdown file. Local navigation, roadmap/course links, code-fence balance and Markdown whitespace were checked before publication.
+
+Stage 1 was moved from the repository root and its roadmap link updated for the new location. The roadmap links all 18 courses. The course index links both capstone guides. The old root-level Stage 1 course path is removed in the same repository update.
+
+## Tested dependency versions
+
+| Package | Version used for local validation |
+|---|---|
+| `langgraph` | `1.2.23` |
| `langgraph-checkpoint` | `4.3.2` |
| `qdrant-client` | `1.20.0` |
| `faiss-cpu` | `1.16.0` |
| `mcp` | `1.30.0` |
| `fastapi` | `0.165.0` |
| `pydantic` | `2.14.4` |
| `httpx` | `0.28.1` |
| `opentelemetry-api` | `1.45.2` |
| `opentelemetry-sdk` | `1.45.2` |
+
+These are recorded results, not a recommendation to combine every package in one production environment. Use isolated stage environments and lock the versions that actually run for you. Stage 1 also retains its earlier validation note for Pydantic 2.13.4; the combined local check used the Pydantic version listed here.
+
+## Integrations deliberately left for the learner
+
+- Paid model API calls, supported-model selection, actual token/caching measurements and model/provider comparisons.
+- Downloading and running an embedding/reranking model and measuring semantic retrieval against labeled questions.
+- Managed vector infrastructure, HNSW/exact benchmarks, cloud credentials and resource teardown.
+- Durable workflow/action crash recovery, authenticated remote MCP, real multi-agent coordination and production trace export.
+- Actual visual/audio perception, distributed gateway quotas, durable API jobs and public-cloud deployment.
+- The guided projects, assessments, mock interview and both capstones.
+
+Use each stage's completion criteria to produce your own evidence. Passing a local arithmetic or contract example is preparation for the integrated exercise, not a claim of end-to-end readiness.
+
