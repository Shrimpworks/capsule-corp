# Architecture Decision Records

Architecture Decision Records capture decisions that materially affect security, compatibility, or
the long-term structure of Capsule.

Status values:

- `Proposed`
- `Accepted`
- `Superseded by ADR-NNNN`
- `Rejected`

Accepted ADRs are historical records. Replace an outdated decision with a new ADR instead of
silently rewriting its conclusion. A later ADR may refine an accepted decision without superseding
its core conclusion.

## Index

- [ADR-0001: Jobs, not computers](0001-jobs-not-computers.md)
- [ADR-0002: External isolation is mandatory](0002-external-isolation.md)
- [ADR-0003: Bun-first, runtime-neutral protocol](0003-bun-first.md) — first-runtime ordering
  superseded by ADR-0028; runtime-neutral protocol retained
- [ADR-0004: Guest output is controlled egress](0004-controlled-egress.md)
- [ADR-0005: Go for the initial trusted control plane](0005-go-control-plane.md) — refined by
  ADR-0018
- [ADR-0006: Signed execution plans and per-device identity](0006-signed-plans-and-device-identity.md)
  — superseded by ADR-0010, ADR-0011, and ADR-0014
- [ADR-0007: Regular-file capabilities reference immutable snapshots](0007-snapshot-file-capabilities.md)
- [ADR-0008: Apple Container and gVisor are independent backend targets](0008-apple-container-and-gvisor-backends.md)
  — superseded by ADR-0020
- [ADR-0009: Resource policy is user-owned and exact](0009-user-owned-exact-resource-limits.md)
  — refined by ADR-0011
- [ADR-0010: Separate planning, trusted-host approval/content, and execution authority](0010-separate-planning-approval-content-and-execution.md)
- [ADR-0011: Execute only Supervisor-registered immutable plans](0011-supervisor-registered-plans-and-one-use-attempts.md)
- [ADR-0012: Installation Trust Domain, signed manifests, and trust epochs](0012-installation-trust-domain-and-epochs.md)
- [ADR-0013: Runtime integrity uses authenticated IPC and point-in-time assessments](0013-point-in-time-runtime-integrity.md)
- [ADR-0014: TUF anchors external trust; DIDs are optional identifiers](0014-tuf-trust-and-optional-dids.md)
- [ADR-0015: Supervisor transcripts and composed execution receipts](0015-supervisor-transcripts-and-composed-receipts.md)
- [ADR-0016: Runtime bundle, review, activation, and backend validation are separate](0016-separate-runtime-profile-evidence.md)
- [ADR-0017: V0 omits unsupported authority and uses logical resource slots](0017-narrow-v0-proposal-and-logical-slots.md)
- [ADR-0018: Platform-specific trusted components use least privilege](0018-platform-specific-trusted-components.md)
- [ADR-0019: Use bounded deterministic CBOR and object-specific COSE profiles](0019-bounded-deterministic-cbor-and-cose.md)
  — Proposed; narrow passive I2B1 production-shaped wrapper review `PASSED`, full signed-object and installed-consumer acceptance remains `BLOCKED`
- [ADR-0020: Pivot the production backend from Apple Containerization](0020-pivot-production-backend-from-apple-containerization.md)
  — refined by ADR-0022
- [ADR-0021: Scope operational Keychain groups to security epochs](0021-security-epoch-keychain-groups.md)
- [ADR-0022: Evaluate libkrun/HVF as the native Apple backend candidate](0022-evaluate-libkrun-hvf-native-backend.md)
- [ADR-0023: Bound protocol decoding and registration semantics](0023-bound-protocol-decoding-and-registration.md)
  — Proposed
- [ADR-0024: Bound approval consumption and attempt creation before effects](0024-approval-consumption-and-attempt-creation.md)
  — Proposed
- [ADR-0025: Colocate durable attempt lifecycle state with Supervisor authority state](0025-colocate-durable-attempt-lifecycle-state.md)
  — Proposed
- [ADR-0026: Bind strip-only TypeScript emission before plan registration](0026-bind-pre-approval-typescript-erasure.md)
  — Proposed
- [ADR-0027: Retire the SupervisorCore in-memory scaffold](0027-retire-supervisorcore-scaffold.md)
- [ADR-0028: Select governed deno_core as the first runtime candidate](0028-select-governed-deno-core-first.md)
- [ADR-0029: Select one native-fronted Go Supervisor process for authenticated local IPC](0029-select-authenticated-local-ipc-topology.md)
  — Accepted; S0 review retains the one-process/two-service/four-call topology, while native
  enforcement, two approval/attempt method contracts, installed consumers, and product IPC remain
  `BLOCKED`
- [ADR-0030: Define the passive TypeScript approved-byte migration boundary](0030-define-typescript-approved-byte-migration-boundary.md)
- [ADR-0031: Checkpoint closed Supervisor cohorts into immutable retained archives](0031-checkpoint-closed-supervisor-cohorts.md)
  — Proposed; F1-F5 fixed-store oracle and F6 documentation-only checkpoint `PASSED` in their exact
  scopes; F6 execution/selection and restore activation remain `BLOCKED`
- [ADR-0032: Select an enrolled TypeScript Source Preparer and immutable source store](0032-select-enrolled-typescript-source-preparer.md)
  — Proposed
- [ADR-0033: Select an enrolled BSD `flock` object for Supervisor ownership](0033-select-enrolled-flock-supervisor-owner.md)
  — Proposed
- [ADR-0034: Freeze a single-file `.mjs` first-release contract](0034-freeze-mjs-first-release-contract.md)
- [ADR-0035: Select a disposable `.mjs` Source Validator](0035-select-disposable-mjs-source-validator.md)
- [ADR-0036: Select role-separated Source Validator launchers and reactive footprint policy](0036-select-role-separated-source-validator-launchers.md)
- [ADR-0037: Freeze the passive one-application macOS installation I0 contract](0037-freeze-passive-macos-installation-i0-contract.md)
- [ADR-0038: Select a one-shot Trust Coordinator to authorize Supervisor-created protected state](0038-select-one-shot-coordinator-supervisor-bootstrap.md)
  — Proposed; passive I2B1 wrapper review and I2B2 construction `PASSED`, installed I2B remains `BLOCKED`
- [ADR-0039: License Capsule-owned material under Apache-2.0](0039-license-capsule-under-apache-2.0.md)
- [ADR-0040: Freeze the owner-only internal alpha posture](0040-freeze-owner-only-internal-alpha-posture.md)
  — Accepted; fixed benign guest is a separate experiment, hostile owner-only alpha is the product checkpoint, external alpha is later
- [ADR-0041: Freeze the passive fixed-owned-guest successor contract](0041-freeze-passive-fixed-owned-guest-successor.md)
  — Accepted; C2B v3 passive binding `PASSED`, current-source runnable artifacts and guest admission remain `BLOCKED`
- [ADR-0042: Freeze the passive durable completion-last transaction](0042-freeze-passive-durable-completion-transaction.md)
  — Proposed; fixed-file/FakeBackend oracle `PASSED`, product completion/store integration remains `BLOCKED`
- [ADR-0043: Freeze Broker rendering and approval verification](0043-freeze-broker-rendering-and-approval-verification.md)
  — Accepted; passive projection and public-key-only COSE verification `PASSED`, installed UI, key use, IPC, and product activation remain `BLOCKED`
- [ADR-0044: Select one private-XPC internal-alpha CLI submission adapter](0044-select-private-xpc-internal-alpha-cli-adapter.md)
  — Accepted; passive logical contract `PASSED`, installed authenticated adapter remains `BLOCKED`
- [ADR-0045: Select versioned Supervisor authority epochs](0045-select-versioned-supervisor-authority-epochs.md)
  — Proposed; passive decision and inert I2B3 packet `PASSED`, installed identity-separation and
  protected-root evidence remain `BLOCKED`
- [ADR-0046: Freeze the passive typed guest transport](0046-freeze-passive-typed-guest-transport.md)
  — Accepted; C5a passive byte/state/restoration conformance `PASSED`, controlled C5b execution,
  installed composition, and admission remain `BLOCKED`

- [ADR-0047: Prepare an attempt-bound teardown obligation before launch](0047-prepare-teardown-obligation-before-launch.md)
  — Accepted after explicit maintainer direction; causal-clock correction and CI
  `PASSED` at `a985707`, successor-cycle review 2 **Ready with non-blocking follow-ups**;
  runnable/installed/guest/product work remains `BLOCKED`

- [ADR-0048: Separate C5b19 evidence custody and owner freshness](0048-separate-c5b19-evidence-custody.md)
  — Accepted for C5b19 offline work only. Live work remains `BLOCKED`.

- [ADR-0049: Park the C5b19 native candidate pending launch evidence](0049-park-c5b19-native-candidate.md)
  — Accepted for Gate 4R R6. Native qualification remains **BLOCKED**.

- [ADR-0050: Retain canonical inline input with its registration](0050-retain-canonical-inline-input.md)
  — Accepted. Custody principle only.

- [ADR-0051: Separate installed simulation authority from execution](0051-separate-installed-simulation-authority.md)
  — Proposed. Offline preparation only. Installed work remains `BLOCKED`.

- [ADR-0052: Share the native draft core](0052-share-native-draft-core.md)
  — Accepted. App and future CLI share local inspection only.

- [ADR-0053: Propose inline input registration](0053-propose-inline-input-registration.md)
  — Proposed. Offline contract only.

- [ADR-0054: Propose a runner prelude for transport v2](0054-propose-runner-prelude.md)
  — Proposed. Offline containment only.

Use [the ADR template](TEMPLATE.md) for new decisions.
