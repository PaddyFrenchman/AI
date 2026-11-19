# Enterprise data and business context

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 4](../Stage%204/Coding%20agents%20and%20verification-driven%20engineering.md) | [Next: Stage 6](../Stage%206/RAG%20ingestion%2C%20embeddings%20and%20exact%20search.md)

## Purpose and prerequisites

Stage 5 implements roadmap M05. Complete Stages 1-4. Allow 8-10 hours. You will combine employee records, application inventory, policy evidence and runtime API data into a traceable access recommendation. The model explains; application code retrieves and authorizes.

The lab uses SQLite initially to make the permission and provenance mechanics reproducible offline. Port the same repository interface to PostgreSQL as an integration exercise. The simplified SQLite example is not a substitute for PostgreSQL's concurrency and production access controls.

## Lesson 1 - Structured records and documents answer different questions

A policy document can say which teams are eligible. The employee database establishes an employee's current team and status. The operational service establishes whether access already exists. None of those sources can safely replace the others.

Define provenance per fact: source system, record ID, revision or observation time, authenticated scope and retrieval outcome. A model sentence joining facts must retain enough provenance for a reviewer to reconstruct the decision.

| Fact | Authoritative source in this lab | Missing-source behavior |
|---|---|---|
| Employee active/team | Business database | Block eligibility decision |
| Application identifier | Application inventory | Clarify unknown application |
| Eligibility policy | Versioned policy document | Block or request policy |
| Existing grant | Mock operational API | Mark execution state unknown |

**Exercise:** write a question that requires all four sources. Explain why a single retrieved paragraph cannot settle it.

## Lesson 2 - Retrieve with authenticated scope

Obtain tenant and actor from the authenticated request context. Do not accept a model's preferred tenant ID as permission to query that tenant. Validate identifiers and use parameterized SQL. Restrict columns, row counts and query shapes through application-selected functions.

Save as `business_context.py`:

```python
import sqlite3

def fixture():
    db = sqlite3.connect(":memory:")
    db.row_factory = sqlite3.Row
    db.execute("CREATE TABLE employee (tenant TEXT, id TEXT, team TEXT, active INTEGER)")
    db.executemany("INSERT INTO employee VALUES (?, ?, ?, ?)", [
        ("alpha", "e1", "engineering", 1),
        ("beta", "e1", "finance", 1),
        ("alpha", "e2", "engineering", 0),
    ])
    return db

def employee_context(db, authenticated_tenant, employee_id):
    if not authenticated_tenant or not employee_id:
        raise PermissionError("Missing authenticated scope or employee ID")
    row = db.execute(
        "SELECT id, team, active FROM employee WHERE tenant=? AND id=?",
        (authenticated_tenant, employee_id),
    ).fetchone()
    if row is None:
        raise LookupError("No accessible employee")
    return {"source_id": f"employee:{authenticated_tenant}:{row['id']}",
            "facts": {"id": row["id"], "team": row["team"],
                      "active": bool(row["active"])}}

if __name__ == "__main__":
    db = fixture()
    assert employee_context(db, "alpha", "e1")["facts"]["team"] == "engineering"
    assert employee_context(db, "beta", "e1")["facts"]["team"] == "finance"
    try:
        employee_context(db, "alpha", "e1' OR 1=1 --")
    except LookupError:
        pass
    else:
        raise AssertionError("Identifier was interpreted as SQL")
    print("Tenant scoping and parameterized-query checks passed")
```

The function assumes its tenant argument came from authentication. A user-facing endpoint must enforce that assumption. Passing arbitrary user input as `authenticated_tenant` would defeat the design even though the SQL remains parameterized.

## Lesson 3 - Validate integration contracts

An API response is external data. Check its schema, application identifier, status values, timestamp format and revision. Normalize time zones and units explicitly. Distinguish absent, unavailable, stale and contradictory information rather than mapping all four to an empty list.

Define a typed enrichment result with `status`, `facts`, `source_id`, `observed_at` and `error_category`. Successful results contain validated facts. Failed results retain operational context without fabricating a business fact.

**Lab:** implement a mock API with cases for accessible grant, no grant, timeout, malformed JSON and mismatched employee ID. A timeout must not become "employee has no access." That inference would turn a network failure into an authoritative fact.

## Lesson 4 - Combine sources without losing authority

Construct the decision context in application code: the employee record, the policy passage, application inventory and operational observation. Make the business-rule decision deterministically where rules are explicit; use the model to explain it with source references.

If two policies conflict, preserve both references and consult the declared authority/version rule. If no such rule exists, mark the decision blocked for policy clarification. Do not simply prefer the text that has the higher embedding similarity.

For mutable facts, define an acceptable freshness interval in the lab specification. A snapshot collected before a long approval pause might be unsuitable at execution time. Revalidate relevant eligibility when resuming the workflow.

## Lesson 5 - Minimize business data in model context

The model needs only the facts required for this decision. Exclude salary, home address and unrelated access records. Column-level minimization is different from tenant authorization; apply both. A response sanitizer cannot undo disclosure that already occurred in a provider request.

**Experiment:** compare an unrestricted employee object with a minimal decision record. Inspect serialized context, source metadata and traces. Confirm that irrelevant sensitive fields are absent in all three locations, including exception logs.

## Guided project - Permission-aware recommendation assembler

1. Add synthetic employee, team, application and approval tables.
2. Implement read-only repository functions with parameterized queries and explicit scope.
3. Define one policy document containing eligibility and approval rules.
4. Build the mock operational API and its failure fixtures.
5. Assemble a typed context bundle with provenance and freshness per source.
6. Produce a recommendation and source-backed explanation using Stage 1's model adapter.
7. Run the same request under two authenticated tenants and two roles.
8. Port the SQL implementation to PostgreSQL, keeping the contract and acceptance cases stable.

Store schema/migration files, seed data, integration fixtures and a fact-to-source evidence table. Retain both the deterministic decision and generated explanation so they can be compared independently.

## Failure clinic

| Failure | Correct distinction | Required response |
|---|---|---|
| Employee not found in accessible scope | No accessible record | Block or clarify; avoid disclosing another tenant's record |
| Grant API timeout | Observation unavailable | Do not claim absence of access |
| Employee changes team during approval | Previously valid data is stale | Re-evaluate eligibility and approval applicability |
| Policy is contradictory | Business rule unresolved | Block decision with both source references |
| API schema changed | Contract failure | Reject payload and surface integration error |

## Assessment and completion

Explain why SQL parameterization does not enforce tenant scope by itself; why "not found" differs from "request failed"; and how a generated explanation can be wrong while a deterministic eligibility calculation is correct.

**Answer guide:** parameters prevent interpretation as SQL syntax, while access scope is a separate predicate/authorization decision. Failure does not establish absence. The model may misrepresent the supplied facts, so validate both decision and explanation.

- [ ] Retrieve under authenticated scope and demonstrate cross-tenant isolation.
- [ ] Reject malformed and mismatched API responses.
- [ ] Trace every material decision fact to a source and observation/revision.
- [ ] Demonstrate stale, missing and conflicting evidence outcomes.
- [ ] Exclude unnecessary personal data from requests and traces.
- [ ] Run the contract against a PostgreSQL integration or record that part as pending.

Stage 6 adds document ingestion and semantic retrieval to this context assembler.

## Working directory and verification boundary

Create `Stage 5/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
