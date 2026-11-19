# Stateful workflows and LangGraph

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 9](../Stage%209/Tool%20use%20and%20bounded%20agent%20loops.md) | [Next: Stage 11](../Stage%2011/Model%20Context%20Protocol%20in%20practice.md)

## Purpose and prerequisites

Stage 10 implements roadmap M10. Complete Stage 3's state specification and Stage 9's bounded loop. Allow 12-16 hours. You will implement a resumable approval workflow, first as a small graph and then with durable state and idempotent mock actions.

A workflow encodes known transitions. An autonomous loop chooses actions dynamically. Use the graph for approval and execution correctness; allow a bounded model step to gather evidence or draft a recommendation inside that structure.

## Lesson 1 - State is a contract

Define typed fields for request ID, authenticated actor, source revisions, recommendation, proposed action, approval, action status and execution receipt. Distinguish persistent state from transient model context. Use reducers only when multiple updates need well-defined combination; accidentally appending old approvals can be dangerous.

Document which node owns each field. A recommendation node cannot populate an authoritative approval or receipt. Keep the status transition table from Stage 3 as the conformance target, rather than letting graph shape define the business rules accidentally.

## Lesson 2 - Build and inspect a small graph

Install and lock the `langgraph` version in an isolated environment. The following local integration uses `StateGraph`, an in-memory checkpointer and an interrupt. Save as `approval_graph.py`:

```python
from typing import TypedDict
from langgraph.graph import StateGraph, START, END
from langgraph.checkpoint.memory import InMemorySaver
from langgraph.types import Command, interrupt

class State(TypedDict, total=False):
    request_id: str
    draft: str
    approved: bool
    status: str

def draft(state):
    return {"draft": "Proposed mock access request", "status": "drafted"}

def review(state):
    decision = interrupt({"request_id": state["request_id"],
                          "draft": state["draft"]})
    if not isinstance(decision, dict) or type(decision.get("approved")) is not bool:
        raise ValueError("Expected an explicit boolean decision")
    return {"approved": decision["approved"],
            "status": "approved" if decision["approved"] else "rejected"}

def mock_execute(state):
    # No real external action occurs in this introductory graph.
    return {"status": "mock_completed"}

builder = StateGraph(State)
builder.add_node("draft", draft)
builder.add_node("review", review)
builder.add_node("mock_execute", mock_execute)
builder.add_edge(START, "draft")
builder.add_edge("draft", "review")
builder.add_conditional_edges("review", lambda s: s["approved"],
                              {True: "mock_execute", False: END})
builder.add_edge("mock_execute", END)
graph = builder.compile(checkpointer=InMemorySaver())

if __name__ == "__main__":
    config = {"configurable": {"thread_id": "course-rejection"}}
    graph.invoke({"request_id": "r1"}, config)
    assert graph.get_state(config).interrupts
    graph.invoke(Command(resume={"approved": False}), config)
    assert graph.get_state(config).values["status"] == "rejected"
    print("Pause and rejection path passed")
```

The decision is supplied by a local test harness, not a production authentication mechanism. In-memory checkpoints survive only within the process lifetime. This example does not demonstrate crash recovery or authorize a real action.

## Lesson 3 - Interrupts and replay change side-effect design

On resumption, code around an interrupted node can run again according to the framework's execution semantics. Avoid external side effects before the interrupt. Separate proposal, approval and action nodes so their responsibilities are visible.

Test both approval and rejection using separate thread IDs. Reusing a thread identifies the same persisted workflow, not an arbitrary new request. Define the mapping between authenticated ownership and workflow/thread ID so another user cannot resume someone else's job by guessing its identifier.

**Lab:** add a counter before the interrupt, observe replay, and explain why it would be unsafe to place an unprotected external grant there. Then move side effects into the post-approval action node.

## Lesson 4 - Bind approval to a concrete action

Represent the proposed action canonically: tenant, target employee, application, access level and relevant policy revision. Compute a digest over the validated content. Store approval actor, decision, digest and expiry under trusted application control.

Before executing, verify actor permission, current eligibility, matching digest and valid approval lifetime. A changed target invalidates the old approval. A resumed job does not bypass permission revocation just because it was previously paused in an approved state.

**Exercise:** alter the application or access level after approval. The action must return to pending/blocked rather than execute under the original approval. Add a manager-rejection test and ensure no action dispatch occurs.

## Lesson 5 - Durable checkpoints and uncertain actions

Replace the in-memory checkpointer with a documented durable backend appropriate to your lab, such as SQLite for a single-process experiment or PostgreSQL for the broader service. Pin and record both graph and checkpoint integration versions. Verify persistence by ending the process and resuming in a new one; a second call in the same process does not prove durability.

The action API and workflow checkpoint are separate systems. If an action succeeds but the workflow crashes before recording it, checkpoint replay can dispatch it again. Use a stable idempotency key, persist an execution intent and reconcile with the action system's receipt.

Define `unknown_outcome` explicitly when confirmation is lost. Retry only after reconciliation establishes that doing so is safe. Checkpointing alone does not create exactly-once external execution.

## Lesson 6 - Failure, fallback and termination

Specify fallbacks for missing evidence, denied approval, expired approval, unavailable dependencies and cancellation. Keep rejected and failed distinct: rejection is an authorized business outcome; failure is an inability to complete processing.

Set graph step/recursion limits, operation deadlines and model/tool budgets. Bound any autonomous step inside the graph. A graph can still loop forever if conditional transitions never reach a terminal state.

## Guided project - Draft assistant and access workflow

First retain the original roadmap exercise: read a fictional issue and local files, then draft an implementation plan, test suggestions and a local Markdown comment. Model drafting as a graph with review and rejection states. Publish only to a local mock endpoint in this lab.

Then reuse the pattern for the Stage 3 access workflow:

1. Validate identity and evidence, and create a concrete proposal.
2. Pause for approval tied to the proposal digest.
3. Resume only through an authenticated application endpoint.
4. Reject changed parameters and revoked permissions.
5. Dispatch an idempotent mock action and record its receipt.
6. Kill the worker immediately after mock execution but before checkpoint confirmation.
7. Resume in a new process and reconcile without creating a second grant.
8. Demonstrate missing evidence, rejection, expiry, cancellation and dependency failure.

Deliver a state-transition table, graph implementation, durable checkpoint configuration, mock action API and traces for all recovery cases. Compare the graph with a plain deterministic state machine and Stage 9's autonomous loop on the same acceptance criteria.

## Assessment and completion

Explain why a checkpointer is not an external transaction coordinator, why a thread ID requires ownership checks, and why approval of a sentence is weaker than approval of a canonical action. **Answer guide:** side effects and state writes can fail independently; job identifiers are locators, not permissions; an action digest binds the exact material parameters.

- [ ] Build typed state, conditional edges and explicit terminal statuses.
- [ ] Demonstrate interrupt, approval and rejection.
- [ ] Resume after a real process restart with durable storage.
- [ ] Invalidate changed or expired approval and recheck permissions.
- [ ] Recover the action-before-checkpoint crash without duplication.
- [ ] Explain when a simple state machine is preferable.

## Primary references

- [LangGraph Graph API](https://docs.langchain.com/oss/python/langgraph/graph-api)
- [Interrupt and resumption semantics](https://docs.langchain.com/oss/python/langgraph/interrupts)
- [Persistence and checkpointing](https://docs.langchain.com/oss/python/langgraph/persistence)

## Working directory and verification boundary

Create `Stage 10/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
