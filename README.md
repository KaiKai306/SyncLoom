# SyncLoom

> Plan first. Sync safely.

[简体中文](README.zh-CN.md)

SyncLoom is an experimental, content-aware, provider-neutral synchronization orchestrator for files, structured content, and media.

It is designed for workflows where both sides may change independently and where a blind copy is unsafe. Instead of silently choosing a winner, SyncLoom aims to produce an explicit plan that can be reviewed, approved, applied idempotently, verified, and—where the provider allows it—rolled back.

## Project status

SyncLoom is currently in the **pre-alpha design stage**. Go has been selected for the core and CLI; the public contracts, package layout, and first executable release are still being defined.

There is no installable release yet. Early versions will be published openly as the project evolves; they should not be treated as production-ready until explicitly stated.

## Technology direction

- **Core and CLI:** Go, with standalone builds planned for Windows, Linux, and macOS.
- **Public contracts:** versioned JSON Schema plus language-neutral golden fixtures.
- **Adapter boundary:** versioned JSON Lines or stdin/stdout RPC instead of Go's native plugin ABI.
- **Git and cloud transport:** compose mature Git tooling and a controlled rclone integration rather than rebuilding transport protocols.
- **Other languages:** future SDKs may wrap the public contracts and process interface, but must not reimplement synchronization decisions.

Exact Go, schema, and protocol versions will be frozen with the first source milestone.

## What SyncLoom is for

SyncLoom is intended to provide a deterministic control layer over content synchronization:

```text
scan
  → normalize
  → compare with the last shared baseline
  → plan
  → approve
  → apply
  → verify
  → commit the new baseline
```

Planned capabilities include:

- bidirectional reconciliation from a shared three-way baseline;
- provider-neutral adapters for filesystems, Git, and later cloud storage;
- content-aware diffs for Markdown and structured data;
- media manifests based on stable content hashes;
- serializable, reviewable changesets;
- explicit conflict handling instead of silent last-write-wins;
- idempotent apply operations and verifiable apply receipts;
- deletion budgets, tombstones, boundary checks, and recovery safeguards;
- stable CLI and API contracts suitable for automation and AI tools.

## Safety principles

SyncLoom is being designed around conservative defaults:

- planning is separate from applying;
- conflicts do not overwrite content silently;
- binary conflicts keep both versions by default;
- deletes require explicit evidence and configurable limits;
- credentials are referenced, not stored in synchronization state;
- logs must avoid secrets and sensitive content;
- provider limitations are reported rather than hidden behind false transaction guarantees;
- verification happens before a new synchronization baseline is accepted.

## Initial roadmap

### v0.1 — Core and local/Git workflows

- versioned core contracts;
- three-way baseline and changeset model;
- filesystem adapter;
- Git adapter;
- plan/apply/verify CLI workflow;
- initial Markdown, structured-content, and media handling.

### v0.2 — Cloud transport

- rclone-backed or equivalent cloud adapter;
- provider capability negotiation;
- stronger deletion, recovery, and transfer evidence.

### v0.3 — Adapter ecosystem

- stable adapter SDK;
- versioned machine API;
- third-party adapter and compatibility policy;
- expanded audit and provenance support.

The roadmap is directional. Pre-alpha releases may change contracts as the design is tested.

## Non-goals

SyncLoom is not intended to become:

- a CMS editing interface;
- a real-time collaborative editor or CRDT system;
- a hosted account platform;
- a replacement for Git, rclone, Syncthing, or mature transfer engines;
- a desktop drive-sync client.

The project will prefer composing proven transport and Git tooling while owning the synchronization plan, safety policy, and verification semantics.

## Public project boundary

Examples and fixtures in this repository will use neutral Markdown, JSON, YAML, and media content. The project will not use a private website, private CMS configuration, production directory layout, credentials, or user data as public examples.

## Contributing

Development is just beginning. Contribution, issue, security, and compatibility policies will be added after the first public contracts are proposed.

Until then, please treat the repository as an evolving design and implementation workspace.

## License

SyncLoom is planned to use the **Apache License 2.0**. The license file will be added before the first source release; until then, no license grant should be inferred from this repository.
