# Deployment redesign after C3c

19 December 2026 · Bounded paper review and comparison **PASSED**.
Owner-only alpha **IN_PROGRESS — TRENDING_GOOD**. Both proofs, C3c,
C6a and live admission **BLOCKED**. All replacements below are Proposed.

**Neither proof has a new basis on the current Mac. Stop native work under
[owner decision 1](CORE_MVP_DECISION_BRIEF.md#owner-choices).** Spend the
next review on whether one owner-controlled Linux execution appliance can
confine launch authority from boot. Keep the Mac for approval and display.
If a second machine or the new trust assumptions are unacceptable, stay
with offline drafts and wait for specific evidence. No alternative reviewed
here qualifies for the current alpha.

## What changed since 14 December?

I checked the repository through `d27da5e`, the two December 19 review
heads below and the linked public platform contracts against two counterexamples.
This is a bounded search for an affirmative guarantee. Silence leaves a
gate closed and cannot establish platform impossibility.

**A — No.** A prohibited key could appear and disappear between two clean
inventories. Apple's [access group rules](https://developer.apple.com/documentation/security/sharing-access-to-keychain-items-among-a-collection-of-apps)
scope what a search can see. The [Endpoint Security event catalog](https://developer.apple.com/documentation/EndpointSecurity/es_events_t)
does not establish a complete history of logical key mutations. Even perfect
delivery of file and exec events would leave that inference unsupported.
E1 permits neither Keychain queries nor adding an observer to protected
groups. Under [E1-15](E1_OBSERVATION_FEASIBILITY.md), require independent,
identity-specific baseline, continuous coverage through cleanup, detectable
loss and final inventory for service registration, Coordinator execution,
keys, roots, owners, stores and installations. Unknown means stop. Keep
working self-controls and classified legacy/current cross-denials separately.

**B — No.** A second genuine copy could arrive first. Apple describes
[registration and relaunch](https://developer.apple.com/documentation/servicemanagement/smappservice/register%28%29),
[XPC team identity](https://developer.apple.com/documentation/xpc/xpc_connection_set_peer_team_identity_requirement%28_%3A_%3A%29)
and [VM entitlement and instance state](https://developer.apple.com/documentation/virtualization/vzvirtualmachine).
None of those contracts establishes exclusive activation across jobs,
users and sessions through recovery, or a protected parent-child binding
before even lookup. A lock won by the first caller has the same problem.
[ADR-0049](adr/0049-park-c5b19-native-candidate.md) remains controlling
for C5b19. Keep XPC, 4B/4C closed and native timing unknown. A future
origin proof still owes [Gate 4R](C5B19_GATE4R.md) sender and recipient
custody, affected Gates 1–2, Gate 3 replay and ordinary operation before
faults. Changing deployment cannot pass this experiment retroactively.

The [state-owner decisions](C3C_SUPERVISOR_STATE_OWNER_DECISION.md)
permit paper review and estimates. [Schema review #463](https://github.com/Shrimpworks/capsule-corp/blob/f26a7b2a495b5c8895ac05f72f163823ce7b9257/docs/C3C_SCHEMA_REVIEW.md)
leaves signer availability, independent release authorization and a later
release under unchanged authority unresolved. No byte freeze.
[Capacity #464](https://github.com/Shrimpworks/capsule-corp/blob/562b3fc60bf9c3052a07e6920b8411e68df1a252/docs/C3C_OFFLINE_CAPACITY.md)
uses synthetic authority and a fake owner. Its engineering estimates cannot
supply installed durability, worst remaining growth or either proof.
Neither PR is assumed merged. Offline registration and M11 draft parity
also start outside the disputed installation and process histories.

## Compare the deployments

Apply the same [threat objectives](security/THREAT_MODEL.md) throughout.
Assume hostile code, a compromised agent or daemon, same-user substitution,
crash, replay and stale state. Preserve the [role split](ARCHITECTURE.md),
[exact task boundary](PROJECT.md) and [technical design](TECHNICAL_DESIGN.md)
unless explicitly reopened below. Only the Supervisor owns launch, stop,
destruction and reconciliation. No daemon access to signing keys, backend,
helper, trust reset or owner content. No host execution fallback.

Reusable **PASSED** work has three scopes used below.

- **Drafts** — M11 local drafts and 22 parity cases only.
- **Contracts** — [M7](MILESTONE_7_DESIGN.md) custody design, passive
  approval, offline consume/replay and typed transport cases in the
  [brief](CORE_MVP_DECISION_BRIEF.md#follow-one-job). Reuse as requirements
  and negative examples. Requalify every changed boundary.
- **Guest examples** — [v19 and v27](FIRST_OWNED_GUEST_EXECUTION_CHECKPOINT.md)
  record one fixed benign result and one fixed denial run respectively.
  Raw archive recovery is **BLOCKED**. Reuse expected outcomes only.
  [Fork drift](GOVERNED_FORK_DRIFT_EVALUATION.md) was source comparison
  and replay. Keep pins frozen and revisit drift before runtime work.

### 1. One Mac as specified

Only direct ADR-0040 fit. Keep all decisions and the
[installation plan](MACOS_INSTALLATION_AND_DISTRIBUTION_PLAN.md).
A and B both remain open, including transient state and same-user first
arrival. Little cost to wait, unbounded delivery risk. All three evidence
sets remain in scope. First offline action only upon new evidence is to
map a permitted key-history source or domain-wide exclusion clause to the
counterexamples above. Do not repeat inventory.

### 2. Dedicated Mac or separate execution account

A separate UID removes some shared user access. A dedicated Mac also
separates kernels but adds peer enrollment and a hostile communication
path. Neither excludes a transient protected key (A) or duplicate matching
jobs within the execution account (B). Trust now includes account
provisioning, administrative transitions and concurrent login behavior.
Keep ADR-0041 runner constraints and ADR-0050 custody. Reopen ADR-0029
session and peer checks, ADR-0036 launcher enrollment and ADR-0040's
deployment profile. Retain ADR-0044 only within its local session.
All three evidence sets inform a new corpus. Medium account or high
two-host cost with both blockers intact. First draw a UID, session and
service-domain access matrix including a second login and legacy install.

### 3. Owned disposable Linux/KVM host and Mac Broker

Preferred feasibility study. Replace the mutable Mac execution installation
with a single-purpose boot image and replace service discovery for launch
with boot-established process custody. See the proposed contracts below.
A changes scope and B requires a new proof. The owner-only workflow fits
only under a successor to ADR-0040. Highest engineering cost, including
a new platform, independent provisioning evidence and hostile link.
Reuse contracts and guest examples as test inputs. Drafts remain a UX
reference. First try to disprove the boot and authority diagram below.

### 4. Virtualization.framework or OS exclusion

Changing the VMM alone changes device, entitlement and teardown exposure.
A is unchanged. B concerns who can start the VMM, before VM state exists.
Keep ADR-0029 and ADR-0044. Replace ADR-0041 backend bindings and amend
ADR-0040's runner profile for a VM swap. Reuse drafts and contracts,
rerun guest examples. High cost without demonstrated benefit.
A genuine OS exclusion contract would instead preserve the existing
backend and all three evidence sets, addressing B alone. Prefer that
small review if a documented guarantee appears. First require a clause
covering alternate job, duplicate, exec, restart and session overlap
through teardown. No such clause identified here.

### 5. Independently rooted native parent

Keep A unchanged. For B a pre-existing trusted activation would have to
create one suspended or otherwise powerless child, verify its exact
identity and exclusive private channel, then release only the prescribed
rights. A second parent, inherited service right or public lookup before
binding defeats it. No independent Mac activation root identified.
A new privileged process expands compromise and orphan risk. High cost.
Keep ADR-0044 and ADR-0050. Reopen ADR-0029, ADR-0040 and ADR-0041 for
process counts, privileges and ownership before considering any helper.
Keep ADR-0049's reopening test. Reuse all three evidence sets within
their scopes. First trace the parent's own origin, descriptor inheritance,
cancellation and parent death at each handoff. Reject recursion or any
transfer of Supervisor discretion.

### 6. Narrow further or wait

Fallback at low cost. Keep M11 unregistered drafts only, all accepted
ADRs and the existing exit test. No installation or launch in this scope,
so neither proof is exercised or discharged. Drafts alone apply. Keep
approval, execution and result controls unavailable to prevent mistaken
reliance. First record the two documentary triggers in option 1 against
any future submission. Installed review alone would still need A.
A fixed guest would still need launch custody and omit real approval.
Neither is the alpha. Preserve the owner's rejection of a demo and
second installation under Proposed ADR-0051.

## Proposed successor text for option 3

These are decision drafts only. No ADR changes status. Each paragraph
requires separate review before adoption.

**Deployment and principals — supersede ADR-0040's one-Mac profile and
ADR-0029's local topology for this profile.** One owner pairs one named
Mac and one named disposable arm64 Linux machine. Put the untrusted
proposal client, daemon and isolated planning validator on Linux.
The Mac runs only trusted review and inspection roles during operation.
Replace ADR-0044's signed CLI/XPC admission with a separately authenticated
local proposal method limited to the same submission and locator response.
Replace ADR-0036's two XPC launchers with separately confined planner and
Supervisor validator roles retaining independent validation and resource
denials. Neither parser inherits authority. Reopen platform assumptions
in ADR-0018 and ADR-0021. No generic remote service.

**Provisioning — revise Proposed ADR-0038 and ADR-0045 before selection.**
Retire the legacy/current Mac Supervisor experiment only for a profile
that never installs either Supervisor, Coordinator service or their state
on the Mac. No E1 credit. Require an independent initial inventory,
gap-detectable continuous observation and final readback for every remaining
and analogous prohibited effect on both machines, including Mac approval
key and pairing changes, Linux boot policy, services, keys and writable
state. Distinguish authorized enrollment writes from forbidden effects.
If Mac key history remains invisible, stop here. An immutable image alone
cannot observe mutable state. Only a separate owner decision after complete
writer and route coverage and independent review could substitute prevention
for observation. Keep current E1 intact otherwise.

Require an independently authorized release and boot root, authenticated
image and rollback floor, protected installation and peer epochs, trusted
time and independent pairing confirmation. Linux
[dm-verity](https://docs.kernel.org/admin-guide/device-mapper/verity.html)
checks read-only blocks against a supplied digest. It does not authorize
that digest or protect writable history. Require one-shot setup authorization
separate from Supervisor-only disabled genesis, evidence key and single
writer. No daemon participation in trust. Ordinary open cannot create.
Fence missing, cloned or rolled-back state. Retire lost identity and revoke
the pairing before replacement. No restore or in-place upgrade. Resolve
signer order and release changes before freezing bytes. Keep the
[installation gates](INSTALLATION_TRUST_READINESS.md) for retained Mac
roles. Re-prove Linux locking, publication and crash durability and all
five capacity stops including peak temporary and timing bytes.

**Launch — replace ADR-0041's HVF runner binding for this profile.**
Require the verified boot chain to establish one fixed init policy and one
Supervisor domain before untrusted processes exist. Init has no job API.
Only that transition may acquire Supervisor rights. Exclude alternate boot,
recovery entry, second activation, debug and policy replacement during the
epoch. Require OS enforcement preventing any other route to VM creation,
including direct device access. Only the Supervisor may create a per-attempt
confined runner after durable preparation. Bind the exact child and private
endpoint before granting any lookup, device or start capability. Require
one VM maximum, no delegation or further inheritance, and independent
verification of extinction before another attempt. These are unproved
requirements. A device permission alone cannot enforce one attempt.

The [KVM API](https://docs.kernel.org/virt/kvm/api.html) describes device,
VM and vCPU descriptors. References surviving fork can extend VM lifetime.
Reject the design if any duplicate can retain such a reference or if
parent loss leaves unaccounted authority. Preserve ADR-0047 preparation
and ADR-0048 evidence separation within their scopes. Requalify root,
kernel, runtime, device set, limits and transport on exact new bytes.
Keep C5b19 parked.

**Approval and inspection — amend ADR-0043 peer binding and Proposed ADR-0042
completion delivery where they assume locality.** Keep ADR-0050 atomic
custody. Use only a dedicated, mutually authenticated point-to-point
control link with no guest access or general routing. Treat it as hostile.
Pin both installations, roles, purposes and epochs independently of the
daemon. Bind registration, plan, freshness and intended recipient on each
bounded exchange. Broker fetches directly from Supervisor, verifies exact
source and commitments, displays input digest and length with values
unavailable for disposable examples, limits and capabilities. Require
fresh presence and Secure Enclave approval over the reviewed bytes.
Execute by registration ID only. Atomically consume once and create one
attempt. A partition never grants retry authority. Supervisor enforces
local deadlines and cleanup without Mac availability. Only the Broker
may retrieve verified bounded content. Signed evidence attributes a claim
to the enrolled host and cannot independently attest its boot integrity.

## Owner decision and stopping rule

1. Decide whether to fund one paper review of two named machines, a
   dedicated control link and explicit trust in Linux firmware, boot
   policy, kernel and provisioning alongside the Mac trust base. This
   gives up single-machine locality and adds physical replacement, link
   disclosure and partition risks. No guest network or multi-user access.
2. Decide whether to replace the installation scope as described while
   retaining continuous observation. Keep prevention out absent the
   separate decision above. Do not infer consent to new keys or helpers.
3. Require a paper matrix for each prohibited effect with independent
   source, interval, loss detection and cleanup, plus a boot-to-last-close
   rights diagram. Challenge both with transient Mac key creation, stale
   image, cloned disk, second init path, duplicate runner, leaked descriptor
   and parent death. Start with the Mac key row and the first privileged
   transition. If either lacks a concrete contract, choose option 6 before
   backend work. Otherwise commission independent successor review only.
   Signing, installation, experiments and acceptance remain separate.

## Proposed exit test delta

Keep the [current test](CORE_MVP_DECISION_BRIEF.md#exit-test-for-the-real-loop)
until explicitly replaced. For option 3 substitute the exact enrolled pair,
signed Mac Broker and verified Linux profile for the single Mac and HVF
assumptions. First qualify setup, authenticated registration and approval
with launch disconnected. Then require separate authorized fixed evidence
and independent acceptance of the full adapted denial and recovery corpus.

Trace one dependency-free UTF-8 `main.mjs` and canonical JSON input
(each at most 262,144 bytes) through independent review to one fresh
Linux/arm64 guest, one active attempt maximum. Verify the expected bounded
answer and a different answer after separately approving changed input.
Match evidence and owner-only result after restart of either peer.
Lose the consume reply, partition and retry concurrently. Require the same
attempt and exactly one launch. Before admission require zero starts for
wrong pair, stale epoch, replay into a new attempt, crossed approvals, altered bytes, expired
grant, cancellation, excess limits or ambiguous boot. After admission
require no relaunch, verified teardown and trailer-last completion. Fence
uncertain absence or corruption and withhold success. Preserve all original
ambient-access, module, string-code, device, resource and restoration
denials. No installed or platform result is claimed.
