# Experimental JSON dependency

The v0.1 A-Preview formal candidate uses the experimental module `github.com/go-json-experiment/json` at pseudo-version `v0.0.0-20260623181947-01eb4420fa68` (commit `01eb4420fa68cc49437c0f7b50647364cb2bae38`) for strict token decoding and RFC 8785 canonicalization.

Upstream explicitly presents this module as experimental and warns that publicly available modules should not depend on it. Exact pinning, internal isolation, and tests do not erase that warning or create upstream support. SyncLoom makes no guarantee of upstream API stability or support, continuous maintenance, a fixed response time, or successful repair. It is isolated behind `internal/changesetid`; no upstream type or error is a public or durable SyncLoom contract. The durable contract is the projection/profile algorithm, formal vectors, ID format, and SyncLoom-owned stable failure classification documented in [ADR 0002](adr/0002-route-a1-changeset-identity.md).

The dependency is pinned by exact pseudo-version and checksums. Upgrades are deliberate evidence events, never floating resolution. If correctness, maintenance, security, licensing, or platform evidence becomes unacceptable, the route may be frozen or disabled while SyncLoom replaces, migrates, or retires the implementation behind the internal facade.

## Evidence freshness and release status

Every future Preview release must carry a static, user-visible status record with its exact release/artifact/dependency identity and ISO 8601 UTC `observed_at` and `valid_through`. Release/security evidence is capped at 30 consecutive days and official upstream signals at 56 consecutive days. A shorter evidence-specific lifetime or material event may invalidate the record earlier, so `valid_through` is the earliest applicable expiry.

After `valid_through`, treat that release line as `FROZEN / STATUS NOT CURRENT` unless a newer attributable project status record explicitly supersedes it. Expiry does not automatically stop, recall, repair, or make an installed copy safe. It ends current assurance and prohibits a new affected release. A newer record must be bound to complete current gates; it cannot erase history or extend assurance without evidence.

The project may freeze or disable the affected route while it evaluates replacement, migration, or retirement. Reactivation requires fresh complete gates and a recorded, separately authorized decision; editing a status label is insufficient.

This source candidate is unreleased and therefore has no release-bound `valid_through`. Its state remains `SELECTED-PENDING-GATES`, not `ACTIVE-PREVIEW`: candidate-bound vulnerability/SBOM and distribution review, plus native Linux and real-macOS parity, have not been accepted. This document is not a release-readiness or production-support statement. Attribution is in [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md).
