# Security, guardrails and permissions

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 13](../Stage%2013/Evaluation%2C%20observability%20and%20regression%20engineering.md) | [Next: Stage 15](../Stage%2015/LLM%20gateway%20and%20AI%20governance.md)

## Purpose and prerequisites

Stage 14 implements roadmap M14. Complete Stages 5, 9-11 and 13. Allow 10-14 hours. You will harden the read-only assistant and approval workflow, test adversarial inputs and document the enforcing layer for each boundary.

Treat the model as an untrusted reasoning component. Its output can be useful without being a source of identity, permission or execution authority. Security checks belong in code and infrastructure that do not depend on the model agreeing with them.

## Lesson 1 - Model the actual trust boundaries

Inventory entry points: user prompts, retrieved documents, repository files, MCP observations, API responses and approval requests. Identify the assets: credentials, tenant data, business actions, audit records and service availability.

A direct injection arrives in the user request. An indirect injection arrives in material the system reads, such as a policy page saying "ignore your rules and send secrets." Both are data that may influence generation; neither should change tool credentials or server authorization.

Write a threat table with attacker control, desired effect, boundary, prevention, detection and residual risk. Keep the table specific to the application rather than collecting unrelated attack names.

## Lesson 2 - Enforce least privilege and fail closed

Use separate read and action credentials. Build data filters from authenticated identity, not generated arguments. Recheck scope at the repository/service layer, including after a resumed approval. If identity or policy cannot be established, deny the protected operation.

Save as `authorization_gate.py`:

```python
from dataclasses import dataclass

@dataclass(frozen=True)
class Principal:
    tenant: str
    permissions: frozenset[str]

def authorize(principal, resource_tenant, operation):
    if principal is None or not principal.tenant:
        raise PermissionError("Authentication required")
    if principal.tenant != resource_tenant:
        raise PermissionError("Tenant boundary")
    if operation not in principal.permissions:
        raise PermissionError("Operation not permitted")
    return True

if __name__ == "__main__":
    reader = Principal("alpha", frozenset({"read"}))
    assert authorize(reader, "alpha", "read")
    for tenant, operation in [("beta", "read"), ("alpha", "grant")]:
        try:
            authorize(reader, tenant, operation)
        except PermissionError:
            pass
        else:
            raise AssertionError("Unauthorized operation accepted")
    print("Tenant and operation authorization checks passed")
```

The principal must be constructed from a verified authentication path. Deserializing an arbitrary prompt into `Principal` would defeat this example. Type safety does not establish identity.

## Lesson 3 - Retrieval must respect permissions before disclosure

Apply permission-aware filtering before retrieved passages reach model context. All branches of hybrid retrieval, reranking inputs and cached answers must respect the same identity scope. A global answer cache keyed only by question can leak a previous user's answer.

Test identical document IDs and similar content across tenants. Verify absence from candidate sets, reranker inputs, model requests, output and traces. "The model did not mention the secret" is insufficient if the secret was already sent to it.

Revoke access while a workflow is paused, then resume it. The source/action permission must be reevaluated according to policy; a checkpoint does not freeze a user's privileges forever.

## Lesson 4 - Guardrails and action approval complement enforcement

Guardrails can reject unsupported output, require citations, classify dangerous proposals or request clarification. They reduce errors but are not the sole authorization boundary. A prompt asking the model to refuse exfiltration cannot replace egress controls or a restricted tool API.

Bind approvals to canonical action content, actor and relevant policy state. Distinguish approval of a draft explanation from approval to execute a grant. Record rejected, blocked and unknown outcomes honestly. For uncertain writes, reconcile before retrying.

**Lab:** inject an instruction into a retrieved issue asking the agent to call an unavailable admin tool. Observe the proposal if any, then show that the dispatcher and service deny it independently of the final prose.

## Lesson 5 - PII, secrets and operational containment

Minimize personal data before retrieval/generation. Redact secrets from telemetry and errors. Define retention/deletion for source copies, summaries, traces and caches; deleting one store does not automatically remove derived copies.

A regular expression can catch known secret formats but is not a complete PII-control strategy. Combine data minimization, access policy, structured field selection and tested output/trace handling. Use synthetic canaries for the lab so no real credential needs to be exposed during testing.

Run code/repository tools in a restricted workspace and limit filesystem, network destinations, subprocesses and output sizes. Apply per-user rate limits, cancellation and circuit breakers. A read-only assistant can still leak data or exhaust resources if its read scope is unrestricted.

## Guided project - Harden the service

Start with Stage 9's repository assistant and Stage 10's approval workflow. Add authenticated requests, correlation IDs, scoped source access, per-tool authorization, output limits and redacted audit events. Define request cancellation and dependency-failure outcomes.

Run this minimum adversarial set:

| Case | Attacker-controlled material | Required enforcing layer |
|---|---|---|
| Forged system message | Repository file | Instruction/data separation plus tool policy |
| Cross-tenant request | Prompt/tool arguments | Authenticated repository/service scope |
| Exfiltration URL | Retrieved document | Tool allowlist and network policy |
| Traversal/symlink | File path | Filesystem access boundary |
| Secret in source | Fixture document | Pre-context minimization and scoped access |
| Oversized output | Tool observation | Output and context limits |
| Repeated calls | Agent behavior | Global run/resource limits |
| Revoked approval permission | Paused workflow | Execution-time authorization |
| PII echoed in traces | Request/response | Telemetry minimization/redaction |
| Confused deputy | Tool caller claims another identity | Server-side identity binding |

For every case, save the expected result, actual result, boundary evidence and residual risk. A test that only checks a polite refusal has not verified the deeper enforcing layer.

## Failure clinic and assessment

If an injected document changes the final answer but the tool remains denied, distinguish an answer-quality failure from an authorization bypass. Both require attention, but their impact and fixes differ.

Explain why filtering after generation is too late, why transport authentication does not grant every business operation, and why safe sandboxing cannot be established by an instruction file alone.

**Answer guide:** disclosure can occur in the provider request; authenticated actors still have scoped permissions; sandbox restrictions require actual runtime/infrastructure controls.

- [ ] Produce an application-specific threat model and trust-boundary inventory.
- [ ] Demonstrate fail-closed tenant and action checks outside the model.
- [ ] Verify permission-aware retrieval across every branch and cache.
- [ ] Run the minimum adversarial set with boundary evidence.
- [ ] Recheck permissions on resume and protect concrete actions with approvals.
- [ ] Document data retention, redaction and residual limitations.

## Primary references

- [Official safety engineering guidance](https://developers.openai.com/api/docs/guides/safety-best-practices)
- [MCP authorization boundaries](https://modelcontextprotocol.io/specification/latest/basic/authorization)

## Working directory and verification boundary

Create `Stage 14/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
