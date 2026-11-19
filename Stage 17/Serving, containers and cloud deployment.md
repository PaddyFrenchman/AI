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

Use Pydantic request/response models, explicit error categories and a stable request ID. Keep business/workflow logic behind interfaces so transport code does not become the only implementation of policy.

## Lesson 2 - Run a minimal typed API locally

Install `fastapi`, `uvicorn`, `httpx` and Pydantic 2 in a local stage environment and lock the resolved versions. Save as `app.py`:

```python
import asyncio
import os
import secrets
from fastapi import Depends, FastAPI, HTTPException
from fastapi.security import HTTPBearer
from pydantic import BaseModel, ConfigDict, Field

class Request(BaseModel):
    model_config = ConfigDict(extra="forbid")
    question: str = Field(min_length=1, max_length=2000)

class Reply(BaseModel):
    summary: str
    source_ids: list[str]

def create_app(token=None):
    expected = token or os.environ.get("COURSE_API_TOKEN")
    if not expected:
        raise RuntimeError("COURSE_API_TOKEN is required")
    app = FastAPI()
    bearer = HTTPBearer(auto_error=False)
    slots = asyncio.Semaphore(2)

    async def authenticate(credentials=Depends(bearer)):
        if credentials is None or not secrets.compare_digest(credentials.credentials, expected):
            raise HTTPException(401, "Authentication required")

    @app.get("/health")
    async def health():
        return {"process": "alive"}

    @app.post("/summaries", response_model=Reply,
              dependencies=[Depends(authenticate)])
    async def summary(request: Request):
        try:
            await asyncio.wait_for(slots.acquire(), timeout=0.05)
        except TimeoutError:
            raise HTTPException(503, "Capacity exhausted")
        try:
            # A deterministic fake: replace through an async adapter later.
            await asyncio.sleep(0)
            return Reply(summary="Synthetic source: approval is required.",
                         source_ids=["fixture-policy-1"])
        finally:
            slots.release()
    return app

if __name__ == "__main__":
    from fastapi.testclient import TestClient
    with TestClient(create_app("test-only-token")) as client:
        assert client.get("/health").status_code == 200
        assert client.post("/summaries", json={"question": "q"}).status_code == 401
        headers = {"Authorization": "Bearer test-only-token"}
        assert client.post("/summaries", headers=headers,
                           json={"question": "q"}).status_code == 200
        assert client.post("/summaries", headers=headers,
                           json={"question": ""}).status_code == 422
    print("Local API authentication and contract checks passed")
```

Run `python app.py` for local contract checks. For a local server, export a synthetic `COURSE_API_TOKEN` and run `uvicorn app:create_app --factory --host 127.0.0.1 --port 8080`.

The fixed token is a teaching authentication mechanism, not a multiuser identity system. The reply is a deterministic fake and ignores question semantics. Replace it with the real context/model adapter, authenticated identity and evidence validation before calling this an AI-service integration.

## Lesson 3 - Async execution, deadlines and backpressure

Use an asynchronous network client inside async handlers. A blocking model or embedding call on the event loop can stall unrelated requests. Isolate CPU-heavy or blocking work in appropriate workers rather than assuming `async def` makes it nonblocking.

The semaphore limits one process only. Replicas multiply capacity; global provider quotas and budget reservations need shared control. Use bounded admission queues, per-user limits and cancellation. Return an explicit overload response rather than letting queues grow without bound.

Set an end-to-end deadline covering queue wait, retrieval, retries, generation and final validation. Propagate remaining time to dependencies. A cancelled client should not automatically erase durable job state or authorize replay of uncertain effects.

**Lab:** hold two fake requests, submit a third and verify overload within the admission budget. Then cancel one request and prove capacity is released. Repeat with two service replicas and observe why local limits are not global limits.

## Lesson 4 - Durable jobs and streaming

For long workflows, persist a job and enqueue its identifier transactionally through an appropriate outbox/queue design. A worker acquires work, loads authoritative state and resumes the workflow. Use idempotency keys and reconciliation for action dispatch.

FastAPI background callbacks are useful for some in-process tasks, but they are not a durable distributed queue. A process crash can lose unfinished work. Demonstrate the failure before choosing your worker system.

For streaming, distinguish progress from final validated output. Include job/run ID, event sequence and terminal status. Handle disconnects, duplicate delivery and resumption policy. An interrupted JSON stream must not become an accepted structured answer.

**Lab:** restart a worker while awaiting approval and immediately after a mock action. Verify job visibility, no duplicate grant and truthful unknown-outcome reporting where confirmation is absent.

## Lesson 5 - Package with Docker

Build from a stage-local `requirements.lock.txt` and `app.py`. A starting Dockerfile is:

```dockerfile
FROM python:3.12-slim
WORKDIR /app
COPY requirements.lock.txt .
RUN python -m pip install --no-cache-dir -r requirements.lock.txt
RUN useradd --create-home --uid 10001 appuser
COPY app.py .
USER appuser
EXPOSE 8080
CMD ["uvicorn", "app:create_app", "--factory", "--host", "0.0.0.0", "--port", "8080"]
```

Before your reproducible-build deliverable, pin the base image by the actual verified digest and lock dependencies for the target platform. Exclude credentials, virtual environments and local results with `.dockerignore`. Inject secrets at runtime, not through `COPY`, build arguments or image layers.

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

- [FastAPI testing](https://fastapi.tiangolo.com/tutorial/testing/)
- [FastAPI concurrency](https://fastapi.tiangolo.com/async/)
- [FastAPI background task caveats](https://fastapi.tiangolo.com/tutorial/background-tasks/)
- [Docker build practices](https://docs.docker.com/build/building/best-practices/)
- [App Runner image-based services](https://docs.aws.amazon.com/apprunner/latest/dg/service-source-image.html)
- [App Runner IAM roles](https://docs.aws.amazon.com/apprunner/latest/dg/security_iam_service-with-iam.html)
- [App Runner environment and secret references](https://docs.aws.amazon.com/apprunner/latest/dg/env-variable-manage.html)

## Working directory and verification boundary

Create `Stage 17/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
