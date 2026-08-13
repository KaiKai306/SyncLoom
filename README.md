# SyncLoom

> Plan first. Sync safely.

[简体中文](README.zh-CN.md)

SyncLoom is an experimental, content-aware, provider-neutral synchronization orchestrator for files, structured content, and media.

It is designed for workflows where both sides may change independently and where a blind copy is unsafe. Instead of silently choosing a winner, SyncLoom aims to produce an explicit plan that can be reviewed, approved, applied idempotently, verified, and—where the provider allows it—rolled back.

## Project status

SyncLoom is currently in the **pre-alpha source-candidate stage**. Go 1.26 is used for the core and CLI; the v0 public contracts and package layout are experimental and remain subject to breaking changes.

There is no installable release yet. Early versions will be published openly as the project evolves; they should not be treated as production-ready until explicitly stated.

### Experimental JSON dependency

The v0.1 A-Preview candidate has selected, behind an internal facade, the experimental `github.com/go-json-experiment/json` object pinned at `v0.0.0-20260623181947-01eb4420fa68` (commit `01eb4420fa68cc49437c0f7b50647364cb2bae38`). Upstream explicitly warns that publicly available modules should not depend on this experimental module. Exact pinning, facade isolation, and tests do not erase that warning. Upstream stability/support and SyncLoom continuous maintenance, fixed response time, or successful repair are not guaranteed. SyncLoom owns the durable identity semantics and formal vectors and can freeze, disable, replace, migrate, or retire this internal implementation.

For every future Preview release, release/security evidence is current for at most 30 consecutive days and official upstream signals for at most 56 consecutive days; a material event may invalidate either earlier. Every such release must carry a static `valid_through`. After it expires, without a newer attributable project record, treat that release line as **FROZEN / STATUS NOT CURRENT**, not `ACTIVE-PREVIEW`.

This candidate is unreleased and therefore has no release-bound `valid_through`. Its state remains **SELECTED-PENDING-GATES**: candidate-bound security/SBOM/distribution review and native Linux/real-macOS parity are not accepted. See [the dependency disclosure](docs/experimental-dependency.md), [ADR 0002](docs/adr/0002-route-a1-changeset-identity.md), and [third-party notices](THIRD_PARTY_NOTICES.md).

## Technology direction

- **Core and CLI:** Go, with standalone builds planned for Windows, Linux, and macOS.
- **Public contracts:** versioned JSON Schema plus language-neutral golden fixtures.
- **Adapter boundary:** versioned JSON Lines or stdin/stdout RPC instead of Go's native plugin ABI.
- **Git and cloud transport:** compose mature Git tooling and a controlled rclone integration rather than rebuilding transport protocols.
- **Other languages:** future SDKs may wrap the public contracts and process interface, but must not reimplement synchronization decisions.

The current source candidate uses Go 1.26, schema v0, and adapter protocol v0.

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

SyncLoom is licensed under the **Apache License 2.0**. See [LICENSE](LICENSE). There is still no installable release.
