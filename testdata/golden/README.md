# SyncLoom v0 golden fixtures

These fixtures are language-neutral contract data. Paths are always relative to an endpoint and use `/` separators. Names, content hashes, and endpoint identities are fictional.

- `scenarios.json` is a human-oriented index of three-way classification and safety expectations. It is not a golden artifact and is not an executable planner implementation.
- `artifacts.json` contains all 14 complete, language-neutral T2 artifacts: configuration, shared baseline, left/right scan facts, expected changeset, and receipts for apply cases. T3 must reuse these inputs.
- `model-valid.json` provides one positive JSON instance for every public model.
- `model-invalid.json` lists focused negative examples and the invariant each violates.
  Each case also declares validationLayer, schemaExpectation,
  semanticExpectation, and a stable kebab-case violationCategory.
- `changeset-id-vectors.json` is the reviewed formal Route A1 corpus for validation, exact projection, RFC 8785 canonical bytes, stable rejection classes, and final `sha256:` identities.

All 14 complete artifacts use reviewed IDs and `changesetIdStatus: canonical-v0-rfc8785`; applicable receipts reference the same final ID. The first final-ID application used a hard-coded reviewed map in a PowerShell script, followed by independent recomputation. That actual history and every per-artifact binding are retained in `E:/AI_Workspace/临时文件/2026-08-12/syncloom-v0.1-option-a-preview-formal-candidate-implementation/fix/artifact-review-record.md`. Golden identities must never be updated automatically or without review: recompute to evidence, review validation/projection/canonical bytes per artifact, record the exact application method, and independently recompute the final corpus. Source normalization remains read-only and never replaces source bytes.

## Layered validation contract

An instance is SyncLoom-valid only when both JSON Schema and semantic
validation accept it. JSON Schema checks portable structure; the semantic
validator checks cross-element references, uniqueness, graph, and
conflict/blocker invariants. Do not claim complete SyncLoom validation by
running only a JSON Schema implementation.

The four negative-case metadata fields identify the owning rejection layer,
the expected Schema result, the expected semantic result, and a stable
machine-readable category. The current fixture split is 29 Schema-layer and
5 semantic-layer cases; this is a frozen current corpus count, not a
permanent protocol constant. New cases must declare their layer explicitly.
Third-party validators need not reproduce natural-language error text.
