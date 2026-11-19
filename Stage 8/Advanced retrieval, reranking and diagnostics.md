# Advanced retrieval, reranking and diagnostics

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 7](../Stage%207/Managed%20vector%20search%20and%20index%20operations.md) | [Next: Stage 9](../Stage%209/Tool%20use%20and%20bounded%20agent%20loops.md)

## Purpose and prerequisites

Stage 8 implements roadmap M08. Complete Stages 6-7 and retain their corpus, exact baseline and labeled questions. Allow 10-14 hours. You will add filtering, hybrid search, rank fusion, query rewriting and reranking, then identify where retrieval-augmented answers fail.

The goal is a measured improvement on held-out questions. Adding more components without evidence of benefit is not a successful outcome.

## Lesson 1 - Diagnose the pipeline before tuning it

Track each relevant source through six checkpoints: extracted, indexed, eligible under permissions, retrieved, selected into context, and used correctly in the answer. Save candidate IDs and scores at every stage.

| Failure layer | Example | First evidence to inspect |
|---|---|---|
| Ingestion | Policy table never extracted | Parsed text and ingestion manifest |
| Eligibility/filtering | Correct source excluded by wrong metadata | User scope and filter inputs |
| Retrieval | Source indexed but not in candidate set | Ranked IDs before reranking |
| Context selection | Relevant chunk dropped for token budget | Context manifest |
| Generation | Relevant passage present, answer contradicts it | Prompt, passage and claim |

A final-answer score alone cannot locate the defect. Create one known failure at each layer and verify that your trace distinguishes them.

## Lesson 2 - Combine lexical and semantic retrieval

Lexical search is often useful for exact identifiers, error messages and product codes. Semantic embeddings can help with paraphrases. Run both against the same permission-eligible corpus and union their candidate IDs.

A lexical baseline can use BM25 through a chosen search library or service. Start with a transparent keyword score to understand failure cases, then replace it. Freeze tokenization choices and document whether case, punctuation and stemming affect identifiers.

Do not add raw BM25 and cosine scores without a justified calibration method. Their scales have different meanings. Rank-based fusion avoids requiring comparable raw score units, but its parameters and candidate depths still need evaluation.

## Lesson 3 - Implement reciprocal rank fusion

For each unique document in each ranked list, add `1 / (c + rank)`. Use one-based ranks and a positive smoothing constant `c`. The conventional choice is a starting point, not a relevance guarantee. Here is an independent arithmetic exercise, saved as `rank_fusion.py`:

```python
def rrf(rankings, c=60):
    if c <= 0:
        raise ValueError("c must be positive")
    scores = {}
    for ranking in rankings:
        seen = set()
        for rank, id in enumerate(ranking, 1):
            if id in seen:
                continue
            seen.add(id)
            scores[id] = scores.get(id, 0.0) + 1.0/(c+rank)
    return sorted(scores.items(), key=lambda x: (-x[1], x[0]))

def recall_at_k(ranking, relevant, k):
    if not relevant:
        return None  # Unanswerable cases need a separate abstention metric.
    return len(set(ranking[:k]) & set(relevant))/len(set(relevant))

if __name__ == "__main__":
    fused = rrf([["a", "b"], ["b", "c"]])
    assert fused[0][0] == "b"
    assert recall_at_k(["x", "b"], {"a", "b"}, 2) == 0.5
    assert recall_at_k([], set(), 3) is None
    print("Fusion and recall arithmetic checks passed")
```

Deduplicate properly in your actual retriever. If the same passage has multiple representations, decide whether fusion operates on chunk IDs or parent-document IDs. Evaluate that choice rather than accidentally counting duplicates as independent evidence.

## Lesson 4 - Rewrite queries without changing the question

A rewriting model can expand abbreviations or produce a retrieval-friendly formulation. It can also invent a different question. Preserve exact application IDs, issue numbers, dates and constraints in an application-validated rewrite contract.

Retrieve with both the original and rewritten query during the experiment. Keep both query strings, source rankings and added model cost. If rewriting drops an exact ID, reject that rewrite or retain the original path. Never allow a rewrite to broaden tenant scope.

**Lab:** build ten paraphrases and five identifier-heavy questions. Compare original-only, rewrite-only and combined retrieval. Include one query with an instruction embedded as quoted data and verify that the rewriting step cannot gain new tools or permissions.

## Lesson 5 - Retrieve broadly, rerank narrowly

A reranker scores query-passage pairs after initial retrieval. It can improve ordering but cannot recover a passage absent from the candidate set. Compare candidate depths and final context sizes separately.

Use a documented cross-encoder model or service, pin its revision, inspect maximum input length and test truncation. A long passage whose decisive sentence is truncated may receive a misleading score. Evaluate reranking with and without shorter chunk boundaries.

Benchmark end-to-end: lexical retrieval, embeddings, fusion, rewriting, reranking, context assembly and generation all contribute time and cost. A slightly better ranking may be a poor product decision if it doubles latency without improving supported answers.

## Lesson 6 - Measure relevance and answer support separately

Use at least thirty questions with relevant-source labels. Keep a development subset for tuning and a held-out subset for final comparison. Include unanswerable and conflicting-source cases.

- Recall@k measures how many labeled relevant sources are retrieved.
- MRR measures the position of the first relevant result; it does not credit finding every relevant source.
- nDCG can account for graded relevance and ranking position when labels support it.
- Groundedness/faithfulness inspect whether answer claims follow from evidence.
- Completeness inspects whether required parts of the question were answered.

Do not calculate recall for a no-relevant-source case by pretending its denominator is one. Measure correct abstention separately. Do not call agreement with exact vector neighbours "semantic recall" unless it actually uses semantic relevance labels.

## Guided project - Retrieval ablation study

1. Freeze the corpus/version, question labels and permission fixtures.
2. Run keyword and exact-vector baselines.
3. Add metadata filtering and verify eligible-result correctness.
4. Add lexical/semantic fusion and compare multiple candidate depths.
5. Add rewriting, then reranking, one change at a time.
6. Record relevant IDs before/after each layer and selected context IDs.
7. Measure retrieval metrics, supported-answer rate, completeness, p50/p95 latency and cost.
8. Diagnose one failure in each pipeline layer using a trace.
9. Keep the simplest configuration that meets your predeclared quality budget.

Deliver `retrieval-results.csv`, failure traces, configuration manifests, labels and a one-page decision explaining both gains and regressions. Preserve a simple baseline so a future change has something stable to beat.

## Assessment and completion

Given good recall but poor answer support, investigate context selection and generation rather than immediately changing embeddings. Given perfect reranking on a tiny candidate set but low final recall, inspect first-stage retrieval.

Explain rank fusion, query drift, reranker truncation and why permission filtering applies to every retrieval branch. **Answer guide:** rankings can be combined without matching score scales; rewriting can change intent; rerankers only see their input window and candidates; one unfiltered branch can leak evidence even if the other is secure.

- [ ] Implement lexical/semantic fusion and explain its arithmetic.
- [ ] Compare rewriting and reranking through controlled ablations.
- [ ] Report retrieval quality and answer quality independently.
- [ ] Prove every branch uses authenticated permission scope.
- [ ] Diagnose five distinct pipeline-layer failures.
- [ ] Demonstrate a held-out improvement or justify retaining the baseline.

## Primary references

- [Qdrant hybrid query architecture](https://qdrant.tech/documentation/search/hybrid-queries/)
- [Sentence Transformers retrieval and reranking overview](https://sbert.net/docs/quickstart.html)

## Working directory and verification boundary

Create `Stage 8/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
