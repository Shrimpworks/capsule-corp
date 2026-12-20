# What can a wrong launch or a transient key buy on one Mac?

19 December 2026 · Decision research **PASSED** · Owner-only alpha
**IN_PROGRESS — TRENDING_GOOD** · Proofs A and B, C3c, C6a, Gates 4B/4C
and live admission **BLOCKED**

[Proposed transport v2](adr/0054-propose-runner-prelude.md) models item 3 below for B1 and B2. Live custody remains **BLOCKED**.

**[inferred] Wait today. Conditional yes for a separate development-mode
alpha** if the owner can accept interrupted work and incomplete installation
history, and independent review can show that neither gap conveys authority.
A lost attempt is tolerable. A second execution, a false success, disclosure
through a runner or an unowned VM is not. Owner-only use reduces exposure,
but the attacker can already be running as the owner. A disclaimer cannot
make an uncontrolled path safe.

[source-read] The [brief](CORE_MVP_DECISION_BRIEF.md) and
[deployment study](DEPLOYMENT_REDESIGN_STUDY.md) remain in force. The
single-Mac decision commissions this assessment only. Continue offline
drafts. No new permission, experiment, ADR adoption or gate change follows.

## Evidence and assumptions

[source-read] Baseline [a7b1d30](https://github.com/Shrimpworks/capsule-corp/tree/a7b1d30a1d435f4e292b4146eff7fefab9fed73d).
The [service account](https://github.com/Shrimpworks/capsule-corp/blob/53b81818fc0d6427aa772061540aaaa8b0e4ea3a/docs/research/MACOS_SERVICE_ACCOUNT_LAUNCH_REVIEW.md),
[installation and execution](https://github.com/Shrimpworks/capsule-corp/blob/287d69878bdb7935b8201fedaf89c22896c8a9d6/docs/research/PRIOR_ART_INSTALL_INTEGRITY_AND_APPROVED_EXECUTION.md)
and [launch origin](https://github.com/Shrimpworks/capsule-corp/blob/21f25a118f4da46a6156f037d57c94f911b70d77/docs/research/PRIOR_ART_MACOS_LAUNCH_ORIGIN.md)
reviews bound the comparison. This is a reading of repository evidence,
including those review snapshots. No live tests or independent platform audit.

[documented] As summarized in the study, Keychain visibility depends on
access groups and code requirements constrain peer identity.
[inferred] Neither supplies a complete event history or selects one
invocation among identical peers. [unverified] Actual alternate entry,
usable inherited rights, message-bound identity and native timing on the
target remain open. Failure to find a guarantee establishes no exploit.

[source-read] Use the [threat model](security/THREAT_MODEL.md),
[architecture](ARCHITECTURE.md), [technical design](TECHNICAL_DESIGN.md)
and [project boundary](PROJECT.md). Assume intact OS enforcement, protected
administration, genuine trusted components and an attentive owner. Allow
hostile source, adversarial scheduling, crashes and a compromised proposer.
Distinguish the attacker's existing rights from additional access through
Capsule. The [ADR-0040](adr/0040-freeze-owner-only-internal-alpha-posture.md)
fixed-store exception already excludes a hostile same-UID host-process
claim. It supplies no exemption for launch, approval or guest containment.

## Control ledger

[source-read] Each row classifies the **specific mechanism**. PASSED means
designed and exercised offline only. Designed, unimplemented means the
required integrated control lacks an installed implementation in this
baseline. Absent means no credited control for that property. The right
column limits every use of the row below.

| Control | State | Evidence and boundary |
| --- | --- | --- |
| R · Exact registration and selection | PASSED offline | [M7](MILESTONE_7_DESIGN.md) and [M8](MILESTONE_8_INTEGRATION.md) exercise plan, roles, manifest, source and canonical input custody in fixtures. V0 alone lacks input. [0050](adr/0050-retain-canonical-inline-input.md) requires one transaction. [0053](adr/0053-propose-inline-input-registration.md) V1 remains Proposed. |
| X · Execute by registration ID only | PASSED offline | [0011](adr/0011-supervisor-registered-plans-and-one-use-attempts.md) and M8 select retained bytes. No replacement plan, source, input, limits, flags, images, paths or mounts. ID is a locator. Installed backend enforcement is outstanding. |
| B · Independent Broker re-fetch and fresh presence | Designed, unimplemented | [0043](adr/0043-freeze-broker-rendering-and-approval-verification.md) requires direct Supervisor readback, trusted rendering and same-byte signing with fresh presence, no software fallback. Review input digest and length only for disposable examples. |
| V · Projection and signature verification | PASSED offline | 0043 and M8 check typed projection and public COSE fixtures. The grant binds plan, registration, installation, epoch, Supervisor, purpose, audience, attempt nonce and expiry. No live signer, protected time or proof of human intent. |
| C · Atomic consume and attempt creation | PASSED offline | M8 exercises one registration and synthetic replay. One verified spend creates one AttemptID before effects. Loss burns approval. Installed durable serialization, single owner and crash recovery remain open. |
| I · Installed trust and role isolation | Designed, unimplemented | [0012](adr/0012-installation-trust-domain-and-epochs.md), [0029](adr/0029-select-authenticated-local-ipc-topology.md) and [0044](adr/0044-select-private-xpc-internal-alpha-cli-adapter.md) require current manifest, authorized keys, exact role peers and bounded private IPC. CLI proposes only. Daemon gets no approval, root or evidence key, content readback or reset. |
| G · Sealed runner and fresh isolated guest | Designed, unimplemented | [0041](adr/0041-freeze-passive-fixed-owned-guest-successor.md) freezes a passive fixed fixture. Supervisor alone creates and owns the sandboxed VMM. Exact descriptors, read-only root, closed devices and runtime without host APIs are required. No admitted hostile-source composition. |
| T · Cleanup prepared with spend | Designed, unimplemented | [0047](adr/0047-prepare-teardown-obligation-before-launch.md) requires durable obligation before spawn, actual custody and identity publication before start, independent stop and reap despite storage stalls. Unknown commit forbids spawn. Lost custody forbids blind signals. |
| F · Completion-last and attempt join | PASSED offline | M8 and [M9](MILESTONE_9_PREPARATION.md) use synthetic facts and owner inspection. A final trailer alone cannot establish execution or absence. |
| O · Signed terminal evidence and owner-only result | Designed, unimplemented | Supervisor must join exact attempt, lifecycle, teardown and independent absence before success. Broker authenticates owner retrieval. Daemon gets only bounded public summary. No live proof from FakeBackend. |
| H · Continuous prohibited-state history | Absent | [E1-15](E1_OBSERVATION_FEASIBILITY.md) requires independent baseline through cleanup, loss detection and final inventory. Keychain queries and observer group expansion are outside E1. |
| L · Exclusive invocation selection | Absent | [Gate 4R R2](C5B19_GATE4R.md) lacks selection before even lookup. A valid signature, UID, process token, lock winner or nonce returned to the first caller cannot select intent. |
| K · Independent coherent rollback detection | Absent | 0012 sequences epochs. A completely restored matching ledger and trust chain can agree internally. No restore activation under 0040. |

## Who gains what?

[inferred] These are conditional traces through the design, not observed
attacks. Letters refer to the ledger. Each row assumes the named attacker
alone first. Combine them wherever a boundary fails.

- **D** controls the agent or daemon, proposal bytes, timing, retries and its
  own UI. It can withhold replies or seek approval for harmful but accurately
  rendered source. It starts without Broker, Supervisor or installation keys.
- **B1** is same-user code starting a genuine signed launcher or runner by
  direct exec, second job, second session or relaunch, possibly first, with
  chosen arguments, environment and inherited descriptors. It need not patch
  code. Gate 4R concerns an experiment harness. Its missing selection proof
  is a warning for product design, not evidence that a product VMM accepts it.
- **B2** races two starts against one approval, including a lost reply,
  restart or second session. Distinguish two requests to one ledger from
  two runners downstream of a single successful spend.
- **A1** posits a writer with sufficient access or a misconfigured installer
  creating, using and deleting a prohibited key or credential between clean
  inventories. Ordinary same-user code is not assumed to have group access.
- **A2** presents a legacy binary, old group membership, root, grant, store
  or restored generation. Distinguish one stale component from coherent
  restoration of all local facts.

### Execution and approval

| Model | Unapproved bytes | Twice or different context | Forge or replay approval |
| --- | --- | --- | --- |
| D | R, B and X expose substitution and bar replacement. G must enforce the selected profile. | V and C bind one spend. Another registration needs new approval. | I withholds keys, B requires presence, V rejects mismatches. Prompt pressure remains. |
| B1 | X protects the API only. A runner that boots from ambient flags or FDs bypasses R entirely. G must refuse before VM entry. | L missing. Wrong first recipient may run exact bytes with changed streams or launch outside C. | Image identity gives no signing key under I and B. A forwarded live start right can misuse a valid grant without forging it. |
| B2 | R and X hold for both requests if both use the same trusted store. | C rejects second spend, but cannot stop two releases of one start message or independent owners. G and T need one exact child. | V alone accepts a valid duplicate signature. C must serialize even after crash. No automatic retry. |
| A1 | An unrelated key changes no selection. If trusted for enrollment it could substitute policy or a runner below R. | A surviving authorization could redirect context. C still limits one intact ledger. | I rejects unenrolled keys. Use of a real authorized signing capability could leave valid signatures after deletion. B helps only if presence remains enforced. |
| A2 | I rejects mixed peers. A coherent old profile can select obsolete bytes while R and X still match. | K missing. Restoring pre-spend state may repeat execution inside validity even with C. | V checks epoch and time, I checks purpose. Restored authorization and time can make an old grant appear current. |

### Data, host authority and outcome

| Model | Input or output disclosure | Host files, network or processes | Forged result or evidence | Delayed teardown and persistence |
| --- | --- | --- | --- | --- |
| D | Already knows submitted input. O denies private output. G limits channels. Public metadata still leaks timing or status. | X forbids mounts and flags. G denies host APIs. Existing daemon rights remain. | F and O reject daemon assertions. Its own display can lie. | Can flood or suppress delivery. T must operate independently. I bars repair, grant reset and durable enrollment. |
| B1 | Redirected console or result FD can copy data before O. | A usable file, socket or control endpoint can lend the runner authority outside G's inventory. No automatic guest access. | Substitute stream may imitate completion. F and O require trusted provenance as well as framing. | Held writers can stall drains. T cannot reap an unknown extra VM. A writable persistent target could survive guest disposal. |
| B2 | O denies a losing client. Shared channels could deliver one attempt's input to the other. | G limits each guest but two VMMs exceed the approved process and resource budget. | F rejects different IDs. Two producers bearing one ID require separate custody checks. | A loser can hold pipes or locks. T covers only its owned child. A stray runner can outlive the attempt. |
| A1 | No read from mere key existence. A usable content credential could impersonate retrieval if I and O rely on it alone. | A key grants only its accepted purpose. An enrolled malicious profile could defeat G. | Approval keys cannot sign evidence under I. A trusted evidence key or changed trust root could counterfeit O. | A surviving signed install record can outlast deletion and misdirect later T. Unrelated transient state only invalidates qualification. |
| A2 | Reused group access may read retained inputs or results outside O. | A stale writer may alter persistent state. An old runner may lack current G restrictions. | F and O reject mismatched attempts. K leaves an internally valid old success presentable as current. | Stale locks deny service. Restored records may hide live children. T forbids PID-only cleanup. Old grants or membership can persist. |

[inferred] **Where B1 crosses the boundary.** The 0041 host FDs 0–7,
guest launcher FDs 0–5 and runtime FDs 0–2 are different inventories.
A host socket does not appear in Linux merely because its number matches.
If preflight accepts an attacker pipe in an expected slot, the runner may
read substituted input, emit private output to its reader or block on a
full pipe. A writable FD permits writes only within effective rights. A
connected socket becomes egress if the runner writes to it or bridges it
to a console. A control endpoint becomes process authority only if a peer
honors commands. A retained duplicate can prevent EOF. Environment or
arguments can redirect configuration, helpers, logging or device selection
only where consumed, potentially before main. No assumption of arbitrary
library injection or sandbox escape is needed. Even without a guest bridge,
a genuine entitled VMM accepting ambient startup is itself a host effect.

[inferred] **Combined failure.** If A1 leaves an accepted enrollment or A2
revives an old owner, B1 may authenticate to the wrong Supervisor and B2
may obtain one spend in each ledger. All local signatures and final trailers
could verify. Short expiry narrows the window but cannot repair the root.

## Residual risk and minimum containment

[inferred] Likelihood describes opportunity given the stated foothold,
before the proposed additions. Impact is the worst credible incremental
effect. Unknown feasibility carries no safety credit. These are design
requirements for review, with no estimate of platform qualification cost.

| Residual | Likelihood and reason | Impact and reason | Low-complexity first step and remaining limit |
| --- | --- | --- | --- |
| D solicitation and starvation | High opportunity, proposer controls requests | Moderate for lost work, high for owner-approved disclosure | Bound queues and prompts, short grant lifetime on trusted time, refuse uncertain time. Owner still judges opaque input by digest and length. |
| B1 first arrival or ambient authority | Attempts plausible with local execution, consequential access unknown until startup is traced | Critical if a copy can enter VM, read protected data or command another process | Reject unexpected arguments and inherited rights, construct an empty or fixed environment and working directory, close all other FDs including stray stdio, verify type, direction, peer and non-aliasing of each retained handle. Audit pre-main behavior. Closing after first use is too late. |
| [B2 double release or stalled stop](#offline-containment-item-3) | Retries likely after lost replies, split ownership requires another fault | Moderate if approval burns, critical for an untracked second guest | One active attempt per installation, durable spend, one start latch per exact child, no reconnect or regrant. Keep capacity fenced until independent absence and settlement. |
| A1 invisible transient use | Unknown, needs a writer and a relevant trust path, endpoint checks cannot measure it | High for invalid test evidence, critical for surviving trusted signatures | Keep tests outside every trusted namespace and purpose. Import no test keys, records, services or decisions. Require independent fresh enrollment. A clean snapshot cannot authorize promotion. |
| A2 stale access or restoration | Plausible after reinstall or backup, full rollback requires broader control | Critical for replay, continuing access or stale success | Pin exact current identities and groups, verify before every attempt, reject restore and retire suspect identities. Local checks cannot exclude coherent rollback. |
| [Cross-attempt result substitution](#offline-containment-item-4) | Plausible on stale delivery, harder with distinct authenticated channels | High for disclosure or false success | Bind result digest, length, installation, epoch, registration, plan, AttemptID and terminal facts to authenticated owner readback. Reject stale or ambiguous channels even with a valid trailer. |

[inferred] **Required evidence before reconsideration** [unverified] on a real Mac.

1. Demonstrate that installation testing cannot supply any accepted authority
   to the development profile, including indirect service, group, key-use
   and persistent writer paths. Require working positive controls and
   classified legacy/current cross-denials. Unknown state stops admission.
   If a forbidden effect could harm the owner during testing itself, keep
   testing blocked even with separate enrollment. Do not run E1 under a
   narrower interpretation.
2. Account for every effect from process entry, including entitlements,
   initialization, lookup and inherited IPC. Refuse service outside a
   protected boot-loaded system job if independently enforceable for the
   service role. Keep the runner a Supervisor-created child. A job label,
   parent PID or first connection is insufficient. If a duplicate can
   exercise any protected right before refusal, wait.
3. Require independently authenticated Supervisor and child custody before
   delivering a fresh Supervisor challenge on a private, non-forwardable
   channel. Bind it to the consumed attempt, profile, child and session,
   distinct from the approval nonce. Consume once, never via argv, environment
   or public lookup. A challenge sent to the wrong first peer authenticates
   that peer's response only. If the issuer itself can be substituted or
   the channel copied, wait.
4. Require retained evidence covering wrong-first and simultaneous starts,
   changed streams, loss after spend, restart, stalled storage, forced stop,
   exact absence and stale result delivery. Require independent review of
   the composed profile, installed trust, owner-only retrieval and all
   unchanged 0040 gates. No use of simulation results as native evidence.

### Offline containment item 4

**PASSED** for the [passive model](../internal/execution/resultbindingpassive/model.go)
and [fixtures](../internal/execution/resultbindingpassive/model_test.go) only.
Live use **BLOCKED**. B1 can imitate a trailer. Neither framing nor a
digest establishes the writer or the audience.

Existing offline evidence **PASSED** in separate scopes.

- [M8 TestSingleAttempt](../internal/execution/registrationstate/single_attempt_test.go)
  joins registration, consumed attempt, lifecycle and recovery. Its
  inspector selects a synthetic audience.
- [Durable producer tests](../internal/execution/completioncomposer/durable_test.go)
  cover immutable replay and reopen. Preserve [ADR-0042](adr/0042-freeze-passive-durable-completion-transaction.md)
  v0 with its unresolved fake runner.
- [Teardown tests](../internal/execution/teardownpassive/model_test.go)
  cover exact custody, restart and absence before publication.
  [Transport tests](../internal/protocol/typedguesttransportpassive/contract_test.go)
  check frames. [Startup](https://github.com/Shrimpworks/capsule-corp/pull/470)
  assigns completion to FD 7. [Proposed ADR-0054](https://github.com/Shrimpworks/capsule-corp/pull/471)
  models a one-use challenge on 3/1. A match alone gives no completion authority.

The new fixture models one serialized slot per fresh consume. Independently
compare registration and lifecycle expectations with the verified prelude,
continuous exclusive authenticated completion stream through closure and
settled terminal evidence. Require the same scope throughout. Inject the
digest of the matched 196-byte CH02 challenge, including fresh randomness.
Keep raw challenge bytes out of the record. Clock, expiry, randomness and
custody checks remain upstream. Use the existing ADR-0046 decoder unchanged.

The private transcript ID is SHA-256 over ASCII `capsule.offline-result-binding/v1`,
one zero byte, then the following fixed fields in order. Numbers in
parentheses are octet counts. Integers are unsigned big-endian.

1. Installation (16), current epoch (32), Supervisor, registration and
   consumed AttemptID (16 each), plan, profile and published child record
   digests (32 each), lifecycle owner session (16), CH02 digest and
   ordered FD 7 endpoint pair identity (32 each).
2. Prepared obligation and independent absence record digests (32 each).
   Seven one-byte facts must each equal one. Require preparation before
   launch, identity publication before start, destruction, runner absence,
   descendant absence, cleanup settlement and certainty.
3. Matching terminal status (2), exact payload length (8) and SHA-256 (32).

Publish the immutable record and copied payload together with committed-last
only on confirmed settlement. Any failed or uncertain attempt burns the slot.
Only fixed status, AttemptID and transcript ID reach the daemon. The Broker
requires a current, exclusive authenticated owner channel, independent
current scope and protected transcript reference. Recheck the marker,
terminal facts, status, length and bytes before copying a successful result.
A restart loses current custody. Refuse stale delivery even with intact old
bytes. This does not change the fake store's exact replay semantics.

Run `go test -race ./internal/execution/resultbindingpassive`. The vector
uses the public succeeded frame, first-byte tags 1–5 for installation,
epoch, Supervisor, child and session, 6 for challenge randomness and 7–9
for pipe, obligation and absence. Remaining tagged bytes are zero.
This reuses the [fixed envelope approach](ECOSYSTEM_REUSE_AND_ADOPTION.md)
and Go standard library. No new dependency or product format. Recheck the
vectors and mutations or remove the fixture when transport changes.

Synthetic observations and protected references cannot demonstrate actual
peer authentication, trusted child publication, durable atomicity, signing,
rollback protection or installed absence. Whole-state rollback including
all independent expectations remains unresolved. Native evidence is
**[unverified] on a real Mac**.

## Offline containment item 3

**PASSED** for the offline passive single-flight and start-latch model.
**BLOCKED** for live use. [unverified] on a real Mac.

### Existing evidence

- [Approval tests](../internal/execution/registrationstate/approval_attempt_component_test.go)
  `TestApprovalAttemptConcurrentExactRequestsConverge` and
  `TestApprovalAttemptFaultAndProcessDeathMatrix` cover one atomic spend,
  replay and recovery. Multiple successful lookups can name the same attempt.
  [TestSingleAttempt](../internal/execution/registrationstate/single_attempt_test.go)
  joins a simulated start and recovered result for one grant.
- [Teardown tests](../internal/execution/teardownpassive/model_test.go)
  `TestConfirmedPreparationAllowsOneExactCurrentLifetimeCustody` and
  `TestMutationLateRunnerSuccessCannotReleaseStart` cover one child and
  cancellation despite delayed publication. ADR-0047 keeps teardown
  independent of completion.
- [Completion tests](../internal/execution/completioncomposer/durable_test.go)
  `TestEOFRunnerExitZeroAndUnresolvedTeardownNeverCommit` and
  `TestCrashEdgesResponseLossRestartAndStaleReplay` cover completion-last
  under the proposed ADR-0042 fake scope. They cannot identify a real runner.

### Single-flight contract

The [offline oracle](../internal/execution/registrationstate/single_flight.go)
assumes ADR-0040's one exclusive installation owner. Enable the passive
profile on its sole v0 fixed store before exposing any component, including
after reopen. Legacy queries can read a consumed ID. Legacy writers cannot
commit a new attempt in this mode. Existing unselected profiles are unchanged.

1. Serialize callers across approvals. Inside the existing consume/create
   transaction refuse any prior spend lacking settlement. Only a fresh
   append with confirmed durable return may advance. A lookup, lost commit
   response, ambiguous outcome or failed preparation gives no ticket.
   No reconnection, automatic retry, replacement child or regrant.
2. Require modeled confirmed teardown preparation before observing custody,
   then confirmed publication of one exact child. Supply independently pinned
   profile, runner and Supervisor digests, operation IDs, monotonic ticks and
   exclusive approved deadline from the fixture. The existing component
   supplies attempt randomness and approval time. Startup (#470), independent
   custody, the proposed #471 prelude and readiness remain prerequisites
   outside this model. No challenge result itself authorizes start.
3. Only the winning private ticket may attempt release. Burn it before
   comparing the committed attempt, epoch, pinned policy and published child.
   Refuse clock regression and deadline equality or later. Cancellation or
   delivery loss burns authority even if stop observation fails. No store
   access on the active stop path. A lost release reply cannot restore start.
4. Keep capacity fenced through exact independent absence, confirmed terminal
   teardown publication without timing failure and a separate exact
   completion-last settlement observation. Preparation, custody, publication, absence, timing and
   settlement are trusted fixture observations. The gate does not import
   the isolated teardown model or validate native events. Only then can a different approval proceed. Shutdown
   invalidates all handles. Spend survives file reopen. Settlement is modeled
   in memory, so even previously settled spends conservatively fence a new
   owner. No restart adoption, automatic repair or synthetic absence for a
   missing child.

[Flight tests](../internal/execution/registrationstate/single_flight_test.go)
exercise competing consumers and releases, loss after commit, file reopen
across phases, stale epoch and child substitution, uncertain writes, expiry,
cancellation and cross-linked settlement. Run
`go test -race -count=2 -run '^TestFlight' ./internal/execution/registrationstate`.

No new disk format, product wiring, process, IPC or guest. This does not
prove multi-owner exclusion, power-loss durability, native stop timing,
process-tree absence, trusted completion, durable settlement recovery or
any installed control. The required evidence above remains open.

## Proposed decision text only

[inferred] **Candidate ADR-0040 successor, owner-facing claim after qualification**

> On one named Apple-silicon development Mac, one owner may approve one
> exact main.mjs and bounded disposable inline JSON input by digest and
> length. The Broker shows the retained source and resolved limits. Each
> approval permits at most one attempt in one fresh Linux/arm64 guest.
> Only the Supervisor may start it. The guest has no host file, network,
> process or environment interface. Only the owner may retrieve bounded
> private output through Capsule. Success requires a matching committed
> result and verified teardown. Uncertainty stops new work and an approval
> may be lost.
>
> We do not certify continuous absence of prohibited installation state,
> exclusive launch of signed processes, availability, secrecy from software
> already able to read the owner's data, protection against coherent host
> rollback, secure deletion, independent attestation or production readiness.
> Do not use secrets or retained work. These limits do not permit another
> process to obtain execution, content or signing authority through Capsule.

[inferred] **Decision dependencies**

- Supersede 0040 for this profile only. Preserve its signing, sandbox,
  exact resource and source bounds, fixed-store stops, no restore,
  hostile-source and compromised-daemon requirements. Distinguish starting
  a powerless copy from granting any protected action. Require a named
  owner decision accepting the residuals and a separately authorized live
  gate. No fixed-fixture bypass or simulation switch.
- At C3c jointly amend or replace Proposed [0038](adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
  and [0045](adr/0045-select-versioned-supervisor-authority-epochs.md).
  Define separate bootstrap, fresh trust and legacy exclusion evidence
  before C6a. A changed observation requirement needs an explicit successor
  to the E1 qualification contract and independent review. Preserve the
  original E1 result as **BLOCKED**.
- Leave [0049](adr/0049-park-c5b19-native-candidate.md) and Gate 4R intact
  for the parked experiment. Reusing that path under different admission
  rules would require an explicit 0049 successor and new gate decision.
  Specify a separate product launch ADR refining 0029 and 0041 for any new
  service topology, channel or executable descriptor contract. A privileged
  helper or expanded Supervisor responsibility requires its own decision.
- Preserve 0011, 0012, 0043, 0044, 0047 and 0050. Implement their invariants
  and resolve Proposed 0053 separately. No grant, key, stop or retrieval
  exception follows from either missing proof.

[inferred] **Decision now — wait.** Reconsider only if every remaining
wrong start can at most consume ordinary resources or burn an attempt,
and no transient or legacy authority can affect trusted operation. If that
requires either missing proof in the selected design, the corresponding
gate stays **BLOCKED**.
