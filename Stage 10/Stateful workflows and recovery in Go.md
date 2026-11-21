# Stateful workflows and recovery in Go

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 9](../Stage%209/Tool%20use%20and%20bounded%20agent%20loops.md) | [Next: Stage 11](../Stage%2011/Model%20Context%20Protocol%20in%20practice.md)

## Purpose and prerequisites

Stage 10 implements roadmap M10. Complete Stage 3's state specification and Stage 9's bounded loop. Allow 12-16 hours. You will implement a resumable approval workflow, first as typed Go transitions and then with durable state and idempotent mock actions.

A workflow encodes known transitions. An autonomous loop chooses actions dynamically. Use the graph for approval and execution correctness; allow a bounded model step to gather evidence or draft a recommendation inside that structure.

## Lesson 1 - State is a contract

Define typed fields for request ID, authenticated actor, source revisions, recommendation, proposed action, approval, action status and execution receipt. Distinguish persistent state from transient model context. Use reducers only when multiple updates need well-defined combination; accidentally appending old approvals can be dangerous.

Document which node owns each field. A recommendation node cannot populate an authoritative approval or receipt. Keep the status transition table from Stage 3 as the conformance target, rather than letting graph shape define the business rules accidentally.

## Lesson 2 - Implement typed transitions in Go

Use explicit state values, a typed `Action`, a canonical digest and transition functions returning errors. The committed example stores `pending_approval`, `approved`, `rejected`, `executing`, `completed` and `unknown_outcome`. No model can populate an authoritative receipt or approval actor.

```go
package stage10

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Action struct{ Tenant, Employee, Application, Access string }
type State struct{ ID, Digest, Status, Receipt string }

func Digest(action Action) string {
	data, _ := json.Marshal(action)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Save is a POSIX local-file checkpoint, not multi-replica concurrency control.
func Save(path string, s State) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".workflow-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
func Load(path string) (State, error) {
	var s State
	data, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

// The application must authenticate/authorize the decision before invoking this.
func Decide(s State, current Action, approve bool) (State, error) {
	if s.Status != "pending_approval" || s.Digest != Digest(current) {
		return s, errors.New("state or approved-action digest mismatch")
	}
	if approve {
		s.Status = "approved"
	} else {
		s.Status = "rejected"
	}
	return s, nil
}
func Execute(path string, current Action, perform func(string) (string, error)) (State, error) {
	s, err := Load(path)
	if err != nil {
		return s, err
	}
	if s.Status != "approved" || s.Digest != Digest(current) {
		return s, errors.New("execution not authorized by state")
	}
	s.Status = "executing"
	if err = Save(path, s); err != nil {
		return s, err
	}
	receipt, actionErr := perform(s.ID)
	if actionErr != nil {
		s.Status = "unknown_outcome"
	} else {
		s.Status = "completed"
		s.Receipt = receipt
	}
	if err = Save(path, s); err != nil {
		return s, err
	}
	return s, actionErr
}
```

The application authenticates and authorizes the caller before invoking `Decide`; the digest/state checks are additional gates, not a replacement for identity. The example deliberately omits approval expiry, policy-revision/freshness fields and multi-replica locking. Add relevant policy/freshness inputs to the action digest in the guided project; these are explicit project requirements rather than hidden guarantees of the small helper.

## Lesson 3 - Persist intent before effects and stop uncertain replay

`Execute` writes an executing intent before calling the mock action. It records a receipt only on confirmed success; a failed/lost confirmation becomes unknown outcome. A later call cannot blindly execute that state again. Reconciliation must consult the action service by stable request/idempotency key and then persist the confirmed result.

`Save` uses a temporary file, file sync, rename and parent-directory sync on the lab's POSIX filesystem. It illustrates local checkpoint mechanics, not a distributed transaction or concurrency-safe job store. Test persistence by a real process restart in the guided project; rereading JSON in one test process proves only the serialization/checkpoint contract.

For a production-style extension, implement a PostgreSQL store with revision/version checks and transactions. Persist an action outbox/intent as required by the design. A Go workflow engine can be compared later, but the required course does not depend on a non-Go graph framework.

## Lesson 4 - Bind approval to a concrete action

Represent the proposed action canonically: tenant, target employee, application, access level and relevant policy revision. Compute a digest over the validated content. Store approval actor, decision, digest and expiry under trusted application control.

Before executing, verify actor permission, current eligibility, matching digest and valid approval lifetime. A changed target invalidates the old approval. A resumed job does not bypass permission revocation just because it was previously paused in an approved state.

**Exercise:** alter the application or access level after approval. The action must return to pending/blocked rather than execute under the original approval. Add a manager-rejection test and ensure no action dispatch occurs.

## Lesson 5 - Durable checkpoints and uncertain actions

Extend the local checkpoint example with a PostgreSQL-backed Go store and explicit compare-and-swap/version checks. Pin the SQL driver and migrations. Verify persistence by ending the process and resuming in a new one; a second call in the same process does not prove durability.

The action API and workflow checkpoint are separate systems. If an action succeeds but the workflow crashes before recording it, checkpoint replay can dispatch it again. Use a stable idempotency key, persist an execution intent and reconcile with the action system's receipt.

Define `unknown_outcome` explicitly when confirmation is lost. Retry only after reconciliation establishes that doing so is safe. Checkpointing alone does not create exactly-once external execution.

## Lesson 6 - Failure, fallback and termination

Specify fallbacks for missing evidence, denied approval, expired approval, unavailable dependencies and cancellation. Keep rejected and failed distinct: rejection is an authorized business outcome; failure is an inability to complete processing.

Set workflow transition/iteration limits, operation deadlines and model/tool budgets. Bound any autonomous step inside the graph. A graph can still loop forever if conditional transitions never reach a terminal state.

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

Deliver a state-transition table, Go workflow implementation, durable checkpoint configuration, mock action API and traces for all recovery cases. Compare the graph with a plain deterministic state machine and Stage 9's autonomous loop on the same acceptance criteria.

## Assessment and completion

Explain why a checkpointer is not an external transaction coordinator, why a workflow ID requires ownership checks, and why approval of a sentence is weaker than approval of a canonical action. **Answer guide:** side effects and state writes can fail independently; job identifiers are locators, not permissions; an action digest binds the exact material parameters.

- [ ] Build typed state, conditional edges and explicit terminal statuses.
- [ ] Demonstrate interrupt, approval and rejection.
- [ ] Resume after a real process restart with durable storage.
- [ ] Invalidate changed or expired approval and recheck permissions.
- [ ] Recover the action-before-checkpoint crash without duplication.
- [ ] Explain when a simple state machine is preferable.

## Primary references

- [Go file and root-scoped APIs](https://pkg.go.dev/os)
- [Go context cancellation](https://pkg.go.dev/context)
- [Go database integration](https://go.dev/doc/tutorial/database-access)


## Go lab: source, tests and extension

The complete implementation is [examples/stage10/workflow.go](../examples/stage10/workflow.go); its [table/behavior tests](../examples/stage10/workflow_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage10
go test -race ./stage10
```

Keep your own extension under `examples/stage10` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Persist asynchronous investigations and test idempotency, cancellation races and uncertain-action reconciliation. Follow [practical chapter 04](../Practical%20example/04-asynchronous-state-and-cancellation.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 10 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
