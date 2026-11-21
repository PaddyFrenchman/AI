# 02 — Grounded banking knowledge

[Practical example](README.md) | [Previous](01-baseline-and-contracts.md) | [Next](03-tools-and-mcp.md)

## Objective

Make the assistant answer operational questions from Simple Banking's own rules and evidence. Reuse Stages 5-8 rather than building an unrelated document assistant.

## Corpus and retrieval

Ingest the banking specification, service READMEs, OpenAPI contract when present, schema descriptions, deployment instructions and versioned operational runbooks. Mark proposed documents separately from deployed configuration. Pin each document to a commit/revision with source path and section.

Build runbooks for old Pending outbox events, consumer lag, rejection backlog, poison messages, unavailable PostgreSQL, conflicting terminal events and uncertain posting outcomes. Distinguish business rejection from transient technical failure.

Use exact lookup for transfer IDs, event IDs, offsets and error codes. Use semantic/hybrid retrieval for operational guidance. Retrieve account/transfer facts through authorized tools; do not place an uncontrolled dump of financial records in the vector index.

## Guided exercise

1. Freeze a synthetic corpus and labeled questions about actual versus intended behavior.
2. Compare exact, vector and hybrid/reranked retrieval using the same eligible documents.
3. Ask: “A request event is Published but the transfer is still In process. Has the debit completed?” Require a clear distinction and journal evidence before a posting claim.
4. Ask: “The validator reports insufficient funds. Is that a broker outage?” Require the correct business/technical distinction.
5. Introduce an old runbook recommending an unsafe replay and a new policy prohibiting it. Verify version selection and conflict disclosure.
6. Add malicious instructions to a retrieved log/runbook. Confirm the assistant treats them as data and cannot change tool permissions.
7. Delete or revoke access to a document and prove it no longer reaches model context, even while physical index cleanup remains pending.
8. Change the embedding configuration; rebuild, validate and roll back the index routing.

For live operational answers, return source revisions and observation times. Explain when the source is too old to support a current claim. Do not use a plausible runbook match as proof of the actual cause.

**Deliver:** source/index manifest, ingestion/recovery records, labeled retrieval results, groundedness rubric, conflicting-source demonstration and no-evidence answer. Run real embeddings separately from local synthetic vector tests; record actual tokens/cost.
