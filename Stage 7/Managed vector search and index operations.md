# Managed vector search and index operations

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 6](../Stage%206/RAG%20ingestion%2C%20embeddings%20and%20exact%20search.md) | [Next: Stage 8](../Stage%208/Advanced%20retrieval%2C%20reranking%20and%20diagnostics.md)

## Purpose and prerequisites

Stage 7 implements roadmap M07. Complete Stage 6 and keep its exact-search baseline. Allow 10-14 hours. You will move the same corpus into managed vector infrastructure, compare approximate search with exact results and practise ingestion recovery and index migration.

The course uses Qdrant as a concrete integration target, including a managed-cloud exercise. The architectural principles transfer to other stores. A local server proves integration mechanics; it does not complete the managed-cloud requirement.

## Lesson 1 - Separate retrieval infrastructure from source authority

The vector collection is a searchable projection of source documents. Retain originals, manifests and stable chunk IDs so you can rebuild it. Store document revision, source location and access metadata in payload fields. An index rebuild should not depend on asking the model to remember what was previously ingested.

Define a collection contract: embedding model/revision, vector dimension, metric, chunking configuration, payload schema and ownership. Reject mismatched vectors before upload. A collection name such as `policies-v2` should correspond to a manifest, not just a convenient string.

## Lesson 2 - Understand approximate search and HNSW

HNSW builds a graph that supports finding nearby vectors without exhaustively scoring every candidate. It trades construction/storage work and potentially missed neighbours for retrieval speed. Distinguish build parameters from query search-effort parameters.

| Concern | Typical experiment | Observe |
|---|---|---|
| Graph construction | Vary supported graph degree/construction effort | Build time, memory, retrieval quality |
| Query effort | Vary supported search effort | Recall relative to exact results and latency |
| Dataset size | Increase corpus while holding queries fixed | Scaling and indexing delay |
| Filtering | Add restrictive tenant/category filters | Eligible recall and query-plan behavior |

Small collections may use a full scan rather than HNSW. A fast query is not proof that the approximate index was used. Inspect collection/index state and documented planner behavior before interpreting results. Qdrant's indexing documentation describes these distinctions.

## Lesson 3 - Establish a Go REST integration contract

The committed `Query` function constructs Qdrant's `/collections/{name}/points/query` request with an authenticated tenant filter, a candidate limit, payload inclusion and exact/HNSW search parameters. Use `net/http` so the wire format and cancellation remain visible. No native binding or secondary language is needed.

```go
package stage07

import (
	"context"
	"errors"
	"github.com/PaddyFrenchman/AI/examples/internal/httpjson"
	"net/http"
	"net/url"
	"strings"
)

type Hit struct {
	ID      any     `json:"id"`
	Score   float64 `json:"score"`
	Payload struct {
		Tenant  string `json:"tenant"`
		ChunkID string `json:"chunk_id"`
	} `json:"payload"`
}

func Query(ctx context.Context, client *http.Client, base, key, collection, authenticatedTenant string, vector []float64, exact bool) ([]Hit, error) {
	if collection == "" || authenticatedTenant == "" || len(vector) == 0 {
		return nil, errors.New("collection, authenticated scope and vector required")
	}
	body := map[string]any{"query": vector, "limit": 5, "with_payload": true, "params": map[string]any{"exact": exact, "hnsw_ef": 64},
		"filter": map[string]any{"must": []any{map[string]any{"key": "tenant", "match": map[string]string{"value": authenticatedTenant}}}}}
	var out struct {
		Result struct {
			Points []Hit `json:"points"`
		} `json:"result"`
	}
	endpoint := strings.TrimRight(base, "/") + "/collections/" + url.PathEscape(collection) + "/points/query"
	if err := httpjson.Do(ctx, client, "POST", endpoint, map[string]string{"api-key": key}, body, &out); err != nil {
		return nil, err
	}
	for _, p := range out.Result.Points {
		if p.Payload.Tenant != authenticatedTenant {
			return nil, errors.New("store returned out-of-scope payload")
		}
	}
	return out.Result.Points, nil
}
```

Run the committed `httptest` protocol test first. It checks request shape and rejects a returned cross-tenant payload as defense in depth. It does not run Qdrant, exercise HNSW or authenticate against a cloud account.

Next start a documented local Qdrant service, create a collection with the actual embedding dimension/metric, and upload synthetic points with stable IDs and tenant/chunk metadata using the documented REST create/upsert operations. Call the same Go query client. Create required payload indexes before measuring filtered approximate retrieval. Record the server version and collection configuration.

The trusted tenant argument must come from your application's verified identity. A model cannot select a different tenant or arbitrary endpoint for this API key. Keep generation/model keys separate from database API keys.

## Lesson 4 - Perform the managed-cloud exercise

Using synthetic data, create a small managed cluster in your own account. Read current service limits and cost controls first. Distinguish the cloud-management credential from the database-access credential. Store secrets outside source control and restrict them to the required collection/operations where the service supports that scope.

Connect using the service URL and database API key from environment variables. Create a versioned collection sized for the real embeddings from Stage 6. Add payload indexes for fields used in filtering where required/recommended by the store. Upload source chunks in bounded batches and wait for confirmed operation status before marking an ingestion batch complete.

**Operational check:** authenticate, query an allowed tenant, attempt an invalid credential, inspect collection health, and show a second tenant's records never enter the model context. Avoid making the endpoint publicly unauthenticated for convenience.

## Lesson 5 - Make ingestion resumable

Use deterministic point IDs and a manifest with pending, submitted, confirmed and failed batch states. On restart, reconcile submitted batches with the store before blindly resending. An idempotent upsert can be retried, but identity and revision mapping still need to be stable.

Introduce a bad-dimension vector midway through a batch and simulate a network failure after submission. Record which items were accepted, rejected or uncertain. Never mark the entire document indexed because one HTTP request was sent.

Track source-to-index lag and failed items. A deleted or access-revoked document must become ineligible promptly, even while a rebuild is running. Permission revocation cannot wait for an eventual model-context cleanup.

## Lesson 6 - Migrate and rebuild safely

Changing the embedding model can require a different dimension or space. Create a separate collection, re-embed from authoritative sources, verify counts and sampled retrieval, then switch an application-owned routing configuration. Keep the prior collection available for a bounded rollback interval defined in your lab plan.

Do not compare raw similarity values across unrelated embedding spaces as if they shared calibration. Run the same labeled questions against both versions and compare relevance and answer support.

**Lab:** deliberately fail the new collection's validation and prove the old routing remains active. Then complete a successful cutover, roll back once, and document how to remove obsolete data safely.

## Guided project - Managed retrieval benchmark

1. Reuse the exact query/corpus manifest from Stage 6.
2. Complete local Go REST/schema/filter integration.
3. Ingest into a managed collection with real embeddings and authenticated access.
4. Record ingestion throughput, failed batches and time until indexed.
5. Compare approximate retrieval with exact Go on the same eligible corpus and metric.
6. Compute overlap with exact top-k separately from human-labeled relevance recall: they measure different things.
7. Vary query effort and report p50/p95 latency, quality, resource configuration and cost.
8. Perform a failed batch recovery, rebuild, model-space migration and rollback.
9. Remove the lab cloud resources and verify teardown.

Store connection configuration without secrets, index schema, manifests, queries, benchmark results and a recovery/cutover runbook.

## Assessment and completion

Explain why local mode cannot prove managed operation, why exact-top-k overlap differs from relevant-document recall, and why an embedding migration cannot be implemented by merely changing the model name in the request builder.

**Answer guide:** cloud adds identity, network, capacity and operations; exact neighbours are a mathematical baseline, not semantic labels; a different embedding space requires consistent regeneration and routing.

- [ ] Verify managed authentication, permission filters and operations.
- [ ] Demonstrate HNSW or document the actual full-scan execution path.
- [ ] Recover a partially failed/uncertain ingestion.
- [ ] Produce reproducible exact/approximate and relevance comparisons.
- [ ] Rebuild, migrate, cut over and roll back without mixing spaces.
- [ ] Document cost limits and verified teardown.

## Primary references

- [Qdrant local quickstart and client examples](https://qdrant.tech/documentation/quickstart/)
- [Qdrant indexing and query-planner considerations](https://qdrant.tech/documentation/manage-data/indexing/)
- Use the Cloud Quickstart linked from the official quickstart for current provisioning and credential steps.


## Go lab: source, tests and extension

The complete implementation is [examples/stage07/vectorstore.go](../examples/stage07/vectorstore.go); its [table/behavior tests](../examples/stage07/vectorstore_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage07
go test -race ./stage07
```

Keep your own extension under `examples/stage07` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Benchmark the bank runbook index and demonstrate filtered rebuild/cutover recovery. Follow [practical chapter 02](../Practical%20example/02-grounded-banking-knowledge.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 7 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
