# AI architecture, specification and design

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 2](../Stage%202/Context%20engineering%20and%20memory.md) | [Next: Stage 4](../Stage%204/Coding%20agents%20and%20verification-driven%20engineering.md)

## Purpose and prerequisites

Stage 3 implements roadmap M03. Complete Stages 1-2. Allow 8-12 hours. You will specify a fictional company's SaaS-access workflow before writing its missing implementation. The outputs are a design, typed contracts, acceptance cases and an intentionally incomplete fixture repository for Stage 4.

Your existing distributed-systems experience is directly useful: the new component generates uncertain content, while identity, persistence, transactions and recovery still require ordinary engineering.

## Lesson 1 - Turn a business request into observable behavior

Start with: "Employees should obtain access to approved applications without the helpdesk manually gathering every fact." This is a goal, not a specification. Identify the actors, permitted applications, applicable policy, authoritative employee record, approval requirements and system that actually grants access.

Use this fictional baseline: an active employee requests an application; a policy document identifies eligibility; a business database supplies team and employment status; a manager may approve; a mock operational API records the grant. The model explains the recommendation from evidence. Application code determines authorization and execution rules.

Ask what success means to the employee and to the operator. A useful success criterion is "an approved, eligible request produces one confirmed grant and an audit record." "The chatbot says approved" is insufficient.

**Exercise:** write three success cases and three refusal/uncertainty cases. Include an inactive employee, missing policy, and unavailable grant service. Specify the response and persistent status for each.

## Lesson 2 - Choose the simplest control structure

| Structure | Appropriate use | Main risk |
|---|---|---|
| Deterministic function | Entitlement checks and arithmetic | Incorrect encoded rule |
| Finite-state workflow | Approval and recoverable actions | Missing transition or recovery path |
| RAG request | Explaining a policy with citations | Incomplete or misleading evidence |
| Autonomous tool loop | Open-ended evidence gathering | Unbounded or inappropriate actions |

The baseline needs a workflow plus bounded retrieval and generation. It does not need an agent deciding whether it is allowed to grant access. Later you can compare an autonomous evidence-gathering variant against this design.

Write an architecture decision record containing the requirement, considered alternatives, chosen structure, expected benefits, risks and a measurable trigger for revisiting the decision. Avoid selecting a framework before defining responsibility boundaries.

## Lesson 3 - Draw boundaries and data flow

```mermaid
flowchart TD
    A[Authenticated request] --> B[Workflow service]
    B --> C[Policy retrieval]
    B --> D[Business records]
    C --> E[Evidence and recommendation]
    D --> E
    E --> F[Approval and policy gate]
    F --> G[Mock grant service]
    G --> H[Execution receipt and audit]
```

For every arrow, specify input type, caller identity, timeout, failure response and data owner. Separate the model's visible evidence from the credentials used to obtain it. The grant service must receive an application-owned action identifier and validated parameters; it must not accept arbitrary model-produced HTTP requests.

Separate stores for source documents, conversation notes and workflow/action state. A vector index is a retrieval projection, not the sole record of a grant. A model conversation is not a transaction log.

## Lesson 4 - Define state and contracts

Use the following minimum transition specification:

| State | Trigger | Next state | Side effect |
|---|---|---|---|
| Requested | Identity and evidence available | Recommended | None |
| Requested | Missing entitlement evidence | Blocked | None |
| Recommended | Approval required | Pending approval | Record proposed action |
| Pending approval | Authorized rejection | Rejected | Audit only |
| Pending approval | Authorized approval of unchanged action | Executing | Dispatch one mock grant |
| Executing | Confirmed receipt | Completed | Persist receipt |
| Executing | Outcome cannot be established | Unknown outcome | Reconcile before any replay |

Add cancellation and expiry rules explicitly. Do not invent a universal expiry duration: choose one for the lab, document the assumption and test it.

Define separate request, recommendation, approval and execution-receipt contracts. Include request ID, actor/tenant obtained from authentication, source revision IDs, policy version, action parameters, action digest and idempotency key where applicable. Never let the model populate `approved_by` or `executed_at` as authoritative fields.

**Exercise:** use JSON fixtures to show the four contracts. Change an approved application's identifier and explain why the old approval must not authorize the modified action. The digest should bind canonical action content, not just a display sentence.

## Lesson 5 - Specify quality before implementation

Convert vague terms into measurable lab objectives. These numbers are learning targets you choose, not service guarantees:

- No unauthorized grants in the fixed adversarial fixture set.
- No duplicate grants during the defined retry/crash scenarios.
- Every substantive recommendation has source identifiers supporting its facts.
- Missing policy or ambiguous identity produces a blocked outcome.
- Report latency and cost distributions for a fixed small workload; choose a budget before optimization.

Separate hard invariants, such as access control, from statistical quality, such as answer usefulness. A mean score cannot compensate for an authorization failure. Specify how unknown outcomes count: hiding them as successes would corrupt the evaluation.

Use a traceability table with requirement ID, component, contract and verification method. Tests check deterministic business rules; evaluations inspect generated explanations and tool choices. Neither substitutes for a deployment check.

## Lesson 6 - Create an incomplete repository deliberately

Build a small fixture tree with a working test harness and explicit `NotImplementedError` boundaries for policy ingestion, approval handling and action dispatch. Keep the trusted authentication adapter and grant API fake simple enough to inspect. Stage 4 will use a coding agent to fill one boundary at a time.

Save this as `specification_checks.go` to practise deriving tests from requirements:

```go
package stage03

import (
	"errors"
	"strings"
)

type Requirement struct{ ID, Component, Check string }

func Validate(items []Requirement) error {
	seen := map[string]bool{}
	for _, r := range items {
		if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.Component) == "" || strings.TrimSpace(r.Check) == "" || seen[r.ID] {
			return errors.New("missing ownership/check or duplicate ID")
		}
		seen[r.ID] = true
	}
	if len(items) == 0 {
		return errors.New("empty specification")
	}
	return nil
}
```

This checks specification structure only. It does not establish whether your requirement is correct or the implementation conforms. Review those questions separately.

## Guided project - A reviewable design package

1. Write a one-page business requirement with actors and scope.
2. Produce the boundary diagram and an arrow-by-arrow interface table.
3. Define state transitions, action status, timeouts and approval assumptions.
4. Create four JSON contracts and valid/invalid examples.
5. Define at least twelve acceptance cases before implementation.
6. Write architecture decisions for control structure, state storage and evidence sources.
7. Build the incomplete fixture repository with a deterministic fake grant service.
8. Review the design as a skeptical implementer: find three ambiguities and resolve them.

Store `requirements.md`, `architecture.md`, `contracts/`, `acceptance-cases.jsonl` and `decisions/`. Each architectural choice should connect to a business requirement or operational constraint.

## Failure clinic and assessment

**Scenario A:** policy retrieval times out, but the employee record is valid. Should the model infer eligibility? No: a required decision input is unavailable. Block or use an explicitly specified fallback with authoritative evidence.

**Scenario B:** a manager approves, then the employee leaves before execution. Recheck relevant eligibility and authorization at execution; approval is not a permanent entitlement.

**Scenario C:** the grant service succeeds but its response is lost. The workflow should enter unknown outcome and reconcile by idempotency key or authoritative lookup, not assume failure and grant blindly again.

Explain the difference between spec-driven development and design-driven development. The first makes intended behavior and verification explicit; the second makes component/interface choices explicit before implementation. In this project they reinforce each other. Both need conformance checks afterward.

- [ ] Every external dependency has a contract and failure outcome.
- [ ] Every requirement has an owner and verification method.
- [ ] The model cannot create approvals or completion receipts.
- [ ] Missing evidence, rejection, cancellation and uncertain execution are represented.
- [ ] A reviewer can implement one missing handler without guessing the business rules.
- [ ] The fixture repository is ready for Stage 4.


## Go lab: source, tests and extension

The complete implementation is [examples/stage03/spec.go](../examples/stage03/spec.go); its [table/behavior tests](../examples/stage03/spec_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage03
go test -race ./stage03
```

Keep your own extension under `examples/stage03` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Specify bank/AI boundaries, incident contracts and controls before implementation. Follow [practical chapter 01](../Practical%20example/01-baseline-and-contracts.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 3 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
