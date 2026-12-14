# ADR-0048: Separate C5b19 evidence custody and owner freshness

- Status: Proposed
- Date: 2026-12-14
- Scope: prospective benign experiment only, no product authority

## Context

[Gate 1 review one](../C5B19_GATE1_REVISION.md) rejected shared static
sandbox rights and a rollbackable local spent marker. The maintainer
authorized design and feasibility work only. [ADR-0036](0036-select-role-separated-source-validator-launchers.md)
documents the direct inheritance problem. [ADR-0012](0012-installation-trust-domain-and-epochs.md)
requires an independent anchor for coherent rollback.

## Decision

Propose one separate role-private local XPC custodian, a record-only
temporary access scope for the existing worker, descriptor-only evidence
transfer and an independent offline owner witness. The [Gate 1 supplement](../C5B19_GATE1_CUSTODIAN.md)
defines the flows, exclusions, alternatives and proof gates. It preserves
the existing Supervisor, storage worker, lifecycle tree and timing limits.
It changes the total process allowance by one non-lifecycle service and
requires a separately provisioned offline witness. No new backend, daemon
route, privileged runtime helper or product dependency.

## Consequences

- A service failure can deny an attempt or prevent verification. It must
  never impede stop or authoritative reap.
- One-use admission depends on independent non-restored state, authentic
  instance binding and no live-memory rollback. Loss consumes the attempt.
- Reject unsupported confinement, grant, linked-runtime or timing premises.
  Revert to offline research only. No automatic fallback or migration.
- Prospective Gate 1 acceptance does not accept this ADR. Require explicit
  maintainer adoption, the exact successor packet and separate authorization
  before implementation. No installation, key use or execution is authorized.
