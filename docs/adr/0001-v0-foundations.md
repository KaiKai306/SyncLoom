# ADR 0001: v0 foundations

- Status: Accepted
- Date: 2026-08-10

## Decision

SyncLoom's core and CLI use Go 1.26, with the exact build toolchain pinned in `go.mod`. External adapters use a versioned process boundary rather than Go's native plugin ABI. Git integration will invoke the user's system Git with controlled arguments and will not reimplement Git transport.

The repository does not expose a stable Go SDK in v0. Its experimental compatibility surface consists only of versioned JSON Schema, language-neutral golden fixtures, CLI machine output, and the process adapter protocol. Breaking a schema or protocol contract requires a new version identifier and migration notes.

## Consequences

The initial skeleton has no third-party Go modules. Internal packages may change during pre-alpha development. System Git remains an environment dependency and its code is neither copied nor redistributed.
