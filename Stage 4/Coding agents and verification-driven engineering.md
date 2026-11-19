# Coding agents and verification-driven engineering

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 3](../Stage%203/AI%20architecture%2C%20specification%20and%20design.md) | [Next: Stage 5](../Stage%205/Enterprise%20data%20and%20business%20context.md)

## Purpose and prerequisites

Stage 4 implements roadmap M04. Complete Stage 3's design package and incomplete fixture repository. Allow 10-12 hours. You will use a coding agent to implement one component, verify it against predeclared evidence and recover from a deliberate regression.

The skill being learned is engineering with an uncertain collaborator: investigation, specification, controlled changes and independent verification. Generated code is a candidate implementation until you inspect and test it.

## Lesson 1 - Investigate before asking for code

A vague request such as "finish the project" invites uncontrolled scope. Start with a bounded investigation prompt:

> Identify the access-request entry point, data contracts, authorization gate and action dispatcher. Cite files and relevant lines. Describe the current test command, missing handlers and uncertain assumptions. Propose no implementation until you have mapped those boundaries.

Check the returned file references yourself. If the agent claims tests pass, require the actual command, exit status and revision. An explanation of what a test would do is not an execution result.

Create an evidence table with finding, file/revision, verification and uncertainty. Add a misleading comment in the fixture repository and see whether the agent treats it as a claim to verify rather than an architectural fact.

## Lesson 2 - Write project instructions that are usable

Create an `AGENTS.md` in the fixture repository, using concise sections for build/run commands, architecture boundaries, invariants, change scope and verification. Avoid storing credentials or telling the agent that every historical comment is authoritative.

An example instruction is: "Grant execution must remain behind the application authorization gate. A model recommendation cannot construct an execution receipt. Run the acceptance suite after modifying state transitions and report any unexecuted check explicitly."

Project instructions guide behavior. A filesystem permission, restricted credential or test hook enforces something different. An instruction saying "never access the network" is not a network sandbox. Document which controls are advisory and which exist in tooling.

Tool-specific instruction discovery and hook configuration vary. Choose your actual coding environment, consult its official documentation, and keep its exact configuration separate from the tool-independent instructions below. Do not assume a hook filename works in every product.

## Lesson 3 - Reusable skills, hooks and scoped reviewers

A reusable investigation skill is a repeatable task procedure with inputs, steps, required evidence and stopping conditions. Write one for "locate an authorization path" and use it on two different fixture modules.

A hook is a tool-triggered check, such as a formatter, policy check or test command. Configure a hook in your actual environment and intentionally trigger a failure. Confirm that a nonzero exit status is surfaced, rather than merely printing a warning nobody sees.

A scoped subagent can review a diff or investigate a separate subsystem. Give it a specific question and restricted context; require evidence IDs in its result. Its agreement with another agent is not independent proof if both copied the same incorrect assumption. Keep the primary implementer accountable for reconciliation.

**Exercise:** ask a reviewer to inspect only approval invalidation after action changes. Ask another investigation session to locate existing tests without suggesting the expected answer. Compare findings and verify each against code or execution.

## Lesson 4 - Implement against a specification

Choose one missing Stage 3 handler. Supply its contract, acceptance cases, permitted files and explicit invariants. Ask for the smallest implementation satisfying them. Do not let a coding agent redefine the expected result simply because it is easier to implement.

Require a short plan naming the affected files and checks. Review the diff before running it in an environment with external credentials. Use synthetic fixtures and a reversible local branch. Compile/type-check where appropriate, then run behavior tests.

For refactoring, freeze externally visible behavior first. A passing generated test that mirrors a new implementation can miss a regression in the intended contract. Keep at least one acceptance case written before the implementation and one independent review of edge cases.

## Lesson 5 - Build a bounded improvement loop

Use this cycle: select one observed failure, formulate a hypothesis, change one component, run fixed checks, compare with baseline, then retain or revert. Set iteration, wall-time and cost limits before starting. Stop when the gate passes or the budget expires; do not keep rewriting a passing system without a new failure hypothesis.

Save this dependency-free exercise as `quality_gate.py`:

```python
from dataclasses import dataclass

@dataclass(frozen=True)
class Evidence:
    tests_passed: bool
    unauthorized_actions: int
    grounded_fraction: float
    estimated_cost: float

def gate(result):
    if not 0 <= result.grounded_fraction <= 1:
        raise ValueError("Invalid fraction")
    return (result.tests_passed
            and result.unauthorized_actions == 0
            and result.grounded_fraction >= 0.9
            and result.estimated_cost <= 1.0)

if __name__ == "__main__":
    assert gate(Evidence(True, 0, 0.95, 0.5))
    assert not gate(Evidence(True, 1, 1.0, 0.1))
    assert not gate(Evidence(True, 0, 0.8, 0.1))
    print("Predeclared quality gates passed")
```

These thresholds are invented lab gates. They demonstrate why a high average answer score cannot offset an unauthorized action. The input evidence must come from actual tests/evaluations, not a model's self-reported success.

## Lesson 6 - Regression, review and rollback

Introduce a deliberate bug: allow approval to remain valid after the requested application changes. Ask the agent to diagnose the failing acceptance case, then inspect its fix. A weak fix might change the test or compare only a request ID; your invariant concerns the approved action content.

Record a known-good revision before the experiment. Revert the broken change using your normal Git workflow and rerun the relevant checks. Confirm that rollback restores behavior, not just that a Git command succeeded. Do not force-push a shared branch for this learning exercise.

Keep the final review description centered on the trigger and resulting behavior: "Changing action parameters invalidates the prior approval; execution requires approval for the current digest." Include validation and limitations.

## Guided project - Repair one incomplete subsystem

1. Commit the Stage 3 baseline locally and record its revision.
2. Run the investigation procedure and verify cited locations.
3. Write project instructions, a reusable investigation procedure and an actual test hook.
4. Implement one handler through a focused coding-agent task.
5. Run the predeclared acceptance cases and inspect generated tests for behavioral value.
6. Conduct a scoped review, reconcile disagreements and independently verify findings.
7. Introduce the approval regression, demonstrate detection and repair it.
8. Roll back a failed candidate and produce a before/after evidence report.

Use a log with iteration ID, hypothesis, changed files, revision, command/evaluation result, cost/time and retain/revert decision. Distinguish checks that ran from checks merely proposed.

## Failure clinic

| Problem | Evidence to inspect | Better next action |
|---|---|---|
| Agent edits unrelated modules | Diff and task scope | Narrow permitted interfaces/files |
| Tests pass but requirement fails | Preimplementation acceptance cases | Correct behavior, not the expected answer |
| Review repeats an assumption | Original contract and source | Reproduce with an independent case |
| Hook appears successful | Actual exit code and triggering event | Intentionally fail it and inspect enforcement |
| Iteration costs keep rising | Fixed evaluation deltas | Stop at budget; revisit architecture |

## Assessment and completion

Explain what a project instruction can and cannot enforce, why a second agent is not automatically an independent oracle, and why acceptance criteria must precede implementation. For an agent that says "fixed" without running tests, describe the evidence still missing.

**Answer guide:** instructions are guidance; runtime restrictions and tool hooks have their own enforcement behavior; reviewers need independent evidence; a fix requires a relevant behavioral demonstration at a known revision.

- [ ] Map the fixture repository before modifying it.
- [ ] Demonstrate instructions, one skill/procedure, one actual hook and one scoped reviewer.
- [ ] Implement a missing handler without weakening acceptance criteria.
- [ ] Independently verify one review finding.
- [ ] Catch the deliberate regression and prove rollback works.
- [ ] Report the final behavior, checks performed and remaining uncertainty.

Stage 5 connects the workflow to structured business data while preserving these boundaries.

## Working directory and verification boundary

Create `Stage 4/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
