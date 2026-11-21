# Recorded reference results

[Practical example](README.md) | [Reproduce the demonstration](EMPLOYER-DEMO.md)

## Environment

Recorded 21 November 2026 with Go 1.26.0, linux/amd64. Repository baseline before these additions: `072753e79dd2977ef790eb8b48a41dd266df9c0d`. The committed source accompanying this report defines the candidate. CPU was reported by the benchmark as AMD EPYC 9V45 96-Core Processor.

## Behavior

The [fixture replay report](evidence/bankops-fixture-report.json) contains five observation updates and two scripted analysis attempts. It shows one coalesced alert, one stale/duplicate update ignored, a change from stalled transfer to notification delay, and resolution from a fresh observation.

The cancellation model returned an identical receipt for the repeated operation, rejected stale posting and recorded zero posting effects. This is an in-memory reference result, not a real financial ledger.

With token budget 1, no analysis attempt is admitted and the final fresh observation still resolves the incident. Tests also cover provider failure with unknown usage, invalid citations with known usage, scope denial, state regressions and critical escalation without AI.

## Verification

The entire standard-library examples module passed `go test -race ./...` and `go vet ./...`. This includes the existing stage packages, cancellation model, new operations package and CLI compilation. Separate MCP/OpenAI SDK/OpenTelemetry integration modules were not rerun by those commands. The new live adapter was exercised against a local HTTP fixture, not the paid provider.

## Microbenchmark

Command from the repository root:

```bash
go -C examples test ./bankops -run '^$' -bench BenchmarkReplay -benchmem
```

[Raw benchmark output](evidence/bankops-benchmark.txt) recorded:

| Metric | Recorded result |
|---|---:|
| Iterations | 59,554 |
| Time per replay | 20,316 ns |
| Allocated bytes per replay | 22,053 |
| Allocations per replay | 233 |

One benchmark iteration creates the in-memory bank, performs cancellation/replay/stale-post verification and processes the five-observation fixture with two scripted analyses. This is a single local Go microbenchmark sample. It includes no network, live model, database, Kafka, disk persistence, embeddings or cloud. It does not establish service throughput, p95 latency, model response time or production capacity. Scheduling and hardware affect reproduction.

## AI quality, tokens and cost

No paid provider, semantic model benchmark or invoice reconciliation was run. Fixture output is labeled scripted, actual usage is null and no estimated dollar amount is claimed. The HTTP fixture verifies request/response wiring and known usage settlement only.

Before adding live-quality claims, run the versioned held-out banking cases from Chapter 07, retain per-case outputs/rubric judgments, repeat trials and record the selected model, rate card, usage and latency. Compare a simple deterministic/rule-based baseline as well as alternative model/agent designs.

## Next evidence to collect

Implement and measure actual PostgreSQL/Kafka cancellation races, durable investigation recovery, authenticated MCP/backend access, live semantic quality, multi-replica load, telemetry delivery and provider billing reconciliation. Keep each result tied to its implementation commit and the evidence level from the example standard.
