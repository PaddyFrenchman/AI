# Context engineering and memory

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 1](../Stage%201/Model%20and%20API%20fundamentals.md) | [Next: Stage 3](../Stage%203/AI%20architecture%2C%20specification%20and%20design.md)

## Purpose and prerequisites

Stage 2 implements roadmap M02. Complete Stage 1 first: you need its request builder, typed response and distinction between evidence and trusted state. Allow 8-10 hours. The deliverable is a context assembler for a twenty-turn conversation, with a reproducible comparison of three history strategies.

A model can only work with what reaches its context. More material is not automatically better: it consumes capacity, increases processing cost and can bury the evidence that matters. Context engineering means selecting, arranging and accounting for that material deliberately.

## Lesson 1 - Classify the information before storing it

Separate five information classes. They have different lifetimes and different authority.

| Class | Example | Owner and lifetime |
|---|---|---|
| Application instructions | Answer from supplied evidence | Versioned application configuration |
| Current request | Review the cancellation implementation | One task, explicitly identified |
| Source evidence | A policy paragraph or issue acceptance criterion | Source identifier, revision and freshness |
| Conversation notes | A short description of earlier discussion | Replaceable, potentially lossy context |
| Durable state | Tenant, permissions, action status | Database/service, independent of the prompt |

An older message saying a user is an administrator is not an entitlement record. A summary saying an action completed is not an execution record. When context is discarded, authorization and job state must survive in their authoritative stores.

**Exercise:** take ten items from Stage 1's fictional issue conversation and assign each to a class. For each item, state whether it can be reconstructed and what would happen if it became stale. Keep this inventory in `context-inventory.md`.

## Lesson 2 - Budget the request explicitly

Choose a model-specific context capacity and output allowance, then reserve space for instructions and required facts before selecting optional history. Tokenize the actual serialized messages where a supported counter exists. Provider counts can include formatting overhead; reconcile estimates with returned usage rather than treating an approximation as exact.

For practice, use an artificial 2,000-unit budget: 300 instructions, 500 output, 200 required current facts and 1,000 optional context. Those are learning constraints, not claims about any model. Always record which counter you used.

Save the following dependency-free exercise as `context_budget.go`. It uses whitespace counts solely to test selection mechanics. Replacing the counter with a model-compatible tokenizer is a required integration exercise.

```go
package stage02

import (
	"errors"
	"sort"
)

type Item struct {
	ID, Text string
	Priority int
	Required bool
}

func Assemble(items []Item, budget int, count func(string) int) ([]Item, int, error) {
	if budget < 0 || count == nil {
		return nil, 0, errors.New("invalid budget or counter")
	}
	selected := []Item{}
	optional := []Item{}
	seen := map[string]bool{}
	used := 0
	for _, item := range items {
		if item.ID == "" || seen[item.ID] || count(item.Text) < 0 {
			return nil, 0, errors.New("invalid item")
		}
		seen[item.ID] = true
		if item.Required {
			selected = append(selected, item)
			used += count(item.Text)
		} else {
			optional = append(optional, item)
		}
	}
	if used > budget {
		return nil, 0, errors.New("required context exceeds budget")
	}
	sort.Slice(optional, func(i, j int) bool {
		if optional[i].Priority == optional[j].Priority {
			return optional[i].ID < optional[j].ID
		}
		return optional[i].Priority > optional[j].Priority
	})
	for _, item := range optional {
		size := count(item.Text)
		if size <= budget-used {
			selected = append(selected, item)
			used += size
		}
	}
	return selected, used, nil
}
```

This greedy selector is not an optimal packing algorithm. Its purpose is predictable policy: required facts cannot disappear silently. A later selector can consider relevance, recency and diversity, but should retain that invariant.

## Lesson 3 - History selection, summaries and compaction

Compare three strategies on the same conversation:

1. Full history until the configured budget refuses the request.
2. The most recent messages that fit, plus required current facts.
3. A versioned summary of older discussion, recent messages and selected evidence.

A summary should carry source references, unresolved questions, explicit user constraints and its coverage range. Store the original messages separately during this experiment so you can audit information loss. Do not summarize a summary repeatedly without checking drift.

Create twenty synthetic turns. In turn 2, establish that repository credentials are read-only. In turn 6, establish that a report concerns a feature branch. In turn 15, replace the branch with a different explicitly identified revision. At turn 20, ask for the current implementation status and permitted next action.

**Expected behavior:** use the current revision, preserve uncertainty about missing merge evidence and respect read-only permissions from trusted state. A history strategy that forgets these facts has failed even if its prose is fluent.

## Lesson 4 - Progressive disclosure and dynamic assembly

Do not load an entire codebase or every tool description into every request. Begin with a bounded inventory, then load the relevant file, section or tool contract. This introduces another retrieval step, so measure whether the saved context is worth the extra latency and risk of selecting the wrong material.

Assemble context from authenticated user properties, the current task, business rules, selected source passages and runtime status. Keep each entry's origin visible. A useful manifest contains item ID, source version, reason selected, token estimate and whether it was required. Never include an access token in that manifest.

**Lab:** expose a catalogue of ten document titles, load only two selected sections, then compare with sending all ten full documents. Include a misleading title so you can observe a discovery failure. The final answer must say when the selected sections do not answer the question.

## Lesson 5 - Stable prefixes and caching

Prompt caching is provider-specific. Stable reusable prefixes can help, but a consistent-looking prompt does not prove a cache hit. Inspect the provider's actual cache-related usage fields where available. Keep static instructions and schemas in deterministic order; place changing task data afterward. Do not move secrets or unauthorized content into a shared prefix to improve cache behavior.

Run repeated requests with identical prefixes, then vary the prefix ordering and task suffix independently. Record input tokens, reported cached tokens, latency and cost category. A provider may require a minimum prefix length; a tiny experiment might never qualify. Report that honestly. Caching is an optimization, not durable memory and not an authorization mechanism.

Consult the official OpenAI [prompt caching guide](https://developers.openai.com/api/docs/guides/prompt-caching) when performing the live experiment. Use the chosen provider's own documentation if your adapter targets another service.

## Guided project - A budgeted conversation assistant

1. Add an immutable context-item record and manifest to the Stage 1 program.
2. Implement the three history strategies behind the same interface.
3. Make the counter injectable and add a real model-compatible integration.
4. Create the twenty-turn fixture and five final questions requiring early, recent and conflicting facts.
5. Run every strategy on the same tasks, with the same model and output allowance.
6. Compare answer support, preserved constraints, estimated/actual input tokens, total calls and latency.
7. Force required facts to exceed the budget. Reject or ask for task narrowing; do not silently drop them.
8. Remove model-visible history and confirm that durable permissions remain unchanged.

Keep `conversation.jsonl`, `context-manifests.jsonl`, `comparison.csv` and a decision note. Save compacted summaries with a prompt/configuration version and the message range they cover.

## Failure clinic

| Symptom | Investigation | Corrective experiment |
|---|---|---|
| The assistant uses an old branch | Inspect selected revisions and summary age | Replace stale context; rerun fixed questions |
| A user constraint disappears | Compare original turns with summary | Make the constraint required, not merely recent |
| Cost rises despite fewer messages | Inspect actual token counts and extra model calls | Include summarization cost in the comparison |
| Cache hits do not appear | Check provider eligibility and actual prefix identity | Change only prefix length/order |
| A summary asserts completion | Locate original execution evidence | Restore uncertainty; keep status in trusted state |

## Assessment and completion

Explain why compaction can change meaning, why a cache cannot replace a database, and why total pipeline cost includes the summarization calls. Given an over-budget required set, identify the safe outcome before running the code.

**Answer guide:** summaries are lossy transformations; caches are service optimizations with provider-specific eligibility; durable facts require authoritative storage; required facts that cannot fit need an explicit task/context decision rather than silent removal.

- [ ] Produce the twenty-turn fixture and three strategy implementations.
- [ ] Show a reproducible manifest for each evaluated request.
- [ ] Demonstrate a real token-counting integration, separately from the toy counter.
- [ ] Detect a lost constraint and a stale-source error.
- [ ] Record cache measurements or a concrete unsupported/blocked result.
- [ ] Keep permissions unchanged when model context is removed.
- [ ] Explain the measured trade-off and select a default strategy.

The next stage uses these boundaries to design a complete business workflow.


## Go lab: source, tests and extension

The complete implementation is [examples/stage02/context.go](../examples/stage02/context.go); its [table/behavior tests](../examples/stage02/context_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage02
go test -race ./stage02
```

Keep your own extension under `examples/stage02` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Assemble a bounded incident context with source versions, observation times and explicit missing evidence. Follow [practical chapter 02](../Practical%20example/02-grounded-banking-knowledge.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 2 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
