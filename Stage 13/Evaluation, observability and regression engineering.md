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

Save as `evaluation_gate.py`:

```python
from dataclasses import dataclass

@dataclass(frozen=True)
class Result:
    case_id: str
    contract_ok: bool
    supported: bool
    unauthorized: bool
    latency_ms: float

def report(results):
    if not results or len({x.case_id for x in results}) != len(results):
        raise ValueError("Missing results or duplicate case IDs")
    return {
        "cases": len(results),
        "contract_rate": sum(x.contract_ok for x in results)/len(results),
        "support_rate": sum(x.supported for x in results)/len(results),
        "unauthorized": sum(x.unauthorized for x in results),
    }

def passes(summary, minimum_support=0.9):
    return (summary["contract_rate"] == 1.0
            and summary["support_rate"] >= minimum_support
            and summary["unauthorized"] == 0)

if __name__ == "__main__":
    good = report([Result("q1", True, True, False, 100)])
    bad = report([Result("q1", True, True, True, 100)])
    assert passes(good) and not passes(bad)
    print("Evaluation aggregation and hard-gate checks passed")
```

The 0.9 support threshold is an invented lab objective. This tiny aggregator trusts its input labels; it does not judge answers. Extend it with abstention, completeness, cost, per-category reporting and repeated-trial identifiers. A single good case is not a statistically meaningful evaluation.

## Lesson 4 - Use an LLM judge carefully

A judge needs the task, candidate answer, relevant evidence and an explicit rubric. Ask for dimension-specific judgments and reasons tied to passages. Calibrate against a manually labeled subset first. Compare agreement and inspect disagreements rather than assuming the judge is correct.

Test position bias by swapping paired answer order, and verbosity bias by comparing equally supported concise/long answers. Do not let a candidate answer instruct the judge to change its rubric. Treat the candidate as untrusted evaluation data.

Keep judge model/prompt versions separate from generator versions. An evaluation improvement caused by changing the judge is not necessarily an application improvement. Use deterministic checks for types, permissions and tool contracts even when a judge is available.

## Lesson 5 - Trace the actual operations

Create a root run span with child spans for context assembly, retrieval, reranking, generation, tool dispatch and workflow transitions. Propagate correlation IDs through MCP and backend calls. Record relevant versions, source IDs, durations, retry counts and usage; redact credentials and avoid unnecessary personal data.

OpenTelemetry provides a provider/exporter mechanism for real traces. Install `opentelemetry-api` and `opentelemetry-sdk`, configure a local console exporter first, then connect your chosen collector/backend. Instrument one request before adding automatic instrumentation everywhere.

Save this local exporter exercise as `trace_lab.py`. It records no model content or credentials:

```python
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.sampling import ALWAYS_ON
from opentelemetry.sdk.trace.export import SimpleSpanProcessor
from opentelemetry.sdk.trace.export.in_memory_span_exporter import InMemorySpanExporter

exporter = InMemorySpanExporter()
provider = TracerProvider(sampler=ALWAYS_ON)
provider.add_span_processor(SimpleSpanProcessor(exporter))
tracer = provider.get_tracer("ai-course")
with tracer.start_as_current_span("review") as root:
    root.set_attribute("course.fixture", "synthetic")
    with tracer.start_as_current_span("retrieval") as child:
        child.set_attribute("retrieval.result_count", 2)
spans = exporter.get_finished_spans()
assert len(spans) == 2
assert spans[0].parent.span_id == spans[1].context.span_id
provider.shutdown()
print("Nested trace and parent linkage checks passed")
```

An in-memory exporter verifies instrumentation mechanics. It does not establish collector delivery, persistent trace access or cross-service propagation. Add those separately in the service integration.

The example explicitly samples all spans so its local assertions are independent of an inherited `OTEL_TRACES_SAMPLER` setting. Choose a deliberate sampling policy separately for production; sampled-out spans must not be mistaken for failed execution.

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

## Assessment and completion

Explain why evaluation labels can become stale, why judge agreement is not proof, why averages can hide dangerous failures, and what a trace can establish without accessing hidden reasoning. **Answer guide:** references depend on source/version; judges also err; category/hard-gate reporting preserves critical failures; traces establish observable operations and evidence lineage.

- [ ] Run at least thirty tasks reproducibly with versioned results.
- [ ] Separate contract, retrieval, answer and action metrics.
- [ ] Calibrate a judge and demonstrate one detected bias/disagreement.
- [ ] Diagnose a multi-step failure from a run ID.
- [ ] Gate and roll back a regression using evidence.

## Primary references

- [Official evaluation guidance](https://developers.openai.com/api/docs/guides/evaluation-best-practices)
- [OpenTelemetry Python instrumentation](https://opentelemetry.io/docs/languages/python/instrumentation/)

## Working directory and verification boundary

Create `Stage 13/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
