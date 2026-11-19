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
