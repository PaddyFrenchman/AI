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

Save this as `specification_checks.py` to practise deriving tests from requirements:

```python
from dataclasses import dataclass

@dataclass(frozen=True)
class Requirement:
    id: str
    component: str
    check: str

def validate_spec(requirements):
    ids = [r.id for r in requirements]
    if len(ids) != len(set(ids)):
        raise ValueError("Duplicate requirement IDs")
    if any(not r.component.strip() or not r.check.strip() for r in requirements):
        raise ValueError("Requirement lacks an owner or verification")
    return True

if __name__ == "__main__":
    assert validate_spec([
        Requirement("AUTH-1", "grant gate", "inactive employee is denied"),
        Requirement("EXEC-1", "dispatcher", "duplicate key grants once"),
    ])
    try:
        validate_spec([Requirement("Q-1", "", "sounds good")])
    except ValueError:
        pass
    else:
        raise AssertionError("Incomplete specification accepted")
    print("Specification ownership checks passed")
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

## Working directory and verification boundary

Create `Stage 3/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
