# RAG ingestion, embeddings and exact search

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 5](../Stage%205/Enterprise%20data%20and%20business%20context.md) | [Next: Stage 7](../Stage%207/Managed%20vector%20search%20and%20index%20operations.md)

## Purpose and prerequisites

Stage 6 implements roadmap M06. Complete Stage 5. Allow 12-16 hours. You will build the documentation question-answerer: parse documents, produce traceable chunks, embed them, retrieve exact nearest neighbours and generate cited answers. Compare it with keyword search on at least twenty questions.

RAG means retrieval-augmented generation. Retrieval selects evidence; generation uses it. A retrieval miss cannot reliably be repaired by a more confident prompt. Inspect the evidence before changing the model.

## Lesson 1 - Make ingestion a reproducible pipeline

For each source record, store document ID, revision/content hash, source location, section/page, permissions and ingestion status. Parsing can fail or produce partial text; represent that explicitly. A scanned PDF may need OCR. Tables, headers and page order need inspection rather than assuming extracted text is faithful.

Create ten fictional documents: access policy, onboarding checklist, application catalogue and architecture notes, including two revisions and one deliberately unreadable fixture. Preserve originals and extracted text separately. Do not treat a corrupt document as an empty but successfully indexed document.

For updates, derive chunk identities from document identity, revision and position or content. Re-ingestion must be idempotent. Decide how old revisions become ineligible and how deletion propagates to the index, metadata and cached answers.

## Lesson 2 - Compare five chunking strategies

| Strategy | Mechanic | What to inspect |
|---|---|---|
| Fixed | Split every chosen number of units | Broken sentences and separated definitions |
| Recursive | Try section/paragraph boundaries before smaller splits | Very long sections and code blocks |
| Sentence-aware | Group complete sentences within a budget | A sentence too long to fit |
| Semantic | Group by topical similarity or topic changes | Extra embedding cost and unstable boundaries |
| Overlapping | Repeat a portion between adjacent chunks | Duplicate evidence and extra index size |

Overlap is a property you can combine with another strategy. It is not guaranteed to improve retrieval. Preserve a mapping back to the original page/section so a citation can be checked without guessing where the text came from.

**Lab:** implement fixed character and sentence-aware baselines yourself, then compare recursive and semantic approaches. Use the same extraction, model, question set and evaluation labels. Report chunk count, duplication, ingestion time and relevant-passage recall.

## Lesson 3 - Understand the vector operations

An embedding maps input into a fixed-dimensional numeric representation. The model and its preprocessing define the space. Vectors from different model versions or dimensions must not silently share an index.

Cosine similarity compares directions; dot product also depends on magnitudes unless vectors are normalized. Squared Euclidean distance is a distance, so smaller is better. For unit vectors, squared L2 distance equals `2 - 2 * dot_product`, which explains why normalized cosine and inner-product rankings agree. Reject zero/nonfinite vectors before normalization.

Exact search compares a query with all candidate vectors: work grows roughly with candidate count times dimensions, and float32 vector storage alone uses about `4 * N * d` bytes. Metadata, index overhead and runtime memory add to that.

Save as `exact_search.go` for an offline arithmetic baseline:

```go
package stage06

import (
	"context"
	"errors"
	"github.com/PaddyFrenchman/AI/examples/internal/httpjson"
	"math"
	"net/http"
	"sort"
)

type Record struct {
	ID     string
	Vector []float64
}
type Hit struct {
	ID    string
	Score float64
}

func Unit(v []float64) ([]float64, error) {
	sum := 0.0
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, errors.New("nonfinite vector")
		}
		sum += x * x
	}
	if sum == 0 || math.IsInf(sum, 0) {
		return nil, errors.New("zero or overflowing norm")
	}
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = x / math.Sqrt(sum)
	}
	return out, nil
}
func Search(query []float64, records []Record, k int) ([]Hit, error) {
	if k < 1 {
		return nil, errors.New("positive k required")
	}
	q, err := Unit(query)
	if err != nil {
		return nil, err
	}
	hits := []Hit{}
	seen := map[string]bool{}
	for _, r := range records {
		if r.ID == "" || seen[r.ID] || len(r.Vector) != len(q) {
			return nil, errors.New("ID or dimension mismatch")
		}
		seen[r.ID] = true
		v, err := Unit(r.Vector)
		if err != nil {
			return nil, err
		}
		score := 0.0
		for i := range q {
			score += q[i] * v[i]
		}
		hits = append(hits, Hit{r.ID, score})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].ID < hits[j].ID
		}
		return hits[i].Score > hits[j].Score
	})
	if len(hits) > k {
		hits = hits[:k]
	}
	return hits, nil
}

// Embed uses a documented embeddings endpoint; a supplied URL is trusted config.
func Embed(ctx context.Context, client *http.Client, url, key, model string, input []string) ([][]float64, error) {
	if len(input) == 0 || model == "" || key == "" {
		return nil, errors.New("model, key and input required")
	}
	var response struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	err := httpjson.Do(ctx, client, "POST", url, map[string]string{"Authorization": "Bearer " + key}, map[string]any{"model": model, "input": input, "encoding_format": "float"}, &response)
	if err != nil {
		return nil, err
	}
	if len(response.Data) != len(input) {
		return nil, errors.New("embedding count mismatch")
	}
	out := make([][]float64, len(input))
	dimension := 0
	for _, row := range response.Data {
		if row.Index < 0 || row.Index >= len(out) || out[row.Index] != nil {
			return nil, errors.New("invalid embedding index")
		}
		if dimension == 0 {
			dimension = len(row.Embedding)
		}
		if len(row.Embedding) != dimension {
			return nil, errors.New("dimension mismatch")
		}
		v, err := Unit(row.Embedding)
		if err != nil {
			return nil, err
		}
		out[row.Index] = v
	}
	return out, nil
}
```

These two-dimensional vectors demonstrate mechanics, not learned semantic retrieval.

## Lesson 4 - Obtain real embeddings from Go

The committed package includes an `Embed` client using `net/http`, context cancellation and the documented embeddings JSON protocol. It validates response count, unique indices, vector dimensions and finite nonzero values, then restores input order before normalization. Its `httptest` fixture deliberately returns rows out of order.

For a live exercise, use a supported embedding model and a trusted endpoint such as the documented `/v1/embeddings` API. Keep its API key in runtime configuration. Record exact model/version, dimension, preprocessing and corpus hash alongside the index; do not assume an alias pins model behavior permanently.

You can also call a separately hosted open-source embedding model through a documented HTTP contract. The Go course does not require installing a model-training ecosystem or binding a native vector library. Validate that service's query/document preprocessing and normalization independently. Raw vectors from incompatible spaces cannot be mixed just because their dimensions match.

Use `Search` for the exact kNN baseline, then compare it with the managed HNSW store in Stage 7. This preserves the syllabus's retrieval mathematics and open-source-service option without making a language-specific FAISS binding a prerequisite. A toy two-dimensional test is not evidence of semantic retrieval quality.

## Lesson 5 - Assemble evidence and generate citations

Retrieve top-k candidates under the current user's allowed scope. Put selected passages and source identifiers into the Stage 1 request contract. Ask for a cited answer or missing-evidence outcome. Validate that cited IDs were actually supplied and manually inspect claim support.

Decide how to handle disagreement: prefer a declared authoritative revision, or explicitly report unresolved conflict. Do not merge two contradictory versions into an invented compromise. If the selected passages do not support the requested fact, abstain rather than silently substituting model memory.

For permissions, filtering after generation is too late. Stage 7 will implement query filters in the managed store; retain a source-authorization check before any passage enters model context.

## Guided project - Documentation question-answerer

1. Create the ten-document corpus with source metadata and revisions.
2. Implement parse/validate/chunk/embed/index steps with a manifest and failure status.
3. Build a keyword baseline and exact Go retrieval.
4. Label twenty questions with relevant source passages, including paraphrases, exact IDs, conflicts and no-answer cases.
5. Compare all five chunking approaches and top-k values such as 1, 3 and 5.
6. Tune a similarity threshold on development cases; measure on held-out cases.
7. Generate answers with source references and inspect support manually.
8. Update and delete a document; prove stale chunks cannot appear in the next eligible retrieval.

Keep the corpus manifest, embedding model/revision, index mapping, configuration, labels and a comparison table. Include ingestion failure rate and generation cost, not just a screenshot of a good answer.

## Failure clinic and assessment

If a relevant paragraph is missing, first ask whether parsing retained it, chunking preserved its meaning, indexing included the current revision, retrieval found it, and context selection retained it. Only then inspect generation.

Explain normalized inner product versus cosine, the effect of increasing overlap, why an index dimension change requires a migration, and why a citation ID alone does not prove support.

**Answer guide:** normalized dot product equals cosine; overlap trades continuity for duplication; spaces are defined by model/version/dimensions; citation membership is a mechanical condition while support is semantic.

- [ ] Build a traceable ingestion pipeline and surface parsing failures.
- [ ] Compare keyword and real embedding retrieval on twenty labeled questions.
- [ ] Implement exact Go search and explain its cost.
- [ ] Compare chunking, top-k, overlap and threshold choices fairly.
- [ ] Demonstrate missing, conflicting, updated and deleted-source behavior.
- [ ] Produce supported citations without leaking inaccessible sources.

## Primary references

- [Go math primitives](https://pkg.go.dev/math)
- [Official embeddings API](https://developers.openai.com/api/reference/resources/embeddings/methods/create)
- [Qdrant query/index documentation](https://qdrant.tech/documentation/quickstart/)


## Go lab: source, tests and extension

The complete implementation is [examples/stage06/search.go](../examples/stage06/search.go); its [table/behavior tests](../examples/stage06/search_test.go) are committed alongside it. Do not combine separate package files into one pasted program. From the repository root run:

```bash
cd examples
go test -v ./stage06
go test -race ./stage06
```

Keep your own extension under `examples/stage06` or a separate Go module in this stage's `lab/` directory. Use typed interfaces, `context.Context`, explicit errors and `testing`/`httptest` where appropriate. Record `go version`, the exact revision, configuration, fixtures and actual test results. Run `gofmt`, `go vet` and relevant tests before comparing behavior.

The small checked example demonstrates the mechanism stated in the lesson. Complete the guided integration and assessment separately; passing a local fixture is not evidence of live model quality, managed infrastructure or deployed recovery. See [VALIDATION.md](../VALIDATION.md) for the actual verification boundary.


## Practical example — Simple Banking

Ingest versioned banking specifications and runbooks with citation provenance. Follow [practical chapter 02](../Practical%20example/02-grounded-banking-knowledge.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 6 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
