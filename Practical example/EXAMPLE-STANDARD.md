# Standard for thorough, employer-reviewable examples

[Practical example](README.md) | [Runnable demonstration](EMPLOYER-DEMO.md) | [Stage workbook](EXAMPLE-WORKBOOK.md)

Every example should support three things: learning the mechanism, reproducing the behavior and explaining the engineering trade-off to a reviewer. Source length and screenshots alone are not completeness.

## Required anatomy

| Part | What the example must explain or provide |
|---|---|
| Concrete problem | User/operator task, failure trigger, success criterion and scope |
| Prerequisites | Stage knowledge, compiler/module versions, services, credentials and expected cost |
| Architecture | Data flow, ownership, trust/transaction boundaries and why each component exists |
| Contracts | Inputs, outputs, invariants, error categories, identity and idempotency meanings |
| Complete source | Runnable Go files, module information and source navigation |
| Worked execution | Exact commands, fixture initial state, expected transitions/results and interpretation |
| Failure behavior | Missing/invalid data, dependency timeout, duplicates, races, permission denial and uncertain effects where applicable |
| Verification | Meaningful behavioral assertions, raw results and what passing tests do not prove |
| Measurement | Quality, latency, resources and token/cost evidence where relevant |
| Alternatives | Rejected options, costs, simpler baseline and reason for chosen design |
| Guided extension | Specific acceptance conditions and verification steps, separated from supplied functionality |
| Employer presentation | Short demonstration script, evidence index, limitation statement and discussion questions |

Use Go for executable logic. Keep SQL, JSON, shell and infrastructure declarations in their natural formats. Explain the important functions and transitions in prose; do not narrate every obvious syntax token.

## Three evidence levels

**Supplied runnable reference:** code and tests committed here. The employer demonstration, cancellation model and stage examples fall in this category, with their documented limits.

**Learner implementation:** changes you make while completing the guided labs. Retain your own commits, decisions, failed experiments and reproducible outputs. Do not label instructions as delivered software.

**Integrated measurement:** real provider/database/broker/cloud observations. Retain exact revisions, workload, configuration, commands and raw evidence. A local fake cannot establish this level.

An example is ready for a portfolio when the reviewer can reproduce its stated level and you can explain how it would advance to the next one.

## Failure-first teaching procedure

Before running an example, write the invariant and predict the happy path and one failure. Run the committed source, trace the result to implementation/test assertions, then modify one behavior. Show a failing test or evaluation, fix it and explain why the fix addresses the cause.

For concurrent code, state synchronization ownership and test both orderings explicitly. Use coordinated barriers for integration races; a passing stress loop alone does not cover all interleavings. For effects, inspect authoritative receipts/state independently of model summaries.

## Semantic AI evaluation

Separate syntax, source scope, factual support, completeness, action correctness, latency and cost. A deterministic fixture is appropriate for transport/control contracts. Assess generated answers with a documented human rubric and a versioned held-out set; calibrate any model judge. Keep prompt/model/corpus versions and per-case results.

Report unsupported claims and uncertainty handling. An impressive narrative without evidence is a failing result.

## Presentation release checklist

- [ ] A clean checkout can run the documented offline path.
- [ ] Dependencies, optional live paths and costs are explicit.
- [ ] Source and meaningful tests are linked from the explanation.
- [ ] A successful run, a controlled failure and a recovery/uncertainty case are reproducible.
- [ ] Measurements specify workload, environment and sample size.
- [ ] No fixture output is presented as live inference or production telemetry.
- [ ] Decisions, remaining limitations and next implementation steps are explainable.
- [ ] The demonstration adds no hidden credentials or destructive external action.
- [ ] You can explain and modify the code being presented.

Apply this standard to all 18 stages using the workbook. The integrated demonstration provides a concrete reference for the expected level of evidence; it does not mean every advanced integration has already been delivered.
