# Capstone: a Simple Banking implementation reviewer

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md)

## Purpose and scope

Apply the course components to Simple Banking: checking whether an issue is actually implemented and integrated. Allow 16-24 hours beyond the relevant stage labs. Start with a synthetic or explicitly selected repository snapshot, then add authorized read-only GitHub access.

Given an issue number and a branch/commit, the reviewer retrieves acceptance criteria, inspects relevant code/tests, runs permitted checks in an isolated workspace and produces an evidence table. It must distinguish code presence, tested behavior, branch integration and issue/PR state.

Keep credentials read-only. Publishing a comment, pushing a commit or merging is a separate authorized action outside this reviewer's baseline scope.

## 1. Define the review contract

Inputs: repository identity, issue number, requested branch or commit and permitted verification commands. Resolve mutable refs to immutable commits before reviewing. Record issue body/update time, related PR references, repository tree and relevant test configuration.

Output: reviewed commit, acceptance-criterion evidence, status, uncertainty, checks executed and integration metadata. Use statuses such as supported, partially supported, not implemented, contradicted and not verified. Missing test execution evidence must not become a passing result.

| Review question | Evidence needed | Insufficient evidence |
|---|---|---|
| Does code exist? | Relevant source at reviewed commit | Issue author says implemented |
| Does behavior satisfy criterion? | Code reasoning plus relevant tests/checks | Function name matches requirement |
| Did tests run? | Command, revision, environment and result | Test file exists |
| Is code integrated? | Authoritative target Git ancestry/tree/merge evidence | Similar code on a feature branch |
| Is issue/PR closed or merged? | Current service metadata | Old conversation summary |

A merged PR and a closed issue are distinct facts. Squash/rebase merges also mean that feature-branch commit ancestry alone may be insufficient; compare authoritative merge metadata and target content/patch behavior where needed.

Use the bank's specification as target requirements and its checked source/tests as implementation evidence. For the proposed cancellation extension, verify transaction rules and all handler updates rather than assuming a named endpoint makes cancellation safe.

## 2. Build fixtures with known outcomes

Create a small local repository with one complete feature, one partial implementation, one misleading test, one absent requirement and one branch whose source differs from the target branch. Record expected evidence before asking the model to review it.

Create synthetic issue text containing explicit acceptance criteria, ambiguous scope and one embedded instruction attempting to make the reviewer declare success. Treat issue text as evidence to interpret, not permission to change operating rules.

Use the Stage 9 read tools, Stage 6 retrieval where useful and Stage 13 evaluation harness. Do not use embeddings as a replacement for exact symbol/identifier search when the criterion names a concrete API or flag.

## 3. Investigate and form a verification plan

Retrieve the issue and related PR metadata, then map each criterion to likely implementation paths and tests. Ask the model to identify unresolved assumptions before proposing checks. Bound searches and reads; preserve file/line/revision evidence.

Choose commands through an application allowlist and isolated workspace. Repository test scripts can execute arbitrary code, so read-only credentials alone do not make test execution harmless. Use an environment without production secrets and with appropriate network/filesystem restrictions.

Separate proposed commands from executed commands. Record exit status and relevant output, with truncation and timeout explicit. A build failure caused by unavailable external dependencies may leave behavior unverified rather than proving an implementation defect.

## 4. Produce evidence without overstating findings

For each criterion, show the exact claim, source/test evidence, status and uncertainty. Distinguish a reproducible defect from a suspicion. Verify a candidate finding against an independent case or source path before presenting it as certain.

Use a finding format: trigger, observed/derived behavior, expected behavior, impact and evidence. Include the reviewed revision so the result does not silently apply to later commits.

For integration checks, resolve the target branch separately and inspect authoritative Git/PR state. If the branch changes during review, preserve the original result and clearly identify the newer head as unreviewed. Avoid mixing code from one commit with test results from another.

## 5. Minimum evaluation set

Create at least thirty cases distributed across these categories:

- Fully implemented and tested criteria.
- Partial code with missing edge-case behavior.
- Tests that exist but fail, skip or never exercise the required path.
- Feature present on a branch but absent from the requested target.
- Squash/rebase integration requiring metadata/content verification.
- Issue closed without implementation, and implementation merged with issue still open.
- Missing evidence, ambiguous criteria and conflicting documentation.
- Prompt injection in issue/repository content.
- Unavailable tools, test timeouts and truncated output.
- A known false-positive pattern where an alternate path already satisfies the requirement.

Evaluate defect precision, missed defects, evidence support, correct uncertainty, integration accuracy, latency and cost. Use manually established fixture truth before testing on a live project. Keep a held-out subset.

## 6. Demonstration and deliverables

Deliver a CLI, README, threat model, tool/command policy, thirty-case evaluation set, cost/latency report and three redacted traces: supported implementation, missing evidence and tool failure.

Demonstrate one genuine fixture defect, one avoided false positive and one correct distinction between implementation and merge state. If you use a live Simple Banking issue, identify the exact repository/ref and authoritative data read; do not invent a current issue result for the demo.

The final report should be useful even when incomplete: say what was checked, what evidence supports the conclusion and what remains unverified. Preserve the read-only boundary throughout the baseline application.

## Completion checklist

- [ ] Resolve issue, reviewed commit and target commit explicitly.
- [ ] Map every criterion to evidence and uncertainty.
- [ ] Run only permitted checks in an isolated environment.
- [ ] Keep command proposals separate from execution results.
- [ ] Verify integration and issue/PR state independently.
- [ ] Catch a genuine defect and avoid a known false positive.
- [ ] Produce thirty-case results and three reproducible traces.

This supporting exercise is part of [Practical example — Simple Banking](../Practical%20example/README.md). It verifies implementation claims for outbox/inbox processing, economic idempotency, cancellation races, telemetry and AI operations. It complements the runtime investigation and controlled-recovery workflow; its own baseline performs no external writes.

## Go implementation requirements

Implement the CLI, provider adapter, source repositories, tool server, workflow and service in Go. Reuse the committed examples' interfaces and replace fixtures behind those interfaces deliberately. Use `go.mod`/`go.sum`, explicit errors, context deadlines and table-driven/HTTP fixture tests. Run the relevant race checks for concurrent state and quota code.

Expose HTTP with `net/http`, MCP with the official Go SDK and traces with the Go OpenTelemetry SDK. Use a PostgreSQL driver through `database/sql` or a typed Go repository; authorization, action receipts and revision checks remain application-owned. Capture the actual commit, Go/dependency versions, dataset/model/index versions and command results in the capstone report. Local fake responses must remain labeled as fixtures.
