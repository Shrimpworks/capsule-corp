# Core MVP decision brief

17 December 2026 · Research **PASSED** for a documentary comparison at
[644340b8142b5f3774913f569ca01c8deb09a4da](https://github.com/Shrimpworks/capsule-corp/tree/644340b8142b5f3774913f569ca01c8deb09a4da).
Owner-only alpha **IN_PROGRESS — TRENDING_GOOD**. Live admission **BLOCKED**.

**Choose one execution installation, qualify it with launch disconnected,
then add one fresh guest per approved attempt.** Put the next engineering
effort into the daemon-to-Supervisor handoff. Keep the CLI thin and build
only the native review and inspection needed for trust. The first useful
installed milestone is an owner reviewing a real registration. The MVP
ends only when the owner can inspect a result from the approved bytes.

The [current plan](CURRENT_WORK_PLAN.md#parallel-security-work) returns
deployment to the owner because two independent proofs are missing. We
cannot yet show that prohibited state stayed absent during installation
testing or that the intended process alone could acquire launch authority.
Shortening the UI path solves neither. This proposal changes no ADR, grants
no permission and leaves protected controls unavailable.

**19 December follow-up —** The [deployment redesign study](DEPLOYMENT_REDESIGN_STUDY.md)
found no new basis for either proof. Stop native work under decision 1.
The replacement profile and exit test remain Proposed. Live admission is **BLOCKED**.

[Containment item 2](adr/0054-propose-runner-prelude.md) checks a single-use runner challenge offline. Exclusive pipe custody and live admission remain **BLOCKED**.

The [single-Mac residual-risk assessment](RESIDUAL_RISK_PROOFS_A_B.md) asks what a transient key or a second genuine launch could authorize. Its development-mode claim is Proposed. Live admission remains **BLOCKED**.

[Runner startup hardening](RUNNER_STARTUP_CONTRACT.md) covers offline B1 structural checks only. Live runner and admission remain **BLOCKED**.

## Owner choices

**Owner decision (2026-12-17)** — The owner accepted all five recommendations below. ADRs remain unchanged. This decision grants no permission.

1. **Keep the one-Mac deployment, commission a different deployment design,
   or wait?** Keep it for one bounded paper review of any new evidence.
   If neither proof has a new basis, stop native work and commission a
   deployment redesign. Do not repeat the same inventory.
2. **Keep E1 continuous observation or review a prevention proof?** Keep
   observation. Consider a contract change only with complete writer and
   route coverage and independent review.
3. **Which origin path should get a design review first, OS exclusion or
   independently rooted parent?** Prefer OS exclusion if a concrete
   guarantee appears. Otherwise require a parent design that establishes
   its own origin without moving the same question up one process.
4. **Accept review of input by digest and length with values unavailable?**
   Yes for disposable examples. If values must be visible, decide a new
   Broker readback and disclosure contract before proceeding.
5. **Target ADR-0040 directly or fund a separate fixed-fixture development
   demo?** Target ADR-0040. Skip the demo and second simulation install.
   Keep deeper app work and fork changes deferred.

These are sequencing and scope decisions. Each signing, installation,
experiment and acceptance decision remains separate.

## Follow one job

The [dashboard](STATUS_LANGUAGE.md#current-workstream-dashboard) and
[readiness map](ALPHA_VERTICAL_FLOW_READINESS.md#what-exists-and-what-is-missing)
bound the evidence. A pass in the middle column applies only to that row's
named mechanism. The last column lists what its implementing team still owes.

| Owner journey | PASSED within scope | BLOCKED for real use |
| --- | --- | --- |
| Agent proposes | [M11](CURRENT_WORK_PLAN.md#m11-product-delivery) local CLI/app drafts and 22 parity cases. [ADR-0044](adr/0044-select-private-xpc-internal-alpha-cli-adapter.md) passive submission contract. | IPC team needs signed CLI enrollment, native peer proof and a daemon listener. A draft has no registration. |
| Daemon resolves | Passive `decodeJobProposal`, `resolveJobProposal`, `constructExecutionPlan` validate and commit exact bytes and limits. | Core needs installed policy, trusted role bindings and admitted profile identities. The agent cannot supply them. |
| Supervisor registers | Fixed-store `Facade.RegisterPlanV0` and `GetRegisteredPlanV0` retain and read plan, roles, manifest and source. [M7's M6 review](MILESTONE_7_DESIGN.md#1-adr-0050-adoption-review) covers separate offline input custody. | State team needs protected single-writer storage and a reviewed generation format implementing [ADR-0050](adr/0050-retain-canonical-inline-input.md). V0 readback alone cannot recover input bytes. |
| Owner reviews and approves | [ADR-0043](adr/0043-freeze-broker-rendering-and-approval-verification.md) passive independent projection and strict public-key COSE verifier with a known answer. | Broker needs authenticated fetch, trusted native display, fresh presence, installed key authorization and same-byte signing. Preview is ineligible. |
| Supervisor consumes and starts | [M8](MILESTONE_8_INTEGRATION.md#offline-integration-evidence) links a single registration to atomic consume/create and synthetic replay. FakeBackend exercises lifecycle ordering. | Supervisor needs protected time, durable attempt ownership, a sealed adapter, stable process identity and recovery after loss. |
| Guest runs | [C5a](TYPED_GUEST_TRANSPORT_RESEARCH.md) passive typed source/input/completion vectors. [v19 and v27](FIRST_OWNED_GUEST_EXECUTION_CHECKPOINT.md) separately exercised fixed guest proof and fixed denials. | Runtime team needs the admitted composition and live endpoints. Console proof cannot qualify typed transport. The raw v10–v27 archive is unavailable. |
| Owner inspects | Fixed-file FakeBackend completion-last transaction and M8 synthetic owner inspection. [M9](MILESTONE_9_PREPARATION.md) tests separation and recovery with synthetic facts. | Evidence team needs trusted launcher integrity, independent absence, durable installed commit, authenticated content retrieval and signed evidence. No synthetic result qualifies. |

## What could change the decision?

Effort below is relative engineering scope. A bounded contract review is
small, a cross-process integration is substantial and a new authority or
platform model is high risk with unknown feasibility. Waiting costs little
engineering time and preserves all claims, but has no delivery date. It
leaves the owner with drafts even if one proof arrives alone.

### A. Can installation trust be established?

**Installation reviewer — BLOCKED.** [E1-15](E1_OBSERVATION_FEASIBILITY.md)
needs both final inventory and absence throughout the interval. A key
created and removed between snapshots disappears from the evidence.
Keychain operations are excluded. Joining a protected group changes the
experiment. Process and file events cannot establish key absence.

- Start with keys. Require an independent source permitted under the
  exact authority, then cover all [seven classes](E1_OFFLINE_HANDOFF.md#inventory-feasibility-decision)
  with scoped identities, baseline, sequence and time bounds, detectable
  gaps, cleanup and final readback. Unknown coverage stops work. A new
  observer may require separate privileged design and approval. High risk.
- A prevention argument must exclude every writer and route throughout,
  account for prior state and preserve final inventory. High proof burden,
  changed evidence contract, no current credit. A cheaper container-only
  diagnostic can eliminate an identity candidate but earns no positive E1
  credit. Skip it unless rejection would change the decision.
- Only after feasibility reconcile the native revision, signed trees and
  entitlement digest under separate signing authority. Submit an exact
  [manifest proposal](E1_AUTHORIZATION_PROPOSAL.md) for a distinct grant.
  Exclude E1-13. Require working self-controls, classified legacy/current cross-denials,
  complete coverage and independent C3b acceptance. E1 alone cannot
  establish installed trust.

### B. Who can acquire launch authority first?

**Lifecycle reviewer — BLOCKED.** Matching signed code can start twice.
[ADR-0049](adr/0049-park-c5b19-native-candidate.md) parks C5b19 and keeps
4B/4C closed. [Gate 4R](C5B19_GATE4R.md#r3-four-alternatives-under-the-same-criteria)
requires exclusivity before even service lookup.

- OS-enforced exclusion of alternate jobs and duplicate starts in every
  relevant domain for the whole lifetime preserves the topology. Small
  review if documented, unknown platform feasibility.
- An independently rooted parent must bind the child before rights pass.
  Account for inherited rights, duplicate creation, process budget, parent
  death, cancellation and uncertain teardown. High design cost. Reopen
  affected ADRs and custody gates before adding any privileged role.
- Neither proof exists here. Changing transport, tolerating duplicates or
  moving admission into the Supervisor leaves origin unresolved. A different
  deployment must specify its trust root, observer and lifecycle guarantees
  anew. It defers macOS admission and inherits no installed pass.

Either proof only reopens feasibility. Requalify both peers' custody,
affected Gates 1–2 and Gate 3 replay, ordinary operation before fault
cases, loss, independent teardown and reconciliation under separate grants.

### C. Which scope buys a useful result?

- **Recommended owner-only alpha.** [ADR-0040](adr/0040-freeze-owner-only-internal-alpha-posture.md)
  already removes distribution, host AST admission and production restore.
  Substantial engineering remains. Preserve hostile-source containment and
  a compromised daemon as a threat. Make no continuity, rollback recovery,
  hostile same-UID host-process or public-release claim.
- **Owner-only development demo, separate owner decision.** If the question
  is guest plumbing alone, allow only one sealed public benign source,
  input and expected result in a separately authorized disposable fixture.
  No agent bytes, personal data, product keys, installed approval or reusable
  receipt. Preserve guest isolation and applicable lifecycle gates. This
  saves client integration but still needs qualified launch and teardown.
  It cannot demonstrate agent submission, protected consent or hostile-job
  safety. An arbitrary-source development switch would remove those
  protections and is outside this option.
- **Review first.** Qualify the intended identities without launch after A
  while B remains open. This advances real registration at moderate
  incremental cost. Requalify changed bytes and never carry a grant forward.
  A separate installed simulator adds distinct principals, keys, audiences
  and storage under Proposed [ADR-0051](adr/0051-separate-installed-simulation-authority.md)
  and still cannot execute. Keep M8 for rehearsal.

## Smallest delivery sequence

Follow [M10's gates](MILESTONE_10_DELIVERY.md#delivery-order-and-exit-tests).
The following is proposed engineering order within them. No step authorizes
a run.

1. **Now, offline only.** Specify the daemon registration handoff with one
   exact proposal and independent expected bytes across TypeScript and Go.
   Review [M7's distinct registration method](MILESTONE_7_DESIGN.md#4-transport-and-approval-compatibility)
   adding only canonical input. Keep V0 at 328,337 bytes. The proposed
   590,481-byte maximum fits four requests under the 2,626,696-byte
   aggregate cap, never eight. Reconcile ADR-0044's V0-only handoff before
   adoption. Use M8 as the custody oracle. Require independent decoders
   to agree on field authority, exact cap, cap-plus-one, mixed saturation,
   cancellation, same-length swaps, missing roles and lost replies.
   Reject V0 downgrade. Require zero new authority on
   refusal. Stop at unresolved format decisions. Defer product extraction
   until bindings freeze. This is smaller than another simulator.
2. **After A, establish the state owner.** Review the [C3c prerequisites](C3C_SUPERVISOR_STATE_OWNER_DECISION.md) first.
   At C3c decide Proposed
   [ADR-0038](adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
   and [ADR-0045](adr/0045-select-versioned-supervisor-authority-epochs.md)
   together. Keep one-shot Coordinator authorization and Supervisor-only
   creation. Freeze versioned identities, descriptor, bootstrap, engine,
   key, epoch and limit vectors per [M7](MILESTONE_7_DESIGN.md). Qualify
   protected local APFS state, exclusive lock, trusted time and recovery.
   Ordinary open never bootstraps missing state. Prefer the conditional
   fixed store over a new production engine only if measured bounds fit.
   Reserve completion growth and enforce [all five stops](MILESTONE_9_PREPARATION.md#3-minimum-installation-and-persistence-contract)
   at 128 cumulative attempts, 8 MiB active store, 16 segments, startup
   verification over 2 s or durable commit p95 over 250 ms. Fence new work,
   preserve verified cleanup and replay. Loss or corruption retires the
   identity. If capacity fails, revisit storage before admission.
3. **Register and approve with launch disconnected.** Separately qualify
   [native IPC and disposable signing](INSTALLATION_TRUST_READINESS.md#4-separate-later-evidence-gates)
   before seeking installed no-guest approval. Use [ADR-0029](adr/0029-select-authenticated-local-ipc-topology.md)
   and only the signed CLI's private-XPC `SubmitMainMJSV0`. Authenticate
   message peer, session, role, purpose, installation and epoch before body
   copy. Keep HTTP read-only. Resolve exact limits or refuse. Atomically
   store the plan, bindings, manifest, source and canonical input. Return
   only a 16-byte locator to the CLI. The native Broker fetches independently,
   checks expiry and commitments, shows escaped source, input digest and
   length with values unavailable, profile, capabilities and limits. Require fresh
   `LAContext` and Secure Enclave use, cancel on focus loss, refuse software
   fallback. No daemon key access. Replacing IPC would reopen peer and
   method review without solving A or B.
4. **After B and the preceding gates, qualify execution.** Keep fork
   updates deferred per [#453](https://github.com/Shrimpworks/capsule-corp/pull/453)
   at [57c31c959c2ad75b5412a46a4223718fd1ea7cbe](https://github.com/Shrimpworks/capsule-corp/blob/57c31c959c2ad75b5412a46a4223718fd1ea7cbe/docs/GOVERNED_FORK_DRIFT_EVALUATION.md).
   Revisit drift when runtime or guest work reopens or a reachable advisory
   appears. Verify promotion controls before consuming a promoted head.
   Reconcile [ADR-0041](adr/0041-freeze-passive-fixed-owned-guest-successor.md)
   against exact governed runtime, runner, kernel carrier, init, launcher,
   root, devices, ports, limits and profile digest. Require separately
   authorized fixed benign evidence before product connection. A new
   backend costs a full composition and lifecycle review. Neither path
   may substitute host JavaScript execution.
5. **Join and inspect.** On the exact signed installation reverify the
   grant, atomically consume once and create one attempt. Execute only by
   Supervisor-issued registration ID. Select retained bytes internally by
   attempt ID. Only the Supervisor drives a sealed runner, records obligations
   before start and reconciles after loss. Bind typed output to launcher
   integrity, attempt, teardown and independent absence. Commit completion
   trailer last. Compose verified signed evidence and expose bounded JSON
   only to the authenticated owner. The daemon gets a fixed summary.
   Deferring this transaction saves integration effort but leaves inspection
   and retry safety unproved.

## Exit test for the real loop

On one named Apple-silicon Mac with exact Apple Development identities,
sandbox, hardened runtime, no debug exceptions and Hypervisor only on the
runner, admit one active attempt. Use a reviewed deterministic UTF-8
`main.mjs` and canonical inline JSON (each at most 262,144 bytes) with an
independently calculated bounded answer. Change the input in a separately
approved case and require the corresponding different answer.

- Trace exact commitments from CLI through registered review and fresh
  approval to one new disposable Linux/arm64 guest. Match result bytes,
  attempt and evidence after restart. Verify owner retrieval and deny
  full content to the agent. A registration retry may get a new locator.
  Lose the committed attempt reply and retry concurrently. Require the
  same attempt and exactly one launch.
- Require zero starts for wrong peers, replaced bytes, crossed approvals,
  cancellation, expiry before admission or exceeded limits. Refuse success
  for a missing trailer, corrupt result or uncertain absence. Fence ambiguous
  state and recover committed work without relaunch.
- Require independent acceptance of the full ADR-0040 denial, transport,
  root/device, resource, restoration, loss and replay corpus on those exact
  bytes. Include denial of ambient host access, module loading and string
  code generation. A successful example alone cannot close admission.

Keep packages, TypeScript jobs, host paths, network, generic mutation APIs,
guest reuse, multi-user operation, automatic updates, restore and public
distribution out. Preserve the [project goal](PROJECT.md), [role split](ARCHITECTURE.md),
[technical design](TECHNICAL_DESIGN.md) and [threat model](security/THREAT_MODEL.md).
No implementation, platform verification or new security evidence is claimed.
