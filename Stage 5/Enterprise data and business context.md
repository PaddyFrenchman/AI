# Enterprise data and business context

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 4](../Stage%204/Coding%20agents%20and%20verification-driven%20engineering.md) | [Next: Stage 6](../Stage%206/RAG%20ingestion%2C%20embeddings%20and%20exact%20search.md)

## Purpose and prerequisites

Stage 5 implements roadmap M05. Complete Stages 1-4. Allow 8-10 hours. You will combine employee records, application inventory, policy evidence and runtime API data into a traceable access recommendation. The model explains; application code retrieves and authorizes.

The initial lab uses a typed in-memory Go fixture for reproducible scope checks. The same package includes a `database/sql` PostgreSQL query using `$1`/`$2` parameters and `QueryRowContext`. Configure a PostgreSQL driver such as pgx in your own integration module; the fixture tests do not claim to exercise a real database.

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

Inspect the committed Go repository boundary:

```go
package stage05

import (
	"context"
	"database/sql"
	"errors"
)

type Employee struct {
	ID, Team string
	Active   bool
}
type Row struct {
	Tenant   string
	Employee Employee
}

func Lookup(ctx context.Context, rows []Row, authenticatedTenant, id string) (Employee, error) {
	if err := ctx.Err(); err != nil {
		return Employee{}, err
	}
	if authenticatedTenant == "" || id == "" {
		return Employee{}, errors.New("missing authenticated scope or ID")
	}
	for _, row := range rows {
		if row.Tenant == authenticatedTenant && row.Employee.ID == id {
			return row.Employee, nil
		}
	}
	return Employee{}, sql.ErrNoRows
}

// Open db with a PostgreSQL driver in the real integration; never interpolate values.
func Query(ctx context.Context, db *sql.DB, authenticatedTenant, id string) (Employee, error) {
	var e Employee
	if authenticatedTenant == "" || id == "" {
		return e, errors.New("missing scope or ID")
	}
	err := db.QueryRowContext(ctx, `SELECT id, team, active FROM employee WHERE tenant=$1 AND id=$2`, authenticatedTenant, id).Scan(&e.ID, &e.Team, &e.Active)
	return e, err
}
```

Both `Lookup` and `Query` assume their tenant argument came from authentication. A user-facing endpoint must enforce that assumption. Passing arbitrary user input as `authenticated_tenant` would defeat the design even though the SQL remains parameterized.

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


## Go lab: source, tests and extension

The complete implementation is [examples/stage05/business.go](../examples/stage05/business.go); its [table/behavior tests](../examples/stage05/business_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage05
go test -race ./stage05
```

Keep your own extension under `examples/stage05` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Read authorized transfer, outbox/inbox and journal facts through typed repositories. Follow [practical chapter 03](../Practical%20example/03-tools-and-mcp.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 5 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
