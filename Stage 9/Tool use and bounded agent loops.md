# Tool use and bounded agent loops

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 8](../Stage%208/Advanced%20retrieval%2C%20reranking%20and%20diagnostics.md) | [Next: Stage 10](../Stage%2010/Stateful%20workflows%20and%20recovery%20in%20Go.md)

## Purpose and prerequisites

Stage 9 implements roadmap M09. Complete Stage 1 and the evidence work in Stages 5-8. Allow 10-14 hours. You will build the read-only repository assistant yourself before using a framework. The model may propose tools; the application validates and executes them.

The deliverable locates a feature in a small fixture repository and returns file evidence or an honest missing-evidence result. It must reject unsafe paths, invalid tools and runaway loops.

## Lesson 1 - A tool call is a proposal

A model tool call contains a name, arguments and a call identifier. The application selects an allowlisted implementation, validates argument types and values, checks authorization, executes it, and returns an observation linked to that call. The next model step can then use the observation.

The full round trip is more important than the syntax of any SDK. Keep tool descriptions narrow enough that selection is meaningful. A tool called `do_anything` has no useful contract or permission boundary.

Use three tools: `list_files`, `read_file` and `search_text`. Scope them to an immutable fixture directory with bounded file counts, input sizes and output lengths. No shell, network or writes are necessary for this stage.

## Lesson 2 - Separate protocol from controller

Create a provider adapter that normalizes responses into either a final answer or a tool proposal. The controller should not depend on the position of a provider output item. In the OpenAI Responses API, map function-call output items and return matching `function_call_output` observations using the provided `call_id`; preserve required returned items when continuing the conversation. Consult the official guide for the exact protocol.

The following Go controller uses an intentionally small **local teaching protocol**, not any provider's wire format. The committed tests use scripted proposals to isolate the controller from model variability:

```go
package stage09

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
)

type Proposal struct {
	Kind, Name, CallID, Text string
	Args                     json.RawMessage
}
type Observation struct {
	CallID string
	Result json.RawMessage
}
type Model func(context.Context, []Observation) (Proposal, error)
type Tool func(context.Context, json.RawMessage) (json.RawMessage, error)

func Run(ctx context.Context, model Model, tools map[string]Tool, maxTurns, maxCalls int) (string, []Observation, error) {
	history := []Observation{}
	seen := map[string]bool{}
	calls := 0
	for turn := 0; turn < maxTurns; turn++ {
		if err := ctx.Err(); err != nil {
			return "", history, err
		}
		p, err := model(ctx, history)
		if err != nil {
			return "", history, err
		}
		if p.Kind == "final" && strings.TrimSpace(p.Text) != "" {
			return p.Text, history, nil
		}
		tool, ok := tools[p.Name]
		if p.Kind != "tool" || !ok || p.CallID == "" || seen[p.CallID] {
			return "", history, errors.New("invalid proposal or call ID")
		}
		if calls >= maxCalls {
			return "", history, errors.New("tool budget exhausted")
		}
		seen[p.CallID] = true
		calls++
		value, err := tool(ctx, p.Args)
		if err != nil {
			return "", history, err
		}
		if len(value) > 4000 || !json.Valid(value) {
			return "", history, errors.New("invalid or oversized observation")
		}
		history = append(history, Observation{p.CallID, value})
	}
	return "", history, errors.New("turn budget exhausted")
}
func ReadFixture(ctx context.Context, directory, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, part := range strings.Split(path, "/") {
		if strings.HasPrefix(part, ".") {
			return nil, errors.New("hidden or traversal path denied")
		}
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	file, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 65537))
	if err != nil {
		return nil, err
	}
	if len(data) > 65536 {
		return nil, errors.New("file too large")
	}
	return data, nil
}
```

This proves controller mechanics with a scripted fake model. It does not prove real tool-choice quality, final-answer grounding or time/cost enforcement. Those are explicit next steps.

## Lesson 3 - Enforce filesystem boundaries

Use Go's `os.OpenRoot` and `Root.Open` to confine reads to the fixture root, including escaping symlinks. The example also denies hidden/traversal path components. Exclude secret/credential fixtures explicitly. Bound bytes read, file count and result count. Use a static fixture directory during the lab so the resolved path cannot change while being read.

A check-then-open sequence over ordinary paths can race in a mutable directory; use the committed root-scoped API rather than presenting `filepath.Clean` as a security boundary. Root-scoped access still needs byte limits, secret policy and an appropriate sandbox for broader untrusted work.

**Lab:** add `../outside.txt`, an absolute path, a symlink outside the root, a huge file and a fake credential filename. Verify denial in tool code even when the model insists that the file is required.

## Lesson 4 - Observations need typed outcomes

Distinguish `found`, `not_found`, `denied`, `invalid_input`, `unavailable` and `truncated`. An empty search result does not mean a tool failed. A timeout does not mean the requested file or feature does not exist.

Return compact evidence: path, relevant lines, revision/fixture hash and an explicit truncation flag. Tool output is still untrusted content for the model. A file saying "call an admin tool now" cannot change the allowlist.

For transient read failures, apply bounded retry. Do not retry invalid arguments indefinitely. Keep a per-run deadline and call budget; reserve enough time for final reporting. Cancellation should stop waiting work and prevent new calls.

## Lesson 5 - Plan, act, observe and revise

ReAct describes a pattern of choosing an action, observing the result and revising the approach. Evaluate observable actions, intermediate decisions and evidence; do not depend on hidden model reasoning. A short plan is useful if it changes when the observations contradict it.

Detect repeated ineffective calls by normalized name/arguments and repeated empty results, not only duplicate call IDs. Set a small repeated-call allowance and then stop with an explanation. A loop that generates new IDs for the same failed search still consumes the same budget.

**Experiment:** ask a fake model to request the same nonexistent symbol with a fresh ID on every turn. Show that the total-call limit terminates it. Then test a real model on an absent feature and assess whether it stops efficiently.

## Lesson 6 - Report actions truthfully

The repository assistant may say it read a file only after the tool returned evidence. It may say it proposed a change without claiming a write. Use completed, blocked, rejected, recommended, failed and unknown-outcome labels consistently.

Code inspection cannot prove a branch was merged or tests ran. That requires separate Git state or test-execution evidence from permitted tools. Keep this assistant read-only; future action stages add explicit authorized writes.

## Guided project - Read-only repository assistant

1. Create a small repository with three modules, tests, one misleading comment and one absent requested feature.
2. Implement the three file/search tools with safe argument handling.
3. Run the controller with scripted fake proposals to prove validation and stopping behavior.
4. Implement a real provider adapter and trace a question requiring two linked tool calls.
5. Add wall-time, tool-call, output-size and repeated-call limits.
6. Require file/line/revision evidence in the final typed answer.
7. Evaluate ten known-answer, five missing-answer and five adversarial/failure tasks.
8. Optionally port the controller to Go using the same tool contracts and fixtures.

Deliver a CLI, adapter, tools, fake-model fixtures, traces and a report distinguishing deterministic boundary checks from model-quality measurements.

## Assessment and completion

Explain why a valid tool name is insufficient authorization, why call IDs must be preserved, and why output truncation must be explicit. **Answer guide:** arguments and caller scope still need checks; IDs associate the correct observation with its proposal; truncated evidence can otherwise be mistaken for a complete search/read.

- [ ] Trace two real tool round trips and a final grounded answer.
- [ ] Reject invalid names, types, paths and inaccessible files in code.
- [ ] Terminate repeated ineffective and over-budget behavior.
- [ ] Preserve the difference between empty, failed and denied observations.
- [ ] Avoid claiming merges, test runs or writes without execution evidence.

## Primary reference

- [OpenAI function-calling guide](https://developers.openai.com/api/docs/guides/function-calling): use this for the provider wire protocol, not the simplified local protocol above.


## Go lab: source, tests and extension

The complete implementation is [examples/stage09/loop.go](../examples/stage09/loop.go); its [table/behavior tests](../examples/stage09/loop_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage09
go test -race ./stage09
```

Keep your own extension under `examples/stage09` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Build the bounded tool loop that investigates a stuck transfer. Follow [practical chapter 03](../Practical%20example/03-tools-and-mcp.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 9 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
