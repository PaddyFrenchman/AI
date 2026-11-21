# Serving, containers and cloud deployment

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 16](../Stage%2016/Multimodal%20AI%20applications.md) | [Next: Stage 18](../Stage%2018/Technical%20interviews%20and%20portfolio.md)

## Purpose and prerequisites

Stage 17 implements roadmap M17. Complete Stages 10 and 13-16. Allow 14-20 hours. You will expose the assistant through a typed API, package it reproducibly and verify a running public-cloud deployment with bounded concurrency, durable work and least-privilege credentials.

A successful container build is not a successful deployment. A healthy process is not proof that retrieval, model access or action recovery works. Verify each layer independently.

## Lesson 1 - Define service contracts and status

Separate endpoints for submitting work, inspecting status, streaming progress, approving a concrete action and cancelling a job. Derive tenant/actor from authentication rather than accepting them as authoritative request fields.

| Endpoint responsibility | Typical outcome | Required distinction |
|---|---|---|
| Submit a long job | Accepted with job ID | Accepted is not completed |
| Read job status | Current state and evidence/receipt references | Proposed versus executed |
| Approve action | Decision for matching action digest | Approval is not execution |
| Stream progress | Draft progress and terminal event | Partial text is not validated final output |
| Cancel | Cancellation request/status | Already executed effects may need reconciliation |

Use Go request/response structs with explicit decoding and validation, explicit error categories and a stable request ID. Keep business/workflow logic behind interfaces so transport code does not become the only implementation of policy.

## Lesson 2 - Serve a typed API with net/http

The [stage17 handler](../examples/stage17/server.go) has a typed request, bounded body, explicit validation, bearer-token teaching fixture, per-process admission limit and a service interface. The [server command](../examples/cmd/server/main.go) sets HTTP timeouts and performs graceful shutdown.

```go
package stage17

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

type Reply struct {
	Summary   string   `json:"summary"`
	SourceIDs []string `json:"source_ids"`
}
type Summarizer func(context.Context, string) (Reply, error)

func New(token string, service Summarizer) (http.Handler, error) {
	if token == "" || service == nil {
		return nil, errors.New("token and service required")
	}
	mux := http.NewServeMux()
	slots := make(chan struct{}, 2)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"process": "alive"})
	})
	mux.HandleFunc("POST /summaries", func(w http.ResponseWriter, r *http.Request) {
		presented := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if r.Header.Get("Authorization") == presented || subtle.ConstantTimeCompare([]byte(presented), []byte(token)) != 1 {
			http.Error(w, "authentication required", 401)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		defer r.Body.Close()
		var input struct {
			Question *string `json:"question"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&input); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				http.Error(w, "body limit", 413)
			} else {
				http.Error(w, "invalid JSON", 400)
			}
			return
		}
		var extra any
		if dec.Decode(&extra) != io.EOF {
			http.Error(w, "one JSON object required", 400)
			return
		}
		if input.Question == nil || strings.TrimSpace(*input.Question) == "" || len(*input.Question) > 2000 {
			http.Error(w, "question required within limit", 422)
			return
		}
		admission, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
		defer cancel()
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-admission.Done():
			http.Error(w, "capacity exhausted", 503)
			return
		}
		ctx, stop := context.WithTimeout(r.Context(), 2*time.Second)
		defer stop()
		reply, err := service(ctx, *input.Question)
		if err != nil {
			http.Error(w, "dependency unavailable", 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(reply)
	})
	return mux, nil
}
```

Run from `examples/`:

```bash
go test -v ./stage17
go test -race ./stage17
read -r -s -p 'Synthetic local API token: ' COURSE_API_TOKEN
echo
export COURSE_API_TOKEN
go run ./cmd/server
```

The command uses a deterministic synthetic summarizer. It does not call a model or inspect the question semantically. Replace that injected function with Stage 1's context/model pipeline and Stage 14's authenticated principal before claiming a real AI-service integration. The fixed token is a local teaching mechanism, not a multiuser identity design.

Use `httptest.NewRecorder` for handler checks and `httptest.NewServer` for actual local network/client behavior. Test missing credentials, malformed/oversized JSON, unknown fields, absent question and duplicate final objects separately. Never treat a Go struct's zero values as proof that a required JSON field was supplied.

## Lesson 3 - Goroutines, deadlines and backpressure

Go HTTP handlers run concurrently. Propagate `r.Context()` to model, retrieval and SQL requests, use bounded channels/semaphores and cap goroutine creation. A goroutine is not a resource budget, and a context cannot preempt a dependency that ignores cancellation. Keep shared state synchronized and verify it with the race detector.

The buffered admission channel limits one process only. Replicas multiply capacity; global provider quotas and budget reservations need shared control. Use bounded admission queues, per-user limits and cancellation. Return an explicit overload response rather than letting queues grow without bound.

Set an end-to-end deadline covering queue wait, retrieval, retries, generation and final validation. Propagate remaining time to dependencies. A cancelled client should not automatically erase durable job state or authorize replay of uncertain effects.

**Lab:** hold two fake requests, submit a third and verify overload within the admission budget. Then cancel one request and prove capacity is released. Repeat with two service replicas and observe why local limits are not global limits.

## Lesson 4 - Durable jobs and streaming

For long workflows, persist a job and enqueue its identifier transactionally through an appropriate outbox/queue design. A worker acquires work, loads authoritative state and resumes the workflow. Use idempotency keys and reconciliation for action dispatch.

Launching `go work(ctx)` after returning HTTP 202 is not a durable job queue. A process crash can lose unfinished goroutine work. Persist accepted job state and use a durable queue/outbox/worker design before promising recoverable asynchronous execution.

For streaming, distinguish progress from final validated output. Include job/run ID, event sequence and terminal status. Handle disconnects, duplicate delivery and resumption policy. An interrupted JSON stream must not become an accepted structured answer.

**Lab:** restart a worker while awaiting approval and immediately after a mock action. Verify job visibility, no duplicate grant and truthful unknown-outcome reporting where confirmation is absent.

## Lesson 5 - Package with Docker

Build the committed Go server from the repository root. A starting Dockerfile is provided as [Dockerfile](../Dockerfile):

```dockerfile
FROM golang:1.26 AS build
WORKDIR /src
COPY examples/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /course-server ./cmd/server
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /course-server /course-server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/course-server"]
```

The CA bundle is retained for future outbound HTTPS model/database clients. Build the core server with `CGO_ENABLED=0`; the explicit checkpoint/database extensions may have different requirements. Keep API secrets out of build inputs and inject them at runtime. `go.mod`/`go.sum` lock module versions; pin the base-image digest separately for the reproducible container exercise.

Before your reproducible-build deliverable, pin the base image by the actual verified digest and verify Go module versions for the target platform. Exclude credentials, virtual environments and local results with `.dockerignore`. Inject secrets at runtime, not through `COPY`, build arguments or image layers.

Build the image, record its digest, run it locally with a synthetic runtime secret and inspect logs for credential leakage. Add readiness separately from process liveness: readiness should reflect the dependencies needed to accept work without making an expensive model call on every probe.

## Lesson 6 - Deploy a small service to public cloud

Use AWS App Runner as a concrete managed-container path, or document an equivalent service with the same verification goals. Follow current official account/region availability, limits and pricing; do not infer them from this course.

1. Create a private image repository and push the tested immutable image.
2. Configure the service to use that image and the application port.
3. Distinguish image-pull/service access role from runtime instance permissions.
4. Supply provider/API credentials through the cloud secret mechanism, granting only required secret access to the runtime identity.
5. Configure persistent database/checkpoint/vector connections; local container disk is not the durable job store.
6. Check outbound connectivity to required APIs, including routing when private networking is enabled.
7. Keep application authentication active behind the service's HTTPS endpoint.
8. Set bounded service scaling and account/resource cost controls appropriate to the lab.
9. Export redacted logs/traces with revision, image digest and run IDs.
10. Run the acceptance suite through the deployed endpoint and save actual responses/trace references.

A generic cloud role does not automatically grant access to an external model provider; keep provider credentials and data policy explicit. Avoid broad administrative permissions simply to make deployment succeed.

## Lesson 7 - Verify operations and rollback

Run a synthetic grounded query, a rejected unauthorized request, a missing-evidence case, a streamed request, overload, upstream timeout and worker restart. Verify source scope, usage accounting and action receipts in the running environment.

Deploy a deliberately regressing configuration to a bounded test environment, detect the quality gate failure and restore the previous image/configuration. Verify behavior after rollback. Record what happens to queued and paused jobs across versions.

Finally remove the service and lab resources, then verify their absence and document any retained data/charges. Teardown is an operational check, not just closing a browser tab.

## Required production-scale lab - Load, quotas and recovery

Write a capacity hypothesis before testing. Specify workload, corpus size, request mix, run duration, replica/worker counts, queue limit, provider limits, quality gates and cost ceiling. Use explicit lab objectives, for example p95 end-to-end latency under five seconds for short synchronous queries, fewer than one percent unexpected errors, no unauthorized disclosures and no duplicate effects. Choose realistic values for your actual workload; these examples are not universal service guarantees.

Build the load driver in Go using bounded workers, contexts and net/http. Cover steady traffic, a burst above capacity, a slow provider, retryable failures, client cancellations and a noisy tenant. Measure accepted/rejected/completed counts, actual throughput, latency distribution including queue wait, queue age/depth, retries, token usage, cost and quality on sampled answers.

Run first against deterministic local dependencies to verify admission/recovery, then through at least two service replicas sharing the durable queue/state and quota mechanism. Show that per-process semaphores cannot enforce the shared provider limit. Verify per-tenant fairness, bounded queue growth, retry backoff and admission responses. A fake provider validates control behavior; label any real provider capacity and answer-quality measurements separately.

Kill a worker after a mocked external action but before its receipt is persisted. Restart it and prove reconciliation/idempotency prevents duplicate effects. Drain or cancel jobs during rollout, inspect paused jobs after version changes, and roll back once. If adding replicas is supported, record scaling behavior and the remaining provider/database bottleneck.

Deliver the Go driver, reproducible traffic configuration, raw per-run measurements, a capacity table, one diagnosed bottleneck, a recovery trace and a runbook. Use the [integrated competency assessment](../PRODUCTION-AI-COMPETENCIES.md) as the completion gate. Capacity claims apply only to the measured workload and environment.

## Guided project and completion

Deliver the typed API, real provider/context adapter, durable queue/worker path, streaming/cancellation behavior, Docker build inputs, cloud configuration without secrets, IAM explanation, runbook and measured quality/latency/cost report.

Explain why process health differs from readiness, why a local semaphore cannot enforce global quota, why background callbacks do not prove durable execution and why a timeout after a write requires reconciliation.

- [ ] Pass local API authentication/contract and bounded-concurrency checks.
- [ ] Integrate actual retrieval/model/workflow behavior behind the service boundary.
- [ ] Recover durable jobs without duplicate actions.
- [ ] Build and identify a reproducible nonsecret container image.
- [ ] Verify a live cloud deployment with least-privilege identity and tracing.
- [ ] Demonstrate rollback, runbook use and teardown.

## Primary references

- [Go HTTP handler/client testing](https://pkg.go.dev/net/http/httptest)
- [Go concurrency and synchronization](https://pkg.go.dev/sync)
- [Go context and cancellation](https://pkg.go.dev/context)
- [Docker build practices](https://docs.docker.com/build/building/best-practices/)
- [App Runner image-based services](https://docs.aws.amazon.com/apprunner/latest/dg/service-source-image.html)
- [App Runner IAM roles](https://docs.aws.amazon.com/apprunner/latest/dg/security_iam_service-with-iam.html)
- [App Runner environment and secret references](https://docs.aws.amazon.com/apprunner/latest/dg/env-variable-manage.html)


## Go lab: source, tests and extension

The complete implementation is [examples/stage17/server.go](../examples/stage17/server.go); its [table/behavior tests](../examples/stage17/server_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage17
go test -race ./stage17
```

Keep your own extension under `examples/stage17` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Deploy the bank operations service and test multi-replica load, faults and degraded AI behavior. Follow [practical chapter 08](../Practical%20example/08-deployment-and-acceptance.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 17 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
