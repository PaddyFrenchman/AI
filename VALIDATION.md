# Go course review and validation

All 18 stages, both capstones, the roadmap and course index were reviewed and revised from repository commit `a6c0ff870cdc7964f4e555e1542969fe71d6b19a`. Every required executable example is now Go. The review also replaced setup, dependency, testing, workflow and serving instructions rather than changing only code syntax. See [GO-MIGRATION.md](GO-MIGRATION.md).

## Environment and reproducibility

Validation used **Go 1.27.4 on linux/amd64**. The standard-library examples module targets Go 1.24. The pinned MCP module declares Go 1.25; the pinned OpenAI and OpenTelemetry modules declare Go 1.26. Use the committed module files, not an unrecorded latest dependency installation, to reproduce the checked configuration.

| Integration | Recorded direct dependency |
|---|---|
| MCP server/client | `github.com/modelcontextprotocol/go-sdk v1.8.0` |
| Model SDK | `github.com/openai/openai-go/v3 v3.104.0` |
| Tracing | `go.opentelemetry.io/otel/sdk v1.47.0` |

Transitive versions and checksums are in each module's `go.mod` and `go.sum`. The model SDK integration uses a local replacement for the adjacent examples module so its request and validator are exactly the same implementation as Stage 1.

## Checks performed

The following commands passed for each applicable module:

```bash
go -C examples test ./...
go -C examples test -race ./...
go -C examples vet ./...
go -C integrations/mcp test -race ./...
go -C integrations/mcp vet ./...
go -C integrations/openai test -race ./...
go -C integrations/openai vet ./...
go -C integrations/otel test -race ./...
go -C integrations/otel vet ./...
```

Twenty packages contain behavior tests: seventeen stage packages plus three integration packages. Supporting commands and HTTP helpers compile with the modules. Formatting was checked with `gofmt`. The summary CLI and static HTTP service were built; validation disables VCS stamping because the authoring workspace is a source snapshot rather than a normal repository checkout.

The compiled HTTP service was checked locally with a synthetic token and a fake summarizer: process health, unauthorized denial and an authenticated JSON response. It does not call a model. The summary command's live API path was built but was not run against a paid endpoint.

## What each stage's local checks establish

| Stage | Exercised behavior | Remaining integration boundary |
|---:|---|---|
| 1 | Exact JSON names, required/null/duplicate/trailing checks, source-ID rules, HTTP fixture, status/usage handling, retry caps and cancellation | Live model access, semantic support, sampling/token measurements |
| 2 | Deterministic selection and required-context overflow | Model-compatible token counter and compaction quality |
| 3 | Requirement ownership/check fields and unique IDs | Architecture correctness and implementation conformance |
| 4 | Hard authorization/quality gate over supplied evidence | Actual coding-agent skill/hook/reviewer experiment |
| 5 | Authenticated-scope fixture lookup and cancellation; PostgreSQL query compiles | Real SQL driver/database execution and API enrichment |
| 6 | Exact normalized search, dimensions, zero vectors and out-of-order embedding API fixture | Real embeddings, chunking comparison and semantic retrieval |
| 7 | Qdrant query request/filter protocol and rejection of cross-tenant returned payload | Real Qdrant server, managed authentication and HNSW/index operations |
| 8 | Reciprocal rank fusion and recall arithmetic | Labeled hybrid/reranking ablations |
| 9 | Tool allowlist/call IDs/budgets and root-scoped fixture read/traversal denial | Real model tool choice, expanded adversarial suite and full agent task |
| 10 | Action-digest invalidation, rejection, local checkpoint round-trip and prevention of blind uncertain-action replay | Process-crash/power-loss behavior, PostgreSQL concurrency, expiry, policy freshness and real idempotent action service |
| 11 | Actual SDK discovery, typed call and tool error over in-memory and separate-process stdio transports | Remote HTTP authentication, tenant backend and real host integration |
| 12 | Scoped findings and deterministic aggregation of concurrent specialist fixtures; official model SDK protocol through httptest | Live SDK/model comparisons and measured multi-agent task quality |
| 13 | Evaluation hard gates and actual nested spans exported through the Go telemetry SDK | Judge calibration, collector delivery, cross-service traces and live sampling |
| 14 | Trusted-principal tenant/operation checks | Verified identity plumbing and full adversarial application tests |
| 15 | Mutex-protected concurrent reservations and idempotent/conflict-detecting settlement | Durable replicated accounting and provider reconciliation |
| 16 | Consistent modality normalization/clarification on synthetic extracted fields | Real vision/transcription accuracy and correction experience |
| 17 | HTTP authentication, input/extra-field/second-object validation and deterministic service response; compiled service smoke check | Real model context, overload/cancellation experiments, durable queue and cloud deployment |
| 18 | Required nonempty portfolio artifact presence | Artifact truth/quality, mock interview and completed capstones |

The tests intentionally include a mechanically valid unsupported claim to show that typed JSON/source membership does not establish factual support. A test passing that fixture is documentation of the validator's limit, not approval of the invented claim.

## Documentation checks

Checked one course per stage, all relative navigation/source links and anchors, balanced code fences and consistent source copies. Every inline Go program is matched against a committed `.go` file compiled in the checked modules. No executable examples, setup steps or live-call commands require another programming language.

The old Stage 10 graph-framework filename is removed and all references point to the Go workflow course. The migration table mentions prior technologies for scope transparency; it is not a required installation path. Both capstones explicitly require Go implementations and the same evidence/permission boundaries.

## Not executed during preparation

- Paid model, embedding, vision or transcription calls, actual API account permissions/credits and model-quality benchmarks.
- Real PostgreSQL/Qdrant server operations, managed vector search, authenticated remote MCP and distributed workflow/queue recovery.
- Docker image builds, image-registry operations, public-cloud deployment, provider billing or cloud teardown.
- A full capstone application, real repository issue review, production telemetry backend or mock interview.

These remain learner-run exercises with their own completion criteria. Local HTTP responses, fixture data and synthetic execution receipts must remain labeled as such. Authoring checks do not count as the learner completing a stage.


## Simple Banking practical curriculum review — 21 November 2026

Reviewed repository snapshot `c9933f517567d8ca38b84195093506fe7581d0bd` and the current Simple Banking full specification. Added a dedicated Practical example section with an overview and eight chapters, connected all 18 stages to it, renamed the supporting implementation-review guide and updated the roadmap, competency assessment, token/cost exercises and portfolio path.

The current course snapshot was scanned across all 90 resulting text files, including filenames, and uses Simple Banking for the dedicated practical application. Removed project-specific course references are not retained in a replacement file or compatibility stub. Git history is unchanged.

Documentation validation resolved 264 relative links and anchors across 35 Markdown documents before this validation note was appended. Code fences were balanced. All 47 existing executable fenced blocks matched the baseline, and no source, module, fixture or executable configuration file changed. No compiler/test rerun was needed for this documentation-only update.

The practical section specifies learner implementation assignments and acceptance evidence. It does not add a finished banking simulator, operations agent, load driver or cancellation endpoint. Cancellation is explicitly a proposed extension; the bank's incomplete PostgreSQL/Kafka pipeline and telemetry integrations remain separate implementation work. No live model, banking mutation, fault injection, infrastructure deployment or paid benchmark was executed during this curriculum revision.


## Detailed cancellation lesson and Go model — 21 November 2026

Expanded Practical example Chapter 04 into an implementation lesson with explicit state/outcome policy, synchronous HTTP and receipt contracts, canonical idempotency identity, standalone PostgreSQL teaching schema, transaction/lock order, uniqueness-race rollback, outbox/inbox handler changes, investigation dispatch fencing, AI diagnosis, migration compatibility and real integration test procedures.

Added examples/bankingcancel with a transactional in-memory model and behavior tests. Using **Go 1.26.0 on linux/amd64**, the targeted package passed normal tests, race-detector tests and go vet. Statement coverage was **95.0%**. Tests cover state outcomes, receipt replay after a lost response, payload/key conflicts, current authorization/revocation, both cancellation/posting winner orders, concurrent starts/duplicates, rollback and invalid input/state. Source was formatted with gofmt.

These are targeted checks for the new package, not a rerun of every existing course/integration module. The package's mutex and copy-on-commit state do not prove database row locking, process durability, accounting balance invariants or broker behavior. The SQL teaching schema and PostgreSQL/Kafka integration plan were reviewed but not executed; no banking-repository endpoint, schema migration or deployment was changed.


## Integrated demonstration and thorough example workbook — 21 November 2026

Added a complete Simple Banking operations replay command, composed with the cancellation model, scoped evidence reads, a fixture/live analyst interface, strict source-ID validation, token reservations and conservative versioned integer cost estimation. Added an 18-stage worked-example workbook, an example quality standard, architecture decisions, a presentation/reproduction guide and recorded evidence. The Stage 18 narrative now consistently uses banking incidents.

Validation used Go 1.26.0 on linux/amd64. The entire standard-library examples module passed `go test -race ./...` and `go vet ./...`, including CLI compilation. Normal and budget-exhausted fixture CLI runs completed with the expected cancellation proof and five observation updates. The live analyst composition was checked with a local HTTP fixture. The offline microbenchmark output and fixture JSON are committed with their workload/limitation explanation.

The operations tests cover alert coalescing and resolution, cancellation replay/stale posting, stale/conflicting state, cross-owner denial, provider failure/deadline and budget exhaustion, unknown-usage holds, known usage despite invalid citations, deterministic critical escalation, rate arithmetic/overflow and model-client protocol composition. Existing core packages also passed; separate SDK/MCP/OpenTelemetry integration modules were not rerun for this change.

No paid model calls, live semantic-quality evaluation, PostgreSQL/Kafka recovery, shared durable budgets, authenticated MCP bank adapters or production deployment were exercised. The reference is a single-process replay with synthetic observations and fixed read tools; it is not the complete continuous/durable operations agent assigned in the practical chapters. Fixture model text is explicitly scripted, usage/cost are unknown or unmetered as appropriate, and local benchmark results are not service-capacity claims.
