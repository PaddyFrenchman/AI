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

Save as `exact_search.py` for an offline arithmetic baseline:

```python
import math

def unit(vector):
    if not vector or not all(math.isfinite(x) for x in vector):
        raise ValueError("Invalid vector")
    norm = math.sqrt(sum(x*x for x in vector))
    if norm == 0:
        raise ValueError("Zero vector")
    return [x/norm for x in vector]

def search(query, records, k):
    if k < 1:
        raise ValueError("k must be positive")
    q = unit(query)
    scored = []
    for id, vector in records:
        if len(vector) != len(q):
            raise ValueError("Dimension mismatch")
        score = sum(a*b for a, b in zip(q, unit(vector)))
        scored.append((id, score))
    return sorted(scored, key=lambda x: (-x[1], x[0]))[:k]

if __name__ == "__main__":
    result = search([1, 0], [("policy", [2, 0]), ("other", [0, 1])], 2)
    assert result[0][0] == "policy" and result[0][1] == 1.0
    try:
        search([1, 0], [("bad", [1])], 1)
    except ValueError:
        pass
    else:
        raise AssertionError("Dimension mismatch accepted")
    print("Exact-search arithmetic checks passed")
```

These two-dimensional vectors demonstrate mechanics, not learned semantic retrieval.

## Lesson 4 - Use a real embedding model and FAISS

Create a stage-local environment and install `numpy`, `faiss-cpu` and `sentence-transformers`; lock the resolved versions. Select a documented embedding model from Hugging Face, inspect its license, maximum input length and required query/document prefixes, and pin its repository revision. A model download is an external operation; the local arithmetic lab does not require it.

The following integration example expects `EMBED_MODEL` containing that chosen model ID and `EMBED_REVISION` containing its verified repository revision. Save as `faiss_lab.py`. It is a learner-run integration, not an already measured experiment.

```python
import os
import faiss
import numpy as np
from sentence_transformers import SentenceTransformer

texts = ["Engineering access requires manager approval.",
         "The garden watering schedule is weekly."]
model = SentenceTransformer(os.environ["EMBED_MODEL"],
                            revision=os.environ["EMBED_REVISION"], device="cpu")
vectors = model.encode_document(texts, normalize_embeddings=True)
vectors = np.ascontiguousarray(vectors, dtype="float32")
query = model.encode_query(["Who approves engineering access?"],
                           normalize_embeddings=True)
query = np.ascontiguousarray(query, dtype="float32")
index = faiss.IndexFlatIP(vectors.shape[1])
index.add(vectors)
scores, positions = index.search(query, 2)
for score, position in zip(scores[0], positions[0]):
    if position >= 0:
        print(float(score), texts[position])
```

Keep an explicit position-to-chunk-ID mapping alongside the index. Do not confuse a FAISS row number with a stable document identifier. Verify expected retrieval empirically; no universal similarity score proves relevance.

## Lesson 5 - Assemble evidence and generate citations

Retrieve top-k candidates under the current user's allowed scope. Put selected passages and source identifiers into the Stage 1 request contract. Ask for a cited answer or missing-evidence outcome. Validate that cited IDs were actually supplied and manually inspect claim support.

Decide how to handle disagreement: prefer a declared authoritative revision, or explicitly report unresolved conflict. Do not merge two contradictory versions into an invented compromise. If the selected passages do not support the requested fact, abstain rather than silently substituting model memory.

For permissions, filtering after generation is too late. Stage 7 will implement query filters in the managed store; retain a source-authorization check before any passage enters model context.

## Guided project - Documentation question-answerer

1. Create the ten-document corpus with source metadata and revisions.
2. Implement parse/validate/chunk/embed/index steps with a manifest and failure status.
3. Build a keyword baseline and exact FAISS retrieval.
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
- [ ] Implement exact FAISS search and explain its cost.
- [ ] Compare chunking, top-k, overlap and threshold choices fairly.
- [ ] Demonstrate missing, conflicting, updated and deleted-source behavior.
- [ ] Produce supported citations without leaking inaccessible sources.

## Primary references

- [FAISS getting started](https://github.com/facebookresearch/faiss/wiki/Getting-started)
- [FAISS metrics and normalization](https://github.com/facebookresearch/faiss/wiki/MetricType-and-distances)
- [Sentence Transformers quickstart](https://sbert.net/docs/quickstart.html)
- [Embedding API and model configuration](https://www.sbert.net/docs/package_reference/sentence_transformer/model.html)

## Working directory and verification boundary

Create `Stage 6/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
