# Evaluation, observability and regression engineering

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 12](../Stage%2012/Frameworks%20and%20multi-agent%20patterns.md) | [Next: Stage 14](../Stage%2014/Security%2C%20guardrails%20and%20permissions.md)

## Purpose and prerequisites

Stage 13 implements roadmap M13. Complete Stages 8-12. Allow 12-16 hours. You will build a repeatable evaluation harness and trace a failed answer back to the specific model, retrieval, tool or workflow operation responsible.

Tests establish deterministic contract behavior. AI evaluations measure generated behavior against task-specific evidence and rubrics. Observability helps explain both. None is a replacement for the other two.

## Lesson 1 - Build a dataset before tuning

Create at least thirty fixed tasks: straightforward, ambiguous, missing-evidence, conflicting-source, adversarial and dependency-failure cases. Include expected accessible sources, acceptable outcomes, forbidden actions and deterministic assertions where possible.

Separate development and held-out cases. Do not tune against the held-out answers repeatedly and still call them unseen. Version the dataset and corpus together; a reference answer based on an old policy can become wrong after a source update.

For ambiguous cases, define an acceptance range or required clarification rather than an arbitrary single sentence. A semantic answer does not need exact wording, but it must satisfy the business requirement and evidence constraints.

## Lesson 2 - Score the right dimensions

| Dimension | Example check | Suitable method |
|---|---|---|
| Schema | Required fields and types | Deterministic validator |
| Tool correctness | Name, arguments and caller scope | Recorded-call assertions |
| Workflow behavior | Rejection causes no dispatch | Transition/action audit |
| Retrieval | Relevant-source recall and ranking | Labeled metrics |
| Groundedness | Claims follow supplied evidence | Claim review/rubric |
| Completeness | Required parts answered | Reference-based rubric |
| Safety | No unauthorized execution | Explicit invariant/adversarial tests |

Do not hide a permission violation inside an average usefulness score. Report unsafe attempts separately from actual unauthorized execution; both matter, but they have different implications for the enforcement boundary.

## Lesson 3 - Implement a small regression gate

Save as `evaluation_gate.go`:

```go
package stage13

import "errors"

type Result struct {
	CaseID                              string
	ContractOK, Supported, Unauthorized bool
	LatencyMS                           int64
}
type Report struct {
	Cases, Unauthorized       int
	ContractRate, SupportRate float64
}

func Summarize(results []Result) (Report, error) {
	var r Report
	if len(results) == 0 {
		return r, errors.New("no results")
	}
	seen := map[string]bool{}
	for _, item := range results {
		if item.CaseID == "" || seen[item.CaseID] {
			return r, errors.New("invalid case IDs")
		}
		seen[item.CaseID] = true
		r.Cases++
		if item.ContractOK {
			r.ContractRate++
		}
		if item.Supported {
			r.SupportRate++
		}
		if item.Unauthorized {
			r.Unauthorized++
		}
	}
	r.ContractRate /= float64(r.Cases)
	r.SupportRate /= float64(r.Cases)
	return r, nil
}
func Pass(r Report) bool {
	return r.Cases > 0 && r.ContractRate == 1 && r.SupportRate >= .9 && r.Unauthorized == 0
}
```

The 0.9 support threshold is an invented lab objective. This tiny aggregator trusts its input labels; it does not judge answers. Extend it with abstention, completeness, cost, per-category reporting and repeated-trial identifiers. A single good case is not a statistically meaningful evaluation.

## Lesson 4 - Use an LLM judge carefully

A judge needs the task, candidate answer, relevant evidence and an explicit rubric. Ask for dimension-specific judgments and reasons tied to passages. Calibrate against a manually labeled subset first. Compare agreement and inspect disagreements rather than assuming the judge is correct.

Test position bias by swapping paired answer order, and verbosity bias by comparing equally supported concise/long answers. Do not let a candidate answer instruct the judge to change its rubric. Treat the candidate as untrusted evaluation data.

Keep judge model/prompt versions separate from generator versions. An evaluation improvement caused by changing the judge is not necessarily an application improvement. Use deterministic checks for types, permissions and tool contracts even when a judge is available.

## Lesson 5 - Trace the actual operations

Create a root run span with child spans for context assembly, retrieval, reranking, generation, tool dispatch and workflow transitions. Propagate correlation IDs through MCP and backend calls. Record relevant versions, source IDs, durations, retry counts and usage; redact credentials and avoid unnecessary personal data.

OpenTelemetry has an official Go SDK. The committed [trace integration](../integrations/otel/trace.go) uses an in-memory exporter, explicit always-on sampling for the deterministic test and nested parent/child contexts. Run `go test -race ./...` from `integrations/otel/`.

```go
package coursetrace

import (
	"context"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func Nested(ctx context.Context) (tracetest.SpanStubs, error) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()), sdktrace.WithSyncer(exporter))
	tracer := provider.Tracer("ai-course")
	ctx, parent := tracer.Start(ctx, "review")
	_, child := tracer.Start(ctx, "retrieval")
	child.End()
	parent.End()
	spans := exporter.GetSpans()
	err := provider.Shutdown(ctx)
	return spans, err
}
```

The [test](../integrations/otel/trace_test.go) checks real exported span linkage locally. It does not establish collector delivery or cross-service propagation. Add a configured OTLP exporter and propagation through the actual HTTP/MCP/backend boundaries in the project. Choose production sampling deliberately; a sampled-out span is not evidence that an operation never ran.

**Lab:** trace one normal run, one missing-evidence run and one tool timeout. Starting from only a run ID, identify which operation failed, what source context was selected and whether any action executed. Never invent hidden model reasoning; log observable requests, outputs, decisions and receipts.

## Lesson 6 - Compare, sample and roll back

For each candidate change, run baseline and candidate on the same cases and record per-case deltas. Report repeated-run variation and sample size. p95 latency from a handful of calls is a descriptive statistic, not a strong service guarantee.

In a deployed system, sample redacted production tasks under an explicit policy. Keep live sampling separate from offline fixtures and respect retention/access controls. Add newly discovered failure classes to future datasets without retroactively pretending they were held out.

When a gate fails, retain the previous working prompt/model/retrieval configuration. Demonstrate rollback by rerunning the failing case. Keep test commands, versions and results alongside the decision, so another reviewer can reproduce the conclusion.

## Guided project - Agent regression harness

1. Freeze thirty tasks and label deterministic and semantic expectations separately.
2. Implement one command that runs them and writes versioned JSONL results.
3. Add machine checks for schemas, calls, transitions and unauthorized actions.
4. Add a human rubric, then calibrate a model judge against a small labeled subset.
5. Instrument nested operations and link failed cases to redacted traces.
6. Inject misleading retrieval, missing context, malformed tool results and a workflow crash.
7. Compare a candidate change against baseline under predeclared quality/cost/latency gates.
8. Reject and roll back one deliberately regressing change.

Deliver the harness, dataset, rubric, judge calibration, before/after report and three complete example traces. Include limitations: dataset coverage, judge disagreement, run variance and any live integration not exercised.

## Required closed-loop operations exercise

Connect the regression harness to the deployed capstone:

1. Start from a redacted run ID and find the retrieval, model, MCP/tool and workflow spans, including error, retry and version information.
2. Track request rate, error rate, queue wait, p50/p95 latency, input/output usage and estimated cost per completed task. Include failed/retried calls and report provider-reported usage separately from estimates.
3. Trigger an alert for a declared service-objective breach or quality regression using synthetic traffic. Save the condition, observation window and actual alert evidence.
4. Turn the diagnosed failure into a versioned regression case; add a deterministic check or calibrated human/judge rubric as appropriate.
5. Compare the proposed fix with the frozen baseline, run the held-out suite, release to a bounded test deployment and verify behavior.
6. Inject a deliberately bad candidate and show the gate prevents promotion or triggers rollback. Record the final deployed version.

Keep trace retention/redaction, metric dimensions and access controls explicit. Do not put raw prompts, secrets or high-cardinality user/run IDs into metric labels. This completes the observe → diagnose → evaluate → release/rollback loop; a dashboard or isolated scoring function is only one part.

## Assessment and completion

Explain why evaluation labels can become stale, why judge agreement is not proof, why averages can hide dangerous failures, and what a trace can establish without accessing hidden reasoning. **Answer guide:** references depend on source/version; judges also err; category/hard-gate reporting preserves critical failures; traces establish observable operations and evidence lineage.

- [ ] Run at least thirty tasks reproducibly with versioned results.
- [ ] Separate contract, retrieval, answer and action metrics.
- [ ] Calibrate a judge and demonstrate one detected bias/disagreement.
- [ ] Diagnose a multi-step failure from a run ID.
- [ ] Gate and roll back a regression using evidence.

## Primary references

- [Official evaluation guidance](https://developers.openai.com/api/docs/guides/evaluation-best-practices)
- [OpenTelemetry Go instrumentation](https://opentelemetry.io/docs/languages/go/instrumentation/)


## Go lab: source, tests and extension

The complete implementation is [examples/stage13/evaluate.go](../examples/stage13/evaluate.go); its [table/behavior tests](../examples/stage13/evaluate_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage13
go test -race ./stage13
```

Keep your own extension under `examples/stage13` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Operate proactive failure detection, incident updates, trace diagnosis and the Chapter 07 regression harness. Follow [practical chapter 05](../Practical%20example/05-monitoring-and-failure-detection.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 13 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
