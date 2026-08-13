# ADR 0002: Route A1 changeset identity

Status: accepted for the v0.1 A-Preview formal candidate; candidate-bound gates remain pending.

## Decision

SyncLoom computes a changeset identity from bounded, untrusted UTF-8 JSON only after JSON grammar, decoded-name duplicate, Unicode, resource-limit, numeric-profile, JSON Schema, and semantic validation succeed. It then removes exactly the decoded root member `/changesetId` and each decoded direct `/mediaImpacts/*/mimeHint`, canonicalizes the projected value according to RFC 8785, hashes the canonical UTF-8 bytes with SHA-256, and formats `sha256:` plus 64 lowercase hexadecimal digits.

Members with the same names in `extensions` or other nested positions participate in identity. Absent, null, empty array, and empty object remain distinct. A non-object root, non-array `mediaImpacts`, or non-object direct array item fails closed.

The implementation lives behind `internal/changesetid`. Callers supply the complete Schema-plus-semantic validator as a required callback, so they cannot reorder validation after projection. Stable failures are SyncLoom-owned stage/code pairs and never expose or unwrap dependency errors.

## Profile and limits

Input is limited to 1 MiB, nesting depth to 32, decoded tokens to 4096, and a number lexeme to 128 bytes. Finite binary64 numbers are required. Nonzero underflow, overflow, and integral values outside `[-9007199254740991, 9007199254740991]` are rejected; legal negative-zero spellings are accepted and canonicalize to zero.

## Dependency boundary

The implementation is pinned to `github.com/go-json-experiment/json` commit `01eb4420fa68cc49437c0f7b50647364cb2bae38`, pseudo-version `v0.0.0-20260623181947-01eb4420fa68`. No upstream type, option, or error is part of a public model, Schema, CLI, protocol, or durable record.

Durable identity semantics belong to SyncLoom, not to this implementation. A replacement must reproduce the formal vectors byte-for-byte and preserve stable failure classes before migration. SyncLoom may freeze, disable, replace, migrate, or retire this route if dependency continuity, correctness, security, or platform gates fail.

## Consequences

Formal vectors and the 14 golden artifacts carry reviewed final IDs. Golden values are never updated automatically. This decision does not establish release readiness, production support, Linux/real-macOS parity, or candidate-bound security/SBOM acceptance.
