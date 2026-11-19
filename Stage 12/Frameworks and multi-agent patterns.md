# Frameworks and multi-agent patterns

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 11](../Stage%2011/Model%20Context%20Protocol%20in%20practice.md) | [Next: Stage 13](../Stage%2013/Evaluation%2C%20observability%20and%20regression%20engineering.md)

## Purpose and prerequisites

Stage 12 implements roadmap M12. Complete Stages 9-11. Allow 10-14 hours. You will compare the hand-built loop with an SDK implementation, then test whether specialist agents improve a narrow task enough to justify coordination costs.

The goal is an evidence-based choice. A single-agent implementation that performs better is a successful outcome. Adding agents is an architectural experiment, not a completion metric.

## Lesson 1 - Preserve the same task across implementations

Freeze the repository assistant's tools, permissions, evidence contract and thirty-task evaluation set. Implement a second version using the OpenAI Agents SDK, or an explicitly documented equivalent if access differs. Compare orchestration responsibility, not different task definitions or hidden tool privileges.

Study sessions, tool wrappers, output types, handoffs, guardrails and tracing in the selected SDK's official documentation. Pin actual versions and exact model configuration. An SDK can simplify wiring, but authorization, semantic correctness and side-effect reconciliation remain application concerns.

Compare one SDK-hosted tool with your local tool contract where the provider supports it. Inspect data destination, permissions, output shape and billing separately; hosted execution does not remove your application's evidence and action checks. Record a capability as unavailable rather than silently replacing it with a different operation.

**Exercise:** make a responsibility table showing which code moved into the SDK and which stayed in your application. Include retries, context retention, cancellation, tool validation and evidence checks. Verify behavior rather than inferring it from a feature name.

## Lesson 2 - Understand the coordination patterns

| Pattern | Control ownership | Suitable experiment |
|---|---|---|
| Router | Application/model selects one specialist | Repository question versus policy question |
| Supervisor | One coordinator asks specialists for results | Research plus evidence review |
| Delegation | Parent retains task ownership | Ask a narrow expert to inspect one contract |
| Handoff | Task ownership moves to another agent | Transfer to a distinct interaction workflow |
| Parallel specialists | Independent bounded work, then aggregation | Inspect two unrelated modules |

Do not call every nested model call a new agent. Define its goal, context, tools, state ownership and termination. Parallelism only helps when the subtasks can proceed independently; dependencies still need sequencing.

## Lesson 3 - Use typed cross-agent contracts

Pass a question, scope, budget and allowed source IDs to a specialist. Require findings, cited evidence, uncertainty and execution status back. A prose message saying "looks fine" is difficult to validate or aggregate.

Save this dependency-free contract exercise as `agent_contracts.py`:

```python
from dataclasses import dataclass

@dataclass(frozen=True)
class Finding:
    agent: str
    claim: str
    source_ids: tuple[str, ...]
    status: str

def aggregate(findings, allowed):
    accepted, unresolved = [], []
    for item in findings:
        if item.status not in {"supported", "uncertain", "failed"}:
            raise ValueError("Unknown specialist status")
        if set(item.source_ids) - set(allowed):
            raise ValueError("Specialist cited inaccessible evidence")
        if item.status == "supported" and item.source_ids:
            accepted.append(item)
        else:
            unresolved.append(item)
    return accepted, unresolved

if __name__ == "__main__":
    accepted, unresolved = aggregate([
        Finding("reader", "A test exists", ("file-1",), "supported"),
        Finding("reviewer", "Execution was not observed", (), "uncertain"),
    ], {"file-1"})
    assert len(accepted) == len(unresolved) == 1
    print("Cross-agent scope and status checks passed")
```

As in Stage 1, source membership is not semantic proof. A final reviewer must verify that the passage supports the claim. Preserve disagreements rather than silently converting them into consensus.

## Lesson 4 - Isolate context, credentials and shared state

Give a reader only the source material needed for its task. Give a reviewer the claim and evidence, not an instruction to agree with the reader. Separate tool credentials by role where possible. Passing an admin token in a shared transcript defeats role isolation even if the agent descriptions sound distinct.

Choose one owner for workflow state. Specialists should return proposals/results through contracts rather than racing to update approvals or status. Aggregate immutable results with provenance. If two agents disagree, identify the source/version and testable fact behind the disagreement.

**Lab:** place an irrelevant secret-like fixture in the coordinator's context and confirm it is absent from specialist inputs. Ask one specialist to return a source outside its allowed scope and verify rejection before aggregation.

## Lesson 5 - Bound the combined system

Per-agent limits do not automatically create a useful global limit. Reserve a shared run budget for all model/tool calls and cancel remaining work when the overall deadline expires. Account for failed and retried specialist calls, not only successful final responses.

Measure sequential and parallel variants separately. Parallel agents may reduce wall time while increasing total tokens and provider concurrency. A supervisor also creates a new failure point: it can omit a specialist's caveat or invent agreement.

Add a failed specialist, a slow specialist, contradictory findings and a cancellation mid-run. Define whether the system can return a partial answer or must block. Partial results need explicit coverage and uncertainty, not an unqualified success label.

## Lesson 6 - Compare frameworks and patterns fairly

Use the same thirty cases, corpus revision, permission fixtures and scoring rubric. Run repeated trials for non-deterministic outputs and retain per-case results, not just averages.

Report supported task completion, incorrect claims, unauthorized attempts/executes, tool counts, latency distribution, spend, implementation complexity and failure diagnostics. A larger solution must earn its maintenance and coordination costs through measured benefits or necessary permission separation.

## Guided project - A framework and specialist comparison

1. Freeze the Stage 9 custom-loop baseline.
2. Rebuild it with the selected SDK and identical tool contracts.
3. Implement a router choosing repository or policy expertise.
4. Implement a bounded reader/reviewer supervisor arrangement.
5. Demonstrate one delegation and one genuine task handoff; explain the ownership difference.
6. Test context isolation, missing specialists, contradictions and global-budget exhaustion.
7. Run the fixed evaluation set on all variants.
8. Write a deployment decision selecting the simplest justified design.

Keep orchestration diagrams, role permission/context tables, typed messages, benchmark results and three failure traces. Your README should explain why the winning design suits the task rather than advertise its agent count.

## Assessment and completion

Explain why two agents can share the same mistaken assumption, why a reviewer should see source evidence, and why parallel work can be faster but more expensive. **Answer guide:** model agreement is correlated evidence at best; claims need external support; concurrency changes elapsed time without removing total work.

- [ ] Compare custom loop and SDK against identical tasks.
- [ ] Demonstrate router, supervisor, delegation and handoff mechanics.
- [ ] Validate cross-agent contracts and evidence scope.
- [ ] Isolate context and credentials and define shared-state ownership.
- [ ] Enforce a global budget and diagnose a failed specialist.
- [ ] Select an architecture using measured trade-offs.

## Primary reference

- [Official OpenAI agents documentation](https://developers.openai.com/api/docs/guides/agents): follow its current Agents SDK links for the version you install; keep the original hand-built controller as your comparison baseline.

## Working directory and verification boundary

Create `Stage 12/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
