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

## Lesson 3 - Establish the local integration contract

Install `qdrant-client` in a stage-local environment and lock the resolved version. Use the documented local in-memory client first to verify mapping and query shape. Save as `vector_store_lab.py`:

```python
from qdrant_client import QdrantClient, models

client = QdrantClient(":memory:")
client.create_collection("course", vectors_config=models.VectorParams(
    size=2, distance=models.Distance.COSINE))
client.upsert("course", points=[
    models.PointStruct(id=1, vector=[1.0, 0.0],
        payload={"tenant": "alpha", "chunk_id": "policy-1"}),
    models.PointStruct(id=2, vector=[0.9, 0.1],
        payload={"tenant": "beta", "chunk_id": "policy-2"}),
], wait=True)
result = client.query_points(
    collection_name="course", query=[1.0, 0.0], limit=5,
    query_filter=models.Filter(must=[models.FieldCondition(
        key="tenant", match=models.MatchValue(value="alpha"))]),
    with_payload=True,
)
assert [p.payload["chunk_id"] for p in result.points] == ["policy-1"]
print("Local vector-store filter integration passed")
```

This learner-run integration uses toy vectors and local mode. It establishes neither cloud authentication nor HNSW performance. Do not present it as either. The tenant filter must be built from authenticated scope in application code, not model input.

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
2. Complete local client/schema/filter integration.
3. Ingest into a managed collection with real embeddings and authenticated access.
4. Record ingestion throughput, failed batches and time until indexed.
5. Compare approximate retrieval with exact FAISS on the same eligible corpus and metric.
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

## Working directory and verification boundary

Create `Stage 7/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
