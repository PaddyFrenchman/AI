# Go examples

Run commands from this directory, or use `go -C examples ...` from the repository root. This module targets Go 1.24 and uses the standard library only. The SDK/telemetry integrations live in separate modules with their own pinned dependencies.

```bash
go test ./...
go test -race ./...
go vet ./...
```

Each `stageXX` package has committed behavior tests. Stage 11 lives in `../integrations/mcp`; Stage 12's SDK comparison lives in `../integrations/openai`; tracing uses `../integrations/otel`. The stage packages are teaching mechanisms, not completed guided projects.

## Live summary CLI

After setting `OPENAI_API_KEY` and a supported `OPENAI_MODEL` in your shell:

```bash
go run ./cmd/summary 'What work is described?' fixtures/sources.json
```

This command calls the live OpenAI Responses endpoint and can incur charges. It reads only synthetic local source records. Usage is printed to stderr when available; missing usage stays unknown. No key is needed for local `httptest` tests.

## Local service

After setting a synthetic `COURSE_API_TOKEN`:

```bash
go run ./cmd/server
```

This listens on port 8080 and injects a deterministic fake summarizer. It does not call a model. Replace that service through the typed interface in the Stage 17 project; keep real credentials out of the repository.


## Simple Banking cancellation model

The [bankingcancel package](bankingcancel/cancel.go) and its [behavior tests](bankingcancel/cancel_test.go) implement the teaching model for the [detailed cancellation lesson](../Practical%20example/04-asynchronous-state-and-cancellation.md).

```bash
go test -v ./bankingcancel
go test -race ./bankingcancel
go vet ./bankingcancel
```

It demonstrates cancellation/posting serialization, immutable idempotent receipts, current permission checks, rollback and duplicate handling. It uses copy-on-commit memory state and a global mutex; it does not implement durable PostgreSQL transactions, real journal balances, HTTP identity or Kafka. The lesson specifies those adapters and their integration tests separately.


## Integrated Simple Banking operations demo

```bash
go run ./cmd/bankops-demo -mode fixture
go run ./cmd/bankops-demo -mode fixture -token-budget 1
go test -race ./bankops ./bankingcancel
```

The [employer demonstration guide](../Practical%20example/EMPLOYER-DEMO.md) explains source ownership, expected output, optional live model inference, fault tests, measurements and limits. Source is under [bankops](bankops/demo.go) and [cmd/bankops-demo](cmd/bankops-demo/main.go).

The [example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md) adds a worked banking investigation, failure exercise, presentation evidence and limitation for each stage.
