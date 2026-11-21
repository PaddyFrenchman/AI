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

For each unique document in each ranked list, add `1 / (c + rank)`. Use one-based ranks and a positive smoothing constant `c`. The conventional choice is a starting point, not a relevance guarantee. Here is an independent arithmetic exercise, saved as `rank_fusion.go`:

```go
package stage08

import (
	"errors"
	"sort"
)

type Score struct {
	ID    string
	Value float64
}

func RRF(rankings [][]string, c float64) ([]Score, error) {
	if c <= 0 {
		return nil, errors.New("positive smoothing constant required")
	}
	scores := map[string]float64{}
	for _, list := range rankings {
		seen := map[string]bool{}
		for i, id := range list {
			if seen[id] {
				continue
			}
			seen[id] = true
			scores[id] += 1 / (c + float64(i+1))
		}
	}
	out := []Score{}
	for id, value := range scores {
		out = append(out, Score{id, value})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Value == out[j].Value {
			return out[i].ID < out[j].ID
		}
		return out[i].Value > out[j].Value
	})
	return out, nil
}
func Recall(ranking []string, relevant map[string]bool, k int) *float64 {
	total := 0
	for _, yes := range relevant {
		if yes {
			total++
		}
	}
	if total == 0 {
		return nil
	}
	found := map[string]bool{}
	for i, id := range ranking {
		if i >= k {
			break
		}
		if relevant[id] {
			found[id] = true
		}
	}
	v := float64(len(found)) / float64(total)
	return &v
}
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

## Required production RAG design review

Assemble Stages 5-8 into one Go ingestion-to-answer design. Document source parsing, chunk IDs/revisions, embedding model/dimension, index routing, authenticated filters, retrieval/reranking, context assembly, citations and abstention. Identify the owner and recovery strategy for each boundary.

Evaluate relevant-source recall and answer support separately on the Stage 13 labeled set. Include stale/deleted documents, revoked access, conflicting source versions, missing evidence, partial ingestion failure and an embedding/index migration. Measure freshness lag and demonstrate a rebuild/cutover/rollback without mixing embedding spaces. Apply permission revocation before disclosure even if physical index cleanup is asynchronous.

Deliver the architecture, source/index manifest, per-case retrieval and answer scores, measured latency/cost, one failed-ingestion recovery and the freshness/deletion policy. A vector-search demo alone does not complete the production RAG outcome.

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


## Go lab: source, tests and extension

The complete implementation is [examples/stage08/fusion.go](../examples/stage08/fusion.go); its [table/behavior tests](../examples/stage08/fusion_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage08
go test -race ./stage08
```

Keep your own extension under `examples/stage08` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Diagnose retrieval errors independently from missing or stale transfer evidence. Follow [practical chapter 02](../Practical%20example/02-grounded-banking-knowledge.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 8 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
