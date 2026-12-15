# C5b19 Gate 1 revision — protected publication and handoff

December 14, 2026. Capsule maintainer owns this prospective decision.
Round one was **BLOCKED**. The [custodian supplement](C5B19_GATE1_CUSTODIAN.md)
**PASSED** prospective Gate 1 and supersedes conflicting requirements here.
[Gate 2](C5B19_GATE2_SUCCESSOR.md) **PASSED** for specification only.
[Gate 3 v2](C5B19_GATE3_V2_HANDOFF.md) covers offline work. Platform evidence, Gate 4
admission and execution remain **BLOCKED**.

## Independent decision — BLOCKED

Review instance 1 of 3. Fresh GPT-6.3 Astra High returned **BLOCKED**
on [d769adb](https://github.com/Shrimpworks/capsule-corp/commit/d769adbb23befdf9b505ca790acfcf02d1e7d641).
Accept both findings. Sections 2 and 3 below describe the reviewed
candidate. The proposed inherited authority split and spent-entry scheme
are insufficient. Do not implement them as an accepted mechanism.

**Handoff and runtime.** The reviewer found no further Gate 1 issue in
the isolated corrections or conditional runtime argument. The lock-file
binding, full descriptor transfer and unconditional reap still require
integration and negative tests in a future successor. No installed
identity, actual writer exclusion or lifetime waiter guarantee was proved.

**Role isolation.** [ADR-0036](adr/0036-select-role-separated-source-validator-launchers.md)
and the [supported platform comparison](MJS_SOURCE_VALIDATOR_MACOS_PROFILE_REPLACEMENT.md#supported-mechanism-comparison)
document that direct inheritance retains static sandbox rights and the
private container is writable. The fixture can inherit the very authority
it must lack. Closing descriptors cannot revoke the ability to reopen
files. Replacing the harness with the verifier also needs a distinct
rights-reduction mechanism. A new signing epoch addresses stale identity,
not current-role separation. The parser precedent does not authorize an
XPC service here or prove every alternative impossible.

**Grant freshness.** [ADR-0012](adr/0012-installation-trust-domain-and-epochs.md)
requires an independent checkpoint to detect coherent rollback.
I reproduced the distinction in the [sequential model](https://github.com/Shrimpworks/capsule-experiments/blob/f429d39d393d997b9e510c5c7eb8c993127c39f0/experiments/typed-guest-transport-c5b19-gate1-feasibility/model.py).
Reserve Facts() against a fresh Ledger(), then present the same facts
again. The second call refuses. Restoring a copy of the pre-reservation
ledger and presenting identical facts succeeds. The earlier restart test
explicitly preserved the spent bit. Atomic local creation and file sync
cannot distinguish these histories on their own.

### Maintainer decision needed

Approve or decline a **design-only** change to the experiment boundary.
Evaluate a separately sandboxed local custodian for grant consumption and
protected evidence handoff outside the lifecycle tree. Its scope would
exclude child creation, signal, wait, storage settlement, start and stop.
It must not become an online dependency during custody. Compare against
any supported same-tree mechanism that can reduce effective filesystem
rights at both transitions. A component with the same rollback domain
would still fail the second requirement.

Require an independent owner-controlled checkpoint outside the restorable
experiment state. The proposed sequence for evaluation is a fresh launch
challenge bound to the exact tuple and authenticated instance, independent
durable consumption before a single matching response, and refusal after
lost or ambiguous responses, replay, recovery or checkpoint unavailability.
No response may be reusable by a restored or competing instance. Name
the real checkpoint, authentication and non-replay primitive before any
acceptance. A local spent bit, static signed file or human confirmation
by itself is insufficient.

This changes the current no-service assumption and needs a separate
authority decision and ADR before adoption. Review cost includes a new
trust boundary, crash handling and proof of no dependency on the stop
path. Keeping the existing scope preserves the offline evidence but leaves
native admission blocked. No further review of the unchanged design is
scheduled. Two review rounds remain under the current limit. No service,
witness, signing operation, additional privilege or live test is approved.

## Reviewed proposal and scope

Select option 2 for the benign experiment design. Keep one unprivileged
native-fronted Go Supervisor, one storage thread and the existing
harness → Supervisor → inert fixture tree. Only after reaping its direct
child can the harness replace itself with the verifier. No daemon,
installed service, runtime provisioner, extra child, new lifecycle owner,
guest or product change. No live host is authorized.

This amends the [Gate 1 mechanism](C5B19_GATE1_MECHANISM_DECISION.md)
only for deployment, evidence custody, runtime and limits. Keep its
control graph, transport, one pending tuple, one signal attempt per
authorized parent, fixed bounds and failure oracles. Preserve
[ADR-0047](adr/0047-prepare-teardown-obligation-before-launch.md),
[ADR-0029](adr/0029-select-authenticated-local-ipc-topology.md),
the [same-user adversary](security/THREAT_MODEL.md#same-user-attacker-tiers)
and all Gate 4A configuration restrictions. The old Gate 2 single
working directory and owner creation rules apply only to historical
bytes. A successor needs a new exact packet. Its authority cannot be
inferred from this document.

Gate 1 asks whether the proposed control graph has a defined owner,
sequence, failure rule and falsifiable proof obligation at every boundary.
[The original review criteria](C5B19_BENIGN_TEARDOWN_EXPERIMENT_PLAN.md#ordered-gates-and-acceptance)
separate prospective review from proof of the final linked build.
A design pass cannot establish that a suitable host exists.

## 1. Correct the evidence handoff

[Original failures](C5B19_GATE1_FEASIBILITY.md) and
[isolated corrections](https://github.com/Shrimpworks/capsule-experiments/blob/9a767eaaf261779ec17ac20d364dd1c412f48154/experiments/typed-guest-transport-c5b19-gate1-feasibility/corrected_handoff.py)
are separately reproducible. The original 20 files remain unchanged.

1. After exclusive reservation, the harness creates the single attempt
   directory under the bound evidence parent. It creates control, worker,
   harness, inventory and an empty owner entry with exclusive no-follow
   creation. Retain the original owner **read-only** descriptor, marked
   close-on-exec, as a device/inode anchor through retirement. Record its
   identity in the protected inventory before transfer. No harness lock.
   The worker alone opens that existing regular file without creation,
   verifies the same identity and metadata against the bound inventory
   and obtains the nonblocking exclusive lock before any preparation.
   No replacement or second owner. Hold through Supervisor exit.
   Bind this change in supplemental evidence, outside the wire and
   395-byte record. No owner handle enters the fixture.
2. After successful Supervisor creation, retain its positive identity and
   original watchdog anchor. Close the original pipe reader, four temporary
   copies and both original lane writers, each exactly once. The harness
   retains its own logs, cancellation writer, directory and read-only
   identity anchors only. Never retry an ambiguous close by number. Latch
   any failure, still service supervision and the original containment and
   reap path, and forbid successful retirement. Failure before successful
   creation gives no PID authority. A late or failed transfer never resets
   any clock. Gate 4 must bound this work and exclude a last-writer flush
   delaying watchdog service.
3. Require clean authoritative reap, worker shutdown, all writing handles
   and mappings gone, successful sidecar finalization, no candidate,
   unchanged parent and directory, and a vacant snapshot name. Check the
   anchored owner against its directory entry before and after exclusive
   rename. Keep the same directory. Snapshot contains exactly control,
   worker, harness, inventory, origin, custody, observed, supervision,
   record, record.digest and owner. Require the original empty, single-link
   regular owner, approved UID and 0600 mode. An entry is never proof of
   locking, durability or shutdown. Verify every other existing evidence
   condition unchanged.
4. Use the bound evidence parent as working directory for the verifier.
   Pass the original read-only directory as stdin and null outputs by
   exact replacement with close-by-default. No anchor or other descriptor
   leaks. The verifier compares the named snapshot to stdin, then uses
   the anchored directory and bound inventory to recheck owner identity.
   Require continuous exclusion of modification and reopening through
   the last read. Refuse any ambiguity, failed replacement, changed
   identity or interruption. Preserve the actual directory under whichever
   name exists. Never retry, roll back consumption, delete uncertain
   evidence or treat a manual failure report as success.

The corrected fake-close driver passed all 128 failure masks times two
reap outcomes. The extracted inventory test accepted eleven entries and
rejected owner identity, type, mode, length, link and inventory faults.
It also accepts a restored original. Continuous exclusion is thus an
independent requirement. Neither driver exercises a native lifecycle.

## 2. Protected deployment and one-use state

**Publication.** Use trusted administrator prepublication of a fresh,
versioned, read-only release outside the executor's writable namespace.
Include the wrapper, interpreter binding and four matching images. Protect
every ancestor, mount, update path and loader input. No executor or peer
may write, rename, relink, remount or retain writable mappings. Stage
from fresh verified bytes, prohibit updates until final disposition and
never follow caller paths, symlinks, search paths or environment overrides.
Use fixed absolute installed image identities for every replacement and
spawn, independent of the evidence working directory. Require enforced
code identity, pinned signatures, hardened runtime without debug access,
library validation and trusted launch context from before first load.
An empty environment checked in main and post-load hashes are additional
guards only. Direct or alternative entry must not consume authority or
create a lifecycle target.

**Writable state.** Candidate mechanism is a fresh versioned, signed App
Sandbox identity for the harness, its platform private container and
constrained inherited access for the fixed signed child roles. This is
a proposed experiment profile, not the product installation. No shared
bootstrap group, guessed container paths, stable legacy identity or
foreign-container permission. Keep configuration and attempt roots
separate. A role receives only the fixed access needed for its phase.
The Supervisor receives the original directory, lane writers and cancel
reader by the existing descriptor allowlist. Authenticate those handles
against the protected reservation and active attempt before preparation.
The fixture gets only null stdio and the start gate, with no effective
evidence access. Require a verifier incapable of mutating evidence even
by reopening names. Inheriting the full writable container in either
role fails. If the platform cannot narrow inherited rights, stop and
reopen the mechanism. Do not add a helper or relax the peer model.

**Grant.** A separate explicit owner decision must authenticate the
complete Gate 4A tuple, including release and evidence root identities,
configuration, host and runtime, exact case, budget, bounds and cleanup.
Bind the approved launch to the intended owner session. The grant is
prepublished outside executor write authority. It cannot be minted by
a local digest or copied into a fresh epoch. The single trusted harness
reserves that grant by exclusive creation of a permanent spent entry
keyed by grant identity in the protected epoch, separate from the attempt
and snapshot. Persist the entry and parent before any child creation.
No path clears, restores or migrates the entry. Concurrent losers refuse.
An absent or recreated epoch, uncertain durability, lost reservation,
restart after uncertainty or stale grant requires independent owner
reconciliation and a new grant. Never infer freshness from absence alone.
The protected, pre-enrolled epoch must distinguish its original unused
state from rollback. If that cannot be established, refuse. Only the
successful reserving invocation may transfer the exact attempt handles.
No reuse on crash, refusal or manual cleanup.

**Proof boundary.** The [stale-profile result](MACOS_INSTALLATION_I2B3_SIGNING_PREFLIGHT_AND_STALE_PROFILE_BLOCKER.md)
rules out the stable container. [ADR-0045](adr/0045-select-versioned-supervisor-authority-epochs.md)
is proposed, with no installed denial proof. A new identifier alone
establishes none of these rights. Require retained tests for stale and
same-user writers, retained handles, substitution, role relaunch, cross-role
access, concurrent reservation, interrupted persistence, rollback,
configuration mismatch and pre-main substitution. Model checks for
nine preconditions and sixteen handoff changes assume atomicity and
external observations. They cannot discharge those tests.

## 3. Runtime trust and child custody

Trust the pinned OS for its specified kernel, signing, isolation, clock,
descriptor and child-status contracts within the existing threat model.
Do not trust arbitrary code in either parent to preserve custody merely
because it is signed or shipped by Apple. Runtime, framework and archive
code that can affect waiting, disposition or limits is in the audit.
No exemption for the shared cache. No broad new platform trust assumption.

- Harness owns only its Supervisor from creation through exact reap.
  Supervisor owns only its fixture for that interval. The sole worker is
  in-process with no wait, signal, launch or start authority. Clock and
  cancel ingress, setup expiry, wall service, late publication and fault
  paths converge on the [existing control graph](C5B19_GATE1_MECHANISM_DECISION.md#frozen-prospective-control-graph).
  No handoff, evidence I/O, lock or worker join enters the Supervisor
  stop path. The verifier starts after harness custody ends.
- Require positive successful creation, retained unreaped status, sole
  matching waiter, default SIGCHLD without automatic reap and no competing
  writer throughout each interval. Recheck immediately at existing decision
  points. Queries can invalidate the premise but cannot prove continuity.
  Preserve the original one-attempt latch and positive-PID probe rules.
  A matching authoritative reap ends custody. Changed or unknown premises,
  unexpected status or competing reaping deny a signal and any absence
  claim. Preserve independent containment and uncertainty. Never adopt
  the other parent's PID or use a second signal path.
- The [pinned inventory](https://github.com/Shrimpworks/capsule-experiments/blob/f429d39d393d997b9e510c5c7eb8c993127c39f0/experiments/typed-guest-transport-c5b19-gate1-feasibility/inventory.txt)
  and [Go and native review](C5B19_GATE4_CLOCK_CUSTODY.md) show one direct
  waitpid site per parent, default-preserving Go archive initialization
  and a runtime self-signal path. No competing source path was found.
  Each parent's strong dependency graph has 164 names. Both reach
  Foundation. Four weak targets remain unresolved. No inference from
  an import alone, its absence or a sample of successful runs.
- Gate 4 must reconcile source, generated units, actual images, loaded
  dependencies, weak targets, initializers, lazy loads, threads, callbacks,
  signal registration and direct and indirect calls against the host
  profile. For each possible wait, automatic reap, disposition or limit
  change, prove it unreachable during custody, prove disjoint effect
  under a specific platform contract, or reject. Trace registrations
  before creation whose callbacks can run later. Start at libSystem
  initialization for both parents. Stop at the first unexplained edge.
  Repeat after any affected change. Consider option 3 only for an
  identified non-excludable dependency. No current runtime is admitted.
- The trusted launch profile must already supply equal, finite, explicitly
  approved soft and hard descriptor limits within 65536. Check before
  runtime initialization, before each spawn and at role entry. Verify
  table size separately and budget actual headroom including four
  simultaneous duplicates numbered at least ten and the owner anchor.
  Refuse drift, unsupported observation or insufficient room. No clamping
  or adjustments. Equality avoids the pinned Go initialization branch
  that can raise the soft limit. Retain 65536, 65537, unequal, changed
  and unknown cases from the [limit study](C5B19_GATE1_FEASIBILITY.md).

## Acceptance dependencies

Gate 2 must freeze a supported mechanism for each role and handoff,
protected path and identity bindings, grant provenance and durable
consumption, exact files and descriptor budgets, platform contracts,
policy checklist and refusal matrix. Map each assumption to an available
enforcement primitive before implementation. Unsupported isolation,
one-use state or runtime proof blocks advancement. Require separate
owner approval and a new ADR before any new authority, privileged
component or Supervisor responsibility. Reopen Gate 1 for material
changes. Preserve all prior clocks, negative cases, mutants and separate
configuration gates. Require successor verification and exact Gate 4
evidence before requesting any live permission.
