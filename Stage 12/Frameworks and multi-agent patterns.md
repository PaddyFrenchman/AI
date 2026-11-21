# Frameworks and multi-agent patterns

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 11](../Stage%2011/Model%20Context%20Protocol%20in%20practice.md) | [Next: Stage 13](../Stage%2013/Evaluation%2C%20observability%20and%20regression%20engineering.md)

## Purpose and prerequisites

Stage 12 implements roadmap M12. Complete Stages 9-11. Allow 10-14 hours. You will compare the hand-built loop with a Go SDK-backed implementation, then test whether specialist agents improve a narrow task enough to justify coordination costs.

The goal is an evidence-based choice. A single-agent implementation that performs better is a successful outcome. Adding agents is an architectural experiment, not a completion metric.

## Lesson 1 - Preserve the same task across implementations

Freeze the repository assistant's tools, permissions, evidence contract and thirty-task evaluation set. Implement a second version using the official OpenAI Go model SDK plus the same Go controller. Compare orchestration responsibility, not different task definitions or hidden tool privileges.

A model SDK is not an agent/workflow engine. Your Go controller still owns sessions, tool dispatch, handoffs, approval, limits and recovery. The official Go client replaces API serialization/transport; do not attribute orchestration guarantees to it. Pin its resolved version and keep the request/validation contract identical to the raw HTTP path.

Compare one provider-hosted tool with your local tool contract where the provider supports it. Inspect data destination, permissions, output shape and billing separately; hosted execution does not remove your application's evidence and action checks. Record a capability as unavailable rather than silently replacing it with a different operation.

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

Save this dependency-free contract exercise as `agent_contracts.go`:

```go
package stage12

import (
	"context"
	"errors"
)

type Finding struct {
	Agent, Claim, Status string
	SourceIDs            []string
}

func Aggregate(items []Finding, allowed map[string]bool) ([]Finding, []Finding, error) {
	accepted, unresolved := []Finding{}, []Finding{}
	for _, item := range items {
		if item.Status != "supported" && item.Status != "uncertain" && item.Status != "failed" {
			return nil, nil, errors.New("invalid specialist status")
		}
		for _, id := range item.SourceIDs {
			if !allowed[id] {
				return nil, nil, errors.New("specialist exceeded source scope")
			}
		}
		if item.Status == "supported" && len(item.SourceIDs) > 0 {
			accepted = append(accepted, item)
		} else {
			unresolved = append(unresolved, item)
		}
	}
	return accepted, unresolved, nil
}

type Specialist func(context.Context) (Finding, error)

// Buffered delivery avoids stranded senders; specialists must honor cancellation.
func Parallel(ctx context.Context, jobs []Specialist) ([]Finding, error) {
	type result struct {
		index   int
		finding Finding
		err     error
	}
	ch := make(chan result, len(jobs))
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	for i, job := range jobs {
		go func(i int, job Specialist) { f, err := job(ctx); ch <- result{i, f, err} }(i, job)
	}
	out := make([]Finding, len(jobs))
	for range jobs {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case r := <-ch:
			if r.err != nil {
				return nil, r.err
			}
			out[r.index] = r.finding
		}
	}
	return out, nil
}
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

## Required architecture comparison - LangGraph and CrewAI

Explain the designs named in the supplied syllabus without requiring their runtimes. Use the official [LangGraph overview](https://docs.langchain.com/oss/python/langgraph/overview) and [CrewAI introduction](https://docs.crewai.com/en/introduction) as reading references. Record the documentation revision/date used and verify any claimed capability there. The entries below are comparison questions, not API equivalence claims.

| Comparison lens | Questions to answer | Required Go exercise |
|---|---|---|
| LangGraph-style graph/state orchestration | Who owns state, chooses edges, checkpoints, resumes and handles approval? | Draw nodes/edges, then implement explicit Stage 10 transitions and persisted state |
| CrewAI-style role/task orchestration | Who assigns work, scopes tools, orders dependent tasks and combines findings? | Define role/task contracts, a supervisor and independent bounded specialists |
| Cross-cutting guarantees | Where are retries, identity, budgets, side effects and recovery enforced? | Trace each guarantee to application code and demonstrate one failure per boundary |

Write a short decision record comparing a deterministic Go workflow, a single Go agent and a Go specialist system. Include when each is appropriate, required infrastructure, failure modes and measured coordination cost. No LangGraph or CrewAI package installation or non-Go executable example is required. Conceptual comparison does not establish hands-on proficiency in either framework.

Extend the guided project with a crash between specialist completion and aggregation. Persist task/run IDs and completed findings, resume without silently duplicating an external action, and preserve unresolved disagreements. The small in-memory parallel example alone does not satisfy this recovery requirement.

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

- [Official OpenAI Go client](https://github.com/openai/openai-go): compare the committed `integrations/openai` adapter with the raw HTTP baseline; do not mistake a model client for an orchestration framework.


## Go lab: source, tests and extension

The complete implementation is [examples/stage12/agents.go](../examples/stage12/agents.go); its [table/behavior tests](../examples/stage12/agents_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage12
go test -race ./stage12
```

Keep your own extension under `examples/stage12` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Compare single and specialist investigators with shared budgets and recoverable work ownership. Follow [practical chapter 06](../Practical%20example/06-agents-and-controlled-recovery.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 12 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
