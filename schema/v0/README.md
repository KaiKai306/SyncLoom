# SyncLoom schema v0

Schema v0 is the experimental public compatibility surface for the first source candidate. The schema files own wire field names, required fields, enumerations, unknown-field policy, and extension points. Go types in `internal/model` mirror these contracts but are not a stable importable SDK.

Ownership by document:

- `config`: endpoint selection, state location, deletion limits, link policy, and credential references (never credential values).
- `baseline`: endpoint identity and the last accepted shared entry facts.
- `changeset`: immutable preconditions, operations, dependencies, conflicts, deletion evidence, media-reference impact, and plan identity.
- `receipt`: per-operation apply evidence, replay status, verification, and whether a new baseline was accepted.
- `adapter-message`: process-protocol envelope, methods, and stable error categories.
- `cli-result`: versioned machine-mode command result envelope.

Every contract object rejects unknown critical members by default. Only a member named `extensions` is open-ended. Protocol paths are non-empty and endpoint-relative; they never begin or end with `/`, contain `\\`, contain empty segments, or contain `.` or `..` segments.

Breaking changes require a new schema/protocol version and migration notes. Additive data belongs in an existing explicit `extensions` container until a later version promotes it to an owned field.

## Changeset operation and blocker invariants

The action owns its applicable fields:

| Action | Required | Forbidden | Target precondition |
|---|---|---|---|
| `write` | opposite `sourceEndpoint`, `sourcePath`, `targetHash` | `deletionEvidence` | `absent` or `file`; a file precondition includes `contentHash` |
| `keep-both` | opposite `sourceEndpoint`, `sourcePath`, `targetHash` | `deletionEvidence` | always `absent`, so keep-both never overwrites |
| `mkdir` | no action-specific field | source fields, `targetHash`, `deletionEvidence` | always `absent` |
| `delete` | complete `deletionEvidence` | source fields, `targetHash` | existing `file` or `directory`; file includes `contentHash` |

`operationId` values are unique. Every dependency names another operation in the same changeset, self-dependencies are invalid, and the graph must be acyclic. These cross-item rules are enforced by the Go contract validator and language-neutral negative fixtures because JSON Schema cannot express them completely.

`blocked` is true exactly when `blockers` is non-empty. A conflict has a corresponding `conflict` blocker referencing its `conflictId`; non-conflict blockers use the explicit `delete-budget`, `precondition-drift`, or `capability` kinds. An apply implementation must never execute a blocked changeset.

## Receipt invariants

Only `status=succeeded` with `verification.status=passed` commits a baseline, and then all operation results are `succeeded`. Running receipts use pending verification. Failed or partial receipts use pending/failed verification and never commit a baseline. Failed operation results carry a stable error code; succeeded and skipped results do not. Only an equivalent successful replay sets `replayed=true`.

## Discriminated envelopes

Adapter `messageType` is limited to `request`, `response`, and `error`. Requests require `method` and `payload`; responses require only `payload`; error messages require only the structured `error`. The envelope and stable error categories are the T2 freeze candidate. Method-specific payload semantics are explicitly provisional until T4 and must pass a later protocol freeze.

CLI results are discriminated by `command`, `success`, and `exitCode`. Successful version results contain only `versions`; successful plans contain `result` and an explicit `blocked`; successful apply/verify results contain `result`. Failures contain only a stable error whose code maps to exit codes 2–8.

| Exit | Stable error code |
|---:|---|
| 2 | `invalid-arguments` |
| 3 | `incompatible-version` |
| 4 | `approval-required` or `plan-blocked` |
| 5 | `state-drift` |
| 6 | `adapter-failure` |
| 7 | `partial-or-verification-failed` |
| 8 | `internal-error` |

Successful `plan` payloads contain only `changesetId`; successful `apply` payloads contain `receiptId` and `status=succeeded`; successful `verify` payloads contain `status=verified`.

## Changeset identity

Route A1 is frozen for this formal candidate. After complete JSON Schema and semantic validation, the identity projection removes only the decoded root `/changesetId` and decoded direct `/mediaImpacts/*/mimeHint`. Same-named nested or extension members participate in identity. The projected object is RFC 8785 canonicalized and SHA-256 hashed as `sha256:` plus 64 lowercase hexadecimal digits.

Inputs must be UTF-8, duplicate-free by decoded member name, and within the documented byte/depth/token/number limits. The numeric profile accepts finite binary64 values and legal negative-zero spellings, rejects nonzero underflow and overflow, and restricts integral values to `[-9007199254740991, 9007199254740991]`. Validation always precedes projection and identity. See `testdata/golden/changeset-id-vectors.json` and ADR 0002; Schema JSON files are unchanged by this decision.

## Layered validation contract

SyncLoom-valid requires both JSON-Schema-valid and semantic-valid. JSON Schema
2020-12 owns the portable wire shape: types, required and forbidden fields,
enums, local conditions and uniqueness, closed objects, and path patterns. It
is not a complete proof of SyncLoom validity.

The semantic validator owns cross-element and algorithmic invariants:
operation-ID uniqueness, references, self-dependencies, DAG validity, and
conflict/blocker associations. Other language implementations must satisfy
the same semantic vectors; passing only JSON Schema validation is insufficient.
Validator error prose is implementation-specific and is not frozen.
