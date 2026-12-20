# Documentation

Start with [what to build next](CURRENT_WORK_PLAN.md#m11-product-delivery)
and [what works today](STATUS_LANGUAGE.md#current-workstream-dashboard).
For the next deployment decision, see the [core MVP decision brief](CORE_MVP_DECISION_BRIEF.md).
See the [single-Mac residual-risk assessment](RESIDUAL_RISK_PROOFS_A_B.md) for the proposed development-mode claim and its conditions.
Read the [deployment redesign study](DEPLOYMENT_REDESIGN_STUDY.md) for the follow-up to owner decision 1.
See the [Mac service account launch review](research/MACOS_SERVICE_ACCOUNT_LAUNCH_REVIEW.md) for the one-Mac follow-up.
See [installation integrity and approved execution prior art](research/PRIOR_ART_INSTALL_INTEGRITY_AND_APPROVED_EXECUTION.md) for the single-Mac evidence limits.
See [macOS launch-origin prior art](research/PRIOR_ART_MACOS_LAUNCH_ORIGIN.md) for the same-user selection test.

Capsule is a security boundary under design. Read these documents before changing protocol,
policy, execution, identity, content, runtimes, backends, updates, or evidence:

1. [Project definition](PROJECT.md) — scope, principles, agreed direction, and success criteria
2. [Security overview](SECURITY_OVERVIEW.md) — approachable explanation of the layers, mechanisms,
   evidence, and current limitations
3. [Architecture](ARCHITECTURE.md) — daemon/Broker/Supervisor authority and storage boundaries
4. [Technical design](TECHNICAL_DESIGN.md) — integrated v0 protocol, trust, lifecycle, and evidence
5. [Threat model](security/THREAT_MODEL.md) — adversaries, invariants, attack surface, and severity
6. [Feasibility spikes](FEASIBILITY_SPIKES.md) — disposable evidence gates before schema freeze
7. [Roadmap](ROADMAP.md) — risk-reduction order and phase exit evidence
8. [Architecture decisions](adr/README.md) — accepted decisions and historical supersession
9. [Related systems and design influences](RELATED_SYSTEMS.md) — public precedents, reusable
   lessons, rejected patterns, and the boundary between comparison and Capsule evidence
10. [Ecosystem reuse and adoption map](ECOSYSTEM_REUSE_AND_ADOPTION.md) — roadmap-specific
    build-vs-adopt decisions, dependency authority/TCB classification, bounded spikes, and the
    mandatory dependency-policy checklist
11. [Work status language](STATUS_LANGUAGE.md) — the required `PASSED`, trended `IN_PROGRESS`,
    `BLOCKED`, and true-path-abandonment `NO_GO` vocabulary
12. [Experiment archive](EXPERIMENT_ARCHIVE.md) — immutable migration identity, evidence-linking
    rules, and the boundary between product conformance fixtures and disposable spike code
13. [macOS installation and distribution plan](MACOS_INSTALLATION_AND_DISTRIBUTION_PLAN.md) — one-
    application packaging direction, role boundaries, setup/update/repair/uninstall sequencing,
    staged MVP scope, blockers, and the focused Apple-platform research brief
14. [macOS I2A protected-root bootstrap decision](MACOS_INSTALLATION_I2A_PROTECTED_ROOT_BOOTSTRAP_DECISION.md)
    — selected Coordinator/Supervisor authority split, signed request/record contract,
    descriptor-relative ordering, fault oracles, and exact I2B slices
15. [macOS I2B3 signing preflight and stale-profile blocker](MACOS_INSTALLATION_I2B3_SIGNING_PREFLIGHT_AND_STALE_PROFILE_BLOCKER.md)
    — exact Team-3DDR profile/signing readback, mandatory stale-profile mutation stop, cleanup,
    and the architecture decision required before protected-root execution may resume
16. [Apple certificates, credentials, identifiers, entitlements, and Capsule keys](APPLE_CERTIFICATES_CREDENTIALS_AND_KEYS.md)
    — canonical Team-ID decision, environment/component matrices, safe setup and verification,
    storage/rotation policy, redacted inventory, and Dylan's next actions
17. [Internal-alpha architecture and release audit](ALPHA_ARCHITECTURE_AND_RELEASE_AUDIT.md) — the
    reconciled owner-only alpha scope, ranked blockers, risks, minimum hostile corpus, and external-
    alpha boundary
18. [Alpha vertical-flow readiness](ALPHA_VERTICAL_FLOW_READINESS.md) — exact existing
    contracts/mechanics, missing consumers, corrected authority boundaries, and ordered product
    closure
19. [First owned guest execution checkpoint](FIRST_OWNED_GUEST_EXECUTION_CHECKPOINT.md) — the first
    real fixed governed-runtime/libkrun guest, exact lifecycle evidence, evidence-led iteration,
    and the later exact 30-marker fixed hostile-denial checkpoint and claim boundary
20. [Broker rendering and approval conformance v0](BROKER_APPROVAL_CONFORMANCE_V0.md) — passive
    Supervisor-owned projection, public-key-only COSE verification, exact claim boundary, and
    installed-product blockers
21. [Approval Broker live-signing evidence brief](BROKER_LIVE_SIGNING_EVIDENCE_BRIEF.md) — R3
    read-only Apple-platform research, Supervisor-owned durable approval authority, experiment-only
    accessibility/signature candidates, and the separately authorized installed-harness boundary
22. [Public-key approval to FakeBackend integration](APPROVAL_FAKE_LIFECYCLE_INTEGRATION.md) —
    unwired public-fixture verification, durable one-attempt creation, response-loss/restart
    convergence, and `AttemptID`-only no-guest fake lifecycle evidence
23. [Current work plan](CURRENT_WORK_PLAN.md) — product priorities, acceptance criteria and blockers.
    See [work plan history](CURRENT_WORK_PLAN_HISTORY.md) for superseded assignments and earlier checkpoints.
24. [C5b19 benign teardown experiment plan](C5B19_BENIGN_TEARDOWN_EXPERIMENT_PLAN.md) —
    bounded fault matrix and review gates

25. [C5b19 Gate-3 completion plan](C5B19_GATE3_COMPLETION_PLAN.md) — scope and acceptance criteria

26. [C5b19 D1 offline checkpoint](C5B19_D1_OFFLINE_CHECKPOINT.md) — synthetic scenarios,
    timing and admission corrections, independent acceptance and reproduction instructions

27. [C5b19 D2 offline checkpoint](C5B19_D2_OFFLINE_CHECKPOINT.md) — frozen codecs,
    bridge and worker acceptance with simulated storage effects

28. [Overnight recovery plan](C5B19_OVERNIGHT_PLAN.md) — D3 priorities, stop
    conditions and morning handoff

29. [D3 morning report](C5B19_D3_MORNING_REPORT.md) — simulation results,
    independent findings, timing corrections and acceptance decision

30. [Gate 3 handoff](C5B19_GATE3_HANDOFF.md) — scoped D4 acceptance
31. [Gate 4 first review](C5B19_GATE4_REVIEW.md) — original findings
32. [Gate 4 remediation](C5B19_GATE4_REMEDIATION.md) — corrected build and remaining conditions
33. [Gate 4 ordinary review](C5B19_GATE4_ORDINARY.md) — split decision and offline reproduction
34. [Verifier clock and custody](C5B19_GATE4_CLOCK_CUSTODY.md) — ordinary checks and admission blockers
35. [Reopened Gates 1 and 2](C5B19_GATE12_OPTIONS.md) — deployment and custody recommendation
36. [Gate 1A and 1B feasibility](C5B19_GATE1_FEASIBILITY.md) — handoff discrepancies and runtime evidence
37. [Gate 1 revision review](C5B19_GATE1_REVISION.md) — handoff corrections and two initial design blockers
38. [Gate 1 acceptance](C5B19_GATE1_CUSTODIAN.md) — separate custody, owner witness and remaining proof
39. [Gate 2 successor packet](C5B19_GATE2_SUCCESSOR.md) — deployment, messages, handoff and qualification
40. [Gate 3 v2](C5B19_GATE3_V2_HANDOFF.md) — simulated successor and independent review
41. [Gate 4 v2 plan](C5B19_GATE4_V2_PLAN.md) — launch identity and ordinary qualification evidence
42. [Launch identity research](C5B19_LAUNCH_IDENTITY_RESEARCH.md) — origin, replacement and XPC sender evidence
43. [Gate 4R](C5B19_GATE4R.md) — launch authority, teardown evidence and independent review
44. [Product work after Gate 4R](PRODUCT_WORK_AFTER_GATE4R.md) — offline submission and Broker preview recommendation
45. [Milestone 1](OFFLINE_BROKER_PREVIEW.md) — offline submission through Broker preview
46. [Milestone 2](OFFLINE_APPROVAL_EXPERIENCE.md) — offline approval experience
47. [Milestone 3](OFFLINE_ATTEMPT.md) — simulated attempt, completion and recovery
48. [Milestone 4](OFFLINE_RESULTS.md) — offline results, unsigned receipt preview and audit trail
49. [Milestone 5](ALPHA_INTEGRATION_ASSESSMENT.md) — integration assessment and recommended path to owner-only alpha
50. [Milestone 6](OFFLINE_INPUT_CUSTODY.md) — offline registration and canonical input custody
51. [Milestone 7 preparation](INSTALLATION_TRUST_READINESS.md) — installed identity and trust evidence plan
52. [Milestone 7 design](MILESTONE_7_DESIGN.md) — custody adoption review, authority, storage and IPC
53. [E1 authorization proposal](E1_AUTHORIZATION_PROPOSAL.md) — scope and decision record for a later grant
54. [E1 readiness](E1_READINESS.md) — prerequisite reconciliation and ungranted manifest
55. [Integrated offline baseline](INTEGRATED_OFFLINE_BASELINE.md) — PR audit and integration path
56. [E1 offline handoff](E1_OFFLINE_HANDOFF.md) — synthetic decisions and future no-launch scope
57. [E1-15 observation feasibility](E1_OBSERVATION_FEASIBILITY.md) — coverage, limits and diagnostic options
58. [Milestone 8 integration](MILESTONE_8_INTEGRATION.md) — offline single-registration integration and no-guest checkpoint
59. [Identity diagnostic proposal](IDENTITY_DIAGNOSTIC_PROPOSAL.md) — separate, ungranted comparison with no E1 credit
60. [Milestone 9 preparation](MILESTONE_9_PREPARATION.md) — simulation authority, persistent state and installation dependencies
61. [Milestone 10 delivery](MILESTONE_10_DELIVERY.md) — offline rehearsal and the two decisions before installed execution

The [2026-10-15 project recovery report](PROJECT_RECOVERY_2026_10_15.md) records contributor-tool
readiness, the reproduced baseline, prioritized repairs and the initial execution plan.

For live per-item status, see the
[current workstream dashboard](STATUS_LANGUAGE.md#current-workstream-dashboard). The paragraphs
below are a reading guide to the underlying decision and evidence documents, not a status
restatement.

The completed Gate C tracks are synthesized in
[Gate C implementation readiness](GATE_C_READINESS_CHECKPOINT.md). Their independent review and
the exact pre-user-byte branch point are recorded in
[Gate C P0 reconciliation](GATE_C_P0_RECONCILIATION.md).

The installed-owner lane's current decision input is the
[Supervisor authority-epoch experiment packet](MACOS_INSTALLATION_I2B3_SUPERVISOR_AUTHORITY_EPOCH_EXPERIMENT.md).
Its inert matrix is `PASSED`; ADR-0045 E1 identity-separation mutations and later Keychain,
service, protected-root, and store evidence remain separately authorized blockers.

The first backend-independent implementation record is
[Phase 2A contract foundation](PHASE_2A_CONTRACT_FOUNDATION.md). Its three independent contract,
migration, and conformance reviews are consolidated in
[Phase 2A parallel-review synthesis](PHASE_2A_PARALLEL_REVIEW_SYNTHESIS.md).
The proposed exact validator and registration rules for the next slice are in
[Phase 2B boundary decisions](PHASE_2B_BOUNDARY_DECISIONS.md).
The next Supervisor retention boundary is defined in
[Proposed ADR-0031](adr/0031-checkpoint-closed-supervisor-cohorts.md) and its
[archive/compaction conformance plan](SUPERVISOR_ARCHIVE_COMPACTION_PLAN.md). The documentation-only
[F6 SQLite research and execution checkpoint](SUPERVISOR_ARCHIVE_F6_SQLITE_EXPERIMENT_PACKET.md)
freezes one separately authorized comparator packet without selecting a dependency or changing
F6/product-admission status.

The cross-phase provenance, task-to-evidence mapping, merged integration checkpoints, and current
handoff are maintained in the [workstream and evidence ledger](WORKSTREAM_EVIDENCE_LEDGER.md).
The dependency-ordered actions are maintained separately in the
[current work plan](CURRENT_WORK_PLAN.md).

The [R3 Approval Broker live-signing brief](BROKER_LIVE_SIGNING_EVIDENCE_BRIEF.md) keeps the
Supervisor's durable `SubmitApprovalV0` commit as the approval-authority linearization point. It
selects no durable Broker journal and treats the accessibility and raw-signature values only as
disposable installed-harness candidates. R3 is `PASSED`; the harness, installed authenticated
service boundary, product consumers, and admission remain `BLOCKED`.

See the [governed fork drift evaluation](GOVERNED_FORK_DRIFT_EVALUATION.md) for update
options and replay evidence.

The governed runtime's first composed-profile slice is the passive
[C1 controlled-development composition contract](protocol/GOVERNED_DENO_CORE_C1_COMPOSITION.md).
The exact unsigned governed Linux/arm64 candidate and its publication/admission boundary are in the
[governed runtime release-candidate contract](GOVERNED_RUNTIME_RELEASE_CANDIDATE.md).
It fixes the intended `.mjs` JSON-in/JSON-out surface and exact governed construction identities
without creating a guest or admitting a runtime. The follow-on passive
[C2A execution-profile contract](protocol/GOVERNED_DENO_CORE_C2A_EXECUTION_PROFILE.md) freezes the
refusing descriptor, candidate machine, transport, teardown, artifact-blocker, known-answer, and
C2B evidence profile without executing it. C2B owns separately authorized composed execution
evidence. The first fixed benign [owned-guest checkpoint](FIRST_OWNED_GUEST_EXECUTION_CHECKPOINT.md)
passes only for its exact v19 experiment, and its exact v27 successor passes the fixed 30-marker
hostile-denial corpus with zero network/credential authority or traffic. Passive C5a transport
conformance and the exact no-run
[C5b7 deterministic runtime root](https://github.com/Shrimpworks/capsule-experiments/tree/78485fb91a31733c568fe43e5fa295474e5956e1/experiments/typed-guest-transport-c5b7-deterministic-runtime-root)
are now `PASSED` in their bounded scopes; controlled C5b transport, broader installed/platform/
lifecycle evidence, and runtime/profile admission remain blocked.
The follow-on
[C2B fixed-fixture passive binding](protocol/GOVERNED_DENO_CORE_C2B_PASSIVE_BINDING.md) freezes the
unchanged C1/C2A relationship to one exact historical governed build candidate. Its immutable
[v2 successor](protocol/GOVERNED_DENO_CORE_C2B_PASSIVE_BINDING_V2.md) binds reviewed merged no-guest
artifact closure under a new identity while keeping final execution/admission inputs null. Neither
wires a consumer or changes C2B execution or admission status. The
[v3 passive successor](protocol/GOVERNED_DENO_CORE_C2B_PASSIVE_BINDING_V3.md) replaces those nulls
with closed roles, omitted unsupported resource fields, exact current governed source identities,
and a composed passive-contract digest while preserving typed blockers for current-source libkrun
and final runner artifacts. The immutable
[v4 materialized successor](protocol/GOVERNED_DENO_CORE_C2B_MATERIALIZED_PROFILE_V4.md) closes only
those build/static blockers with exact accepted header/current-source libkrun, independent ABI
review, unsigned final runner bytes, and a new composed digest. It also wires no consumer,
executes no runner or guest, and authorizes no guest. A later exact v19 experimental successor
created one separately authorized fixed guest without changing v4's immutable no-guest evidence.
See the [execution checkpoint](FIRST_OWNED_GUEST_EXECUTION_CHECKPOINT.md) for the mechanism,
limitations, and raw-evidence archival blocker.

Accepted [ADR-0034](adr/0034-freeze-mjs-first-release-contract.md) puts the first-release
authenticated local IPC S1 fixture slice on the single-member `.mjs` plan-v0 path. M1 source/
manifest fixtures precede S1/M2 registration/fetch fixtures. The retained
[S1 consistency stop](AUTHENTICATED_LOCAL_IPC_S1_CONSISTENCY_STOP.md) still records why a
conditional later TypeScript cutover may not reinterpret the 562-byte v0 binding record or treat
the 626-byte arithmetic as a layout.
The follow-on [passive S1 contract](AUTHENTICATED_LOCAL_IPC_S1_PASSIVE_CONTRACT.md) freezes the two
logical method records and envelopes, exact caps and refusal/copy/response-loss oracles, while
leaving native transport fields and peer authentication explicitly blocked.
Accepted [ADR-0044](adr/0044-select-private-xpc-internal-alpha-cli-adapter.md) and the
[passive internal-alpha product-adapter contract](INTERNAL_ALPHA_PRODUCT_ADAPTER_PASSIVE_CONTRACT.md)
select exactly one private-XPC `SubmitMainMJSV0` CLI-to-daemon adapter and freeze bounded aggregate
flow across submission and registration/fetch. The logical contract and in-process refusal oracles
are `PASSED`; no endpoint, signing, peer-authentication, protected state, consumer, or product
admission exists, and diagnostic HTTP remains read-only.
The [S3 native contract](AUTHENTICATED_LOCAL_IPC_S3_NATIVE_CONTRACT.md) preserves the original
three-method prerequisite, while the [C4 successor](AUTHENTICATED_LOCAL_IPC_C4_NATIVE_CONTRACT.md)
extends the current passive generated contract to `SubmitApprovalV0` and `RequestAttemptV0` with
exact caps, deadlines, refusal precedence, semantic replay, and response-loss evidence. Installed
IPC remains blocked. The independent CL4 audit is `PASSED` with historical disposition `AMEND` and
found no runtime authority bypass. PR #248 is the canonical predecessor; the focused follow-up now
closes the explicit 4,999/5,000/5,001-ms deadline and independent complete-verifier gaps, so the
exact passive/no-listener C4 evidence claim is `PASSED`.

The follow-on grammar/process decision is [Accepted ADR-0035](adr/0035-select-disposable-mjs-source-validator.md)
and its [implementation, conformance, and fault plan](MJS_SOURCE_VALIDATOR_IMPLEMENTATION_PLAN.md).
It selects a one-shot disposable Source Validator and exact Oxc candidate from retained parse-only
evidence. Its first [passive v0 contract slice](protocol/MJS_SOURCE_VALIDATOR_PASSIVE_CONTRACT.md)
fixes bytes and cross-language test oracles. The [bounded V1 artifact](https://github.com/Shrimpworks/capsule-experiments/blob/0944ffd8cfd01ec23e4ae99138b0931d56804077/experiments/completed-compiled-artifact-payloads/payloads/capsule-corp/artifacts/mjs-source-validator-v1/README.md)
retains exact Oxc bytes and supply-chain evidence but has only an identity-free linker ad-hoc
signature; it is not installation-signed, enrolled, wired, or confined. The
[V2 process-profile checkpoint](https://github.com/Shrimpworks/capsule-experiments/blob/0944ffd8cfd01ec23e4ae99138b0931d56804077/experiments/completed-compiled-artifact-payloads/payloads/capsule-corp/artifacts/mjs-source-validator-v2/README.md) retains fixed local
launch/fault mechanics and the exact macOS stop: unsupported `RLIMIT_AS`, ambient authority without
a sandbox, and supported App Sandbox child entitlements changing the fixed V1 bytes. V2 and the
parent product work are `BLOCKED`; v19/v27 provide scoped runtime no-loader experiment evidence,
but no admitted installed product boundary exists.
The [supported macOS replacement review](MJS_SOURCE_VALIDATOR_MACOS_PROFILE_REPLACEMENT.md) and
[Accepted ADR-0036](adr/0036-select-role-separated-source-validator-launchers.md) pass R0's
architecture scope. Direct inherited helpers are rejected. The selected replacement uses two
role-specific private App-Sandboxed launchers, accepts each private container only as residual
scratch with mandatory cleanup, and uses a later evidence-derived reactive footprint watermark
without a hard-peak or host-availability claim. The
[passive v1 boundary](protocol/MJS_SOURCE_VALIDATOR_PASSIVE_BOUNDARY_V1.md), unsigned construction,
and separately authorized signed/installed inactive-policy R3 composition are `PASSED` in their
exact scopes. Exact R4-v1 candidates are `NO_GO`; R4-v2 and later R5 consumers remain `BLOCKED`
post-alpha. No product validator service or consumer exists.

The proposed TypeScript approved-byte cutover is split between the
[atomic cutover plan](TYPESCRIPT_APPROVED_BYTE_CUTOVER_PLAN.md) and the selected, not-yet-
implemented [Source Preparer implementation, conformance, and fault plan](TYPESCRIPT_SOURCE_PREPARER_PLAN.md).
Proposed ADR-0032 assigns transformation and immutable original/emitted/object custody to a
separately enrolled planning component only if TypeScript is later selected; it does not activate
a transformer, endpoint, runtime, or execution path and is not a first-release dependency.

## Detailed authority and trust documents

- [Trust architecture](security/TRUST_ARCHITECTURE.md)
- [Installation trust](security/INSTALLATION_TRUST.md)
- [Runtime integrity](security/RUNTIME_INTEGRITY.md)
- [Component compromise matrix](security/COMPONENT_COMPROMISE_MATRIX.md)
- [Control evidence matrix](security/CONTROL_EVIDENCE_MATRIX.md)
- [Execution Supervisor](EXECUTION_SUPERVISOR.md)
- [Trust repositories](TRUST_REPOSITORIES.md)
- [Update and recovery](UPDATE_AND_RECOVERY.md)
- [macOS installation and distribution plan](MACOS_INSTALLATION_AND_DISTRIBUTION_PLAN.md)
- [macOS I2A protected-root bootstrap decision](MACOS_INSTALLATION_I2A_PROTECTED_ROOT_BOOTSTRAP_DECISION.md)
- [macOS I2B3 signing preflight and stale-profile blocker](MACOS_INSTALLATION_I2B3_SIGNING_PREFLIGHT_AND_STALE_PROFILE_BLOCKER.md)
- [Apple certificates, credentials, identifiers, entitlements, and Capsule keys](APPLE_CERTIFICATES_CREDENTIALS_AND_KEYS.md)
- [Protocol object model](protocol/OBJECT_MODEL.md)

The top-level JSON Schemas and current mixed `Job` TypeScript types remain canonical for the
buildable scaffold and tests, but they are explicitly **pre-freeze**. Passive Phase 2A proposal and
internal-object candidates are verified separately and are not activated target contracts. The
blocking evidence and contract decisions determine honest semantics before a coordinated
schema/type/example/API replacement. See [Schema status](../schemas/README.md).

## Engineering and security-coding references

- [Secure coding standards](security/SECURE_CODING_STANDARDS.md) — cross-language engineering
  practice (closed-world validation, bounded parsing, no ambient authority, provenance over shape,
  dependency supply chain) that every language in this repository follows; a companion to
  `AGENTS.md` and the [threat model](security/THREAT_MODEL.md), not a replacement.
- [Go engineering standards](GO_ENGINEERING_STANDARDS.md) — naming, structure, error handling,
  testing, and lint hygiene for Go code in this repository.
- [JavaScript/TypeScript engineering standards](JAVASCRIPT_TYPESCRIPT_ENGINEERING_STANDARDS.md) —
  the same bar for `packages/*` and `scripts/*`, including the provenance/immutability pattern used
  throughout the protocol package.
- [Rust engineering standards](RUST_ENGINEERING_STANDARDS.md) — the bar for the Rust Source
  Validator artifacts under `artifacts/mjs-source-validator-*`.
- [Swift engineering standards](SWIFT_ENGINEERING_STANDARDS.md) — native draft boundaries,
  SwiftUI design review, owner click-checks and testing for the app, CLI and shared core.
- [Capsule domain primer](CAPSULE_DOMAIN_PRIMER.md) — fast-orientation vocabulary and Go package
  map for a contributor about to write or review Go code here.

Development setup is documented in [Development](DEVELOPMENT.md). The sequenced fresh-machine
setup, Apple identity/credential checklist, and machine-loss recovery drill are in
[Development machine setup and recovery](DEV_MACHINE_SETUP_AND_RECOVERY.md). GitHub configuration
and public release checks are documented in [Repository setup](REPOSITORY_SETUP.md).
The [passive typed guest transport v1](protocol/TYPED_GUEST_TRANSPORT_V1.md) freezes C5a's exact
source/input/completion frames, canonical JSON, ordered refusals, endpoint/state rules, and
completion-last projection with independent Go/Node fixtures. It activates no endpoint or guest;
controlled C5b execution and admission remain blocked.
