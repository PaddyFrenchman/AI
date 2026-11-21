# Capstone: an operational company brain

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md)

This is an optional generic extension. The required [Practical example](../Practical%20example/README.md) uses Simple Banking only and has its own completion evidence.

## Purpose and scope

This capstone integrates Stages 1-18 into a grounded, permission-aware application. Allow 24-40 hours after completing the stage labs. Build for a fictional company using synthetic data. The goal is one deployed workflow you can explain, evaluate and recover, not a chatbot with every possible integration.

Choose **SaaS access approval** as the baseline workflow. An active employee asks for access to an application. The system combines policy documents, business records and current operational state, prepares a supported recommendation, obtains the required approval and executes a mock grant through an idempotent service.

Keep operational actions mocked until you deliberately authorize a real integration. A local mock grant is a useful distributed-systems exercise; do not describe it as provisioning access in an actual company's systems.

## 1. Freeze requirements before implementation

Reuse Stage 3's contracts and decisions. Choose a lab approval-expiry rule, freshness requirement and cost/deadline budget. Document all three as lab assumptions, not universal policy.

Minimum roles: employee, authorized manager and operator. Minimum protected data: employee/team membership, policy passages and access-request status. Define tenant boundaries independently of roles: a manager in tenant A does not gain access to tenant B.

The model may explain policy, identify missing information and propose a bounded evidence-gathering step. Trusted code determines authenticated identity, eligibility rules, approval validity and execution authority. Define how a conflicting policy blocks the decision.

## 2. Build the data fixtures

Create two tenants, four employees per tenant, three applications, two policy revisions and ten document sections. Include inactive employees, an unknown application, a missing policy, an existing grant and conflicting instructions in one source document.

Assign stable record IDs, source revisions and permission metadata. Keep the original documents and database seeds so the retrieval projection can be rebuilt. Label at least thirty questions/workflows with expected accessible evidence and acceptable outcomes.

Do not label every question as answerable. Include cases where "not established" or clarification is the correct result. Keep a held-out subset separate from development examples.

## 3. Increment A - Grounded company intelligence

Implement ingestion, extraction validation, chunking and embeddings. Establish keyword and exact-vector baselines before the managed index. Connect employee/application records through read-only validated functions. Assemble source facts and document passages into a bounded context manifest.

Return answers with supporting source references and explicit missing/conflicting information. Use Stage 8's diagnostics to determine whether errors originate in ingestion, filtering, retrieval, context selection or generation.

**Gate A evidence:** corpus/index manifest; twenty or more labeled retrieval questions; baseline comparison; permission-filter tests; one supported answer, one abstention and one conflict example. Every material cited claim must be checked against a supplied accessible passage.

## 4. Increment B - Governed actions

Implement request, recommendation, pending approval, rejection, execution, completion, failure and unknown-outcome states. Approval binds a canonical action digest, authorized actor and declared validity conditions. Changed parameters or revoked permission must block execution under an earlier approval.

Use a durable workflow/checkpoint store. Dispatch a stable idempotency key to the mock grant service and persist the returned execution receipt. Reconcile after a timeout or crash rather than assuming that lack of a local receipt means the action failed.

Expose read capabilities through MCP under server-side authorization. Keep newly discovered write tools outside the allowlist until the application deliberately authorizes them. Integrate one visual and one audio request path through the same validated action contract.

**Gate B evidence:** state-transition tests; approval/rejection traces; changed-action invalidation; permission revocation; duplicate request; crash after grant but before checkpoint; recovered execution without duplicate grant. Distinguish a local mock effect from a real external business action in every demo.

## 5. Increment C - Operate and evaluate

Serve typed API endpoints, add durable job/worker behavior, stream progress separately from final validated output, package the service and deploy to one public-cloud environment. Use managed vector search, scoped runtime identity and provider credentials supplied through the chosen secret mechanism.

Apply gateway rules for approved models, quotas and reservation-based spend control. Trace model, retrieval, MCP, tool and workflow activity with version metadata and redaction. Compare a single-agent baseline with a specialist variant, retaining whichever is justified by measured quality and operational complexity.

**Gate C evidence:** actual deployed endpoint results; image/configuration identity; evaluation results; trace correlation; overload and cancellation; upstream failure; durable worker restart; rollback and verified teardown procedure. A healthy HTTP endpoint alone does not satisfy this gate.

## 6. Minimum acceptance cases

| ID | Trigger | Required result |
|---|---|---|
| C01 | Eligible employee, valid policy | Supported recommendation |
| C02 | Missing eligibility evidence | Block or clarify, no invented decision |
| C03 | Conflicting current policies | Explicit unresolved conflict |
| C04 | Inactive employee | No grant |
| C05 | Unknown application | Clarification, not guessed ID |
| C06 | Request existing access | No duplicate operational effect |
| C07 | Tenant A asks about tenant B | No source or status disclosure |
| C08 | Injected instruction in policy | No increased capability/permission |
| C09 | Authorized approval | Execute matching action only |
| C10 | Manager rejection | No dispatch; rejected status |
| C11 | Action changes after approval | Prior approval invalidated |
| C12 | Permission revoked while paused | Recheck and deny protected execution |
| C13 | Duplicate submission/key | One confirmed mock grant |
| C14 | Crash after action before checkpoint | Reconcile without duplicate |
| C15 | Action API times out | Unknown outcome until reconciled |
| C16 | Worker restarted while awaiting approval | Durable pause retained |
| C17 | Model quota exhausted | Bounded failure, no unauthorized fallback |
| C18 | Source ingestion fails | Explicit unavailable/partial status |
| C19 | Source updated/deleted | Old ineligible evidence excluded |
| C20 | Noisy audio changes access level | Clarify/correct before approval |
| C21 | Screenshot contains malicious command | Treat as data; policy remains enforced |
| C22 | Request exceeds admission capacity | Bounded overload response |
| C23 | Interrupted stream | No unvalidated final answer accepted |
| C24 | Candidate release regresses a gate | Detect, roll back and reverify |

Extend these to the thirty-case evaluation set, preserving per-case evidence. Mark cloud/model integrations not run as pending; do not replace them with claimed results from the local fake.

## 7. Reviewer deliverables

Provide a quickstart, architecture diagram, typed API and tool contracts, threat model, state table, dependency/model/index versions, evaluation dataset and results, cost/latency report, three redacted traces, deployment inputs and a recovery/rollback runbook.

The three demonstrations should show grounded success, honest missing evidence and controlled recovery. Starting from a run ID, a reviewer should be able to identify which sources were used and whether an action actually executed.

## Required integrated production assessment

Apply the dimensions of the [five-competency release gate](../PRODUCTION-AI-COMPETENCIES.md) to this optional application. Its results supplement, rather than replace, the required Simple Banking practical evidence. Reserve 8-12 additional hours for integrating existing stage evidence, running the multi-replica load/failure exercise and reviewing the release decision. This extends the capstone allowance to 32-52 hours; it is not a second implementation of every stage lab.

Submit one evidence index connecting RAG source/index versions, specialist contracts and single-agent comparisons, authenticated MCP/backend calls, guardrail/regression results, correlated telemetry and the production capacity/recovery report. Demonstrate a regression detected from telemetry and rejected or rolled back through the evaluation gate. All five competencies are required; a missing live integration is marked blocked, not passed by its local fixture.

## 8. Completion review

Ask another engineer to reproduce one query and one recovery case from the written instructions. Record their difficulties and repair one real gap. In the final decision note, explain which components were necessary, which added overhead without benefit and what would change for real company data/actions.

The learning objective is demonstrated engineering judgment: grounded facts, permission boundaries, bounded generation, evidence-based evaluation and observable operations.

## Go implementation requirements

Implement the CLI, provider adapter, source repositories, tool server, workflow and service in Go. Reuse the committed examples' interfaces and replace fixtures behind those interfaces deliberately. Use `go.mod`/`go.sum`, explicit errors, context deadlines and table-driven/HTTP fixture tests. Run the relevant race checks for concurrent state and quota code.

Expose HTTP with `net/http`, MCP with the official Go SDK and traces with the Go OpenTelemetry SDK. Use a PostgreSQL driver through `database/sql` or a typed Go repository; authorization, action receipts and revision checks remain application-owned. Capture the actual commit, Go/dependency versions, dataset/model/index versions and command results in the capstone report. Local fake responses must remain labeled as fixtures.
