# C5b19 Gate 1 supplement — separate evidence custody

December 14, 2026. **PASSED** for prospective Gate 1 at
[54c8787](https://github.com/Shrimpworks/capsule-corp/commit/54c8787a2e179f5e45881c2d68f7452d5879907e). Owner is the Capsule maintainer. [ADR-0048](adr/0048-separate-c5b19-evidence-custody.md)
covers this experiment only. See the [Gate 2 decision](C5B19_GATE2_SUCCESSOR.md).
[Gate 3 v2](C5B19_GATE3_V2_HANDOFF.md) covers offline implementation. Live admission remains **BLOCKED**.

## Independent decision

- Round one, GPT-6.3 Astra High, **BLOCKED** at d769adb on inherited
  static rights and rollback of the local ledger.
- Round two, GPT-6.2 Sol High, **BLOCKED** at 1de0ecb. The separate
  custodian and physical register addressed those premises conditionally.
  A named lookup after service loss could still activate a second instance.
- Round three, fresh GPT-6.3 Astra High and GPT-6.1 Sol High, independently
  **PASSED** the same revision 54c8787 after sections 4 and 5 changed.
  Accept that design only. This closes the bounded review series.

The parent experiment remains **IN_PROGRESS — TRENDING_GOOD**.
The revised [Gate 2 packet](C5B19_GATE2_SUCCESSOR.md) supersedes
the original implementation layout. Preserve the frozen
offline tree. Gate 4B and 4C, release and first-run authority remain
**BLOCKED**. No installed behavior has been demonstrated by this review.

## Scope of the change

Replace the rejected inheritance and freshness design in [round one](C5B19_GATE1_REVISION.md).
This supplement controls conflicting location, owner creation, descriptor,
grant, service and snapshot rules in that draft and the old Gate 2 packet.
Preserve the [original control graph](C5B19_GATE1_MECHANISM_DECISION.md#frozen-prospective-control-graph),
[ADR-0047](adr/0047-prepare-teardown-obligation-before-launch.md), all custody
and clock requirements in section 3 of round one, and Gate 4A separation.
One harness → one Supervisor → one fixed inert fixture. One existing
in-process worker alone locks and settles the 395-byte record. Verifier
replaces harness only after authoritative reap. One distinct unprivileged
private XPC service outside the parent chain, at most one service instance
per attempt. No daemon, guest, network, other service or lifecycle owner.
The owner's offline ceremony takes place outside the experimental host.

## Feasibility comparison

- **Same count, static inheritance.** Reject. Both descendants and the
  replacement may have the launcher's static sandbox rights. An application
  group, mode bits, close-on-exec or new signature cannot remove that access.
- **Same count, dynamic authority only.** A temporary grant may transport
  access, but no independently protected local source of that grant and
  writer-free retirement was identified in the existing three roles.
  Ordinary user-selected directories remain exposed to same-user writers.
  Do not make the operator a live file server.
- **Separate custodian with a local ledger alone.** Reject. Restoring
  the unused epoch reproduces the original preconditions. Another process
  on that disk is in the same rollback domain.
- **Preferred candidate.** Separate storage namespaces, an isolated
  evidence custodian and a physically independent one-use witness.
  Higher deployment and signing cost. No change to the transport or
  Supervisor ownership. Loss of the service or witness loses availability.
  This is a candidate mechanism with mandatory rejection tests, not a
  claim of supported installed behavior.

[Apple's inheritance guidance](https://developer.apple.com/library/archive/documentation/Miscellaneous/Reference/EntitlementKeyReference/Chapters/EnablingAppSandbox.html)
distinguishes static rights and later access. [Foundation's bookmark contract](https://developer.apple.com/documentation/foundation/nsurl/bookmarkcreationoptions/withoutimplicitsecurityscope)
makes implicit scope a transferable bearer capability. SDK 26.5 NSURL.h
describes resolution without implicitly starting access and balanced
start/stop. Never rely on inheritance alone or on token secrecy after a
leak. The [local platform comparison](MJS_SOURCE_VALIDATOR_MACOS_PROFILE_REPLACEMENT.md#supported-mechanism-comparison)
supports investigating separate service identity and signed launch
constraints. [Earlier XPC results](LICENSE_FREE_SPIKE_RESULTS.md)
do not prove this exact combination.

## Authority and sequence

### 1. Publication and bootstrap

Keep the trusted, read-only, versioned prepublication and full ancestor,
library and launch constraints of round one. Bind the wrapper, interpreter,
signed harness, child, verifier, service, profiles and OS. Enforce exact
self, parent and responsible identities before launch and direct-entry
refusal. Require a fixed owner session and trusted initiation. No shell
input confers authority. Pin equal approved finite soft and hard file
limits before any initialization and recheck as in round one. Include
the new handles in the headroom proof. No silent adjustments.

Only the custodian has static access to its fresh versioned private
container. No shared group storage. The harness and inherited profiles
have only unrelated disposable scratch. Never persist evidence, ledger,
keys, bookmarks, messages or launch data there. Keep bootstrap and evidence
identities separate from product identities. A fresh epoch, protected
from stale profiles and peer access, is mandatory. Require denials for
debug access, unmanaged extensions, retained mappings and alternate
launch paths. Static writable scratch is never authoritative.

Use a private, experiment-only XPC contract with kernel code requirements
and message-derived audit-token identity checked both ways. Bind the
exact image, installation, epoch, role and session to each connection.
No PID, UID, pathname or bootstrap name alone authenticates. Only the
original enrolled harness can request preflight and later redeem its
one-use readback. The replacement verifier makes no service calls. Deny the Supervisor, fixture, stale
versions, duplicates and other methods. No generic file operations,
caller-supplied paths, arbitrary descriptors or changes to product IPC.
Gate 2 must bind bounded typed messages, peer checks and rights inventory.

### 2. Independent consumption before transfer

Use an owner-operated, physically separate offline signing station with
a pinned verification key and **one original, serial-numbered, bound
paper register** under sole owner custody. No register backup, cloned
authority or reset. One row per preassigned grant serial. Paper is the
independent checkpoint, not a second copy of host state. Use the existing
reviewed signature profile with separate experiment-only, purpose-bound
keys. The station verifies the enrolled custodian signature. Both
custodian and harness independently verify the station signature.
Transfer only bounded signed requests and replies by owner-mediated
offline exchange before any child. No online resolver, background helper
or new service on the experiment host.

1. The authenticated harness and custodian independently generate fresh
   256-bit OS-random challenges after launch, retained only in memory.
   Freeze the canonical Gate 4A tuple, including host, configuration,
   immutable release and evidence identities, session, serial, attempt,
   case, exact time, budget, cleanup and expected tree. Include both
   challenges and the authenticated connection context. The custodian
   signs only this request. The owner independently checks the rendered
   exact tuple against the intended grant, current release and epoch.
2. At the station, serialize decisions under the single physical owner.
   Reject an unissued, duplicate, obsolete, uncertain or unavailable row.
   Record the request digest, epoch and **spent** in permanent ink before
   signing, check the original entry, then authorize exactly one response
   over the complete request digest and decision. A torn entry, power
   loss, missing book or doubtful history burns the serial. No resign,
   retransmission authority, reissue after restore or concurrent signer.
   Freeze on loss. New authority requires a separate trust decision.
3. Only the still-pending original pair may consume the exact response.
   Verify identity, both nonces, tuple, serial and validity window again.
   Atomically leave pending state before transfer. Both ends latch first
   presentation, including errors. Persist the local spent marker and
   parent as a secondary guard. Refuse any mismatch, interruption,
   reconnect, stale session, uncertain persistence or lost response.
   Never persist a resumable launch capability. Crash after consumption
   loses the grant. A new process cannot reuse the response. A new
   request for that serial meets the spent original register.
4. Include disk-only rollback in tests. Exclude live-memory cloning,
   restoration of running processes, repeated entropy and compromise of
   the trusted owner or station. Refuse environments allowing those
   events. If fresh process state after disk restore or independent
   owner checks cannot be guaranteed, no admission. An external witness
   sign-off does not by itself attest the restored host.

### 3. Transfer, record access and stop independence

Custodian prepares one fresh protected attempt with two children in its
filesystem, **lanes** and **store**. Never grant access to the parent.
Store contains only a precreated empty 0600 owner anchor, transient
candidate and the worker's record. Custodian retains the original
read-only owner handle and object identities through retirement.
The worker alone opens the bound owner without creation, verifies the
anchor and takes the nonblocking exclusive lock through Supervisor exit.
The service never locks, decides settlement or writes the worker's record.

Precreate all expected lane files except record.digest. After consumption
the service transfers fixed, preopened write-only handles for those files plus an opaque implicit
ephemeral bookmark to **store alone**. No writable directory grant to
lanes. No descriptor for service state. No readback from a mutable
caller-selected path. Bind file identities and bookmark digest to the
service-authenticated attempt. Harness validates metadata, passes
control, worker and supervision writers, cancellation reader and a
single finite prefilled bootstrap pipe to the Supervisor. The bounded
pipe carries the authenticated store token and bindings only. Seal the
writer before spawn, reject partial or oversized setup. No additional
live exchange or changes to the two operation pipes. Harness never
resolves the bookmark. Dispose of every temporary copy, original
transferred writer, bootstrap reader and cancel reader exactly once
after successful transfer. Erase the harness token copy. Latch failures without skipping supervision.
Extend the [seven-close test](C5B19_GATE1_REVISION.md) for the new set.

The storage worker resolves the store bookmark without UI, mounting or
implicit access start. Reject stale, wrong-root or extra capability.
Treat access as **process-wide** while active. Only audited worker code
may use it. During preparation explicitly start access, confirm bound
directory, lock and settle by the original file sync, rename and directory
sync. Close directory and temporary handles and balance every access
before publishing the confirmed preparation reply. Retain only the
locked, close-on-exec owner and inaccessible-to-child supervisor memory
needed for later reactivation. No working directory under store. Require
confirmed loss of ambient store access before fixture creation. Never
pass the token, store descriptors, service connection or evidence rights
into the fixture. The fixture receives only the original null streams
and gate. Prove denial of pathname reopen and access after later parent
reactivation. Even inheriting all static rights must yield zero authority
over protected data.

Only after successful fixture creation may the worker reactivate the
same bound store scope for identity and terminal operations on request.
Revalidate identity and preserve all four original storage fault sites.
Access failure or uncertainty follows the original failed/indeterminate
settlement rules. Control never invokes Foundation, XPC, grant checks,
storage or scope transitions on the stop path. Preserve the original
preparation clock and one pending operation. No new timers or deadline
resets. Audit any added Foundation initializers and callbacks as part
of the Supervisor runtime. End all access on shutdown.

### 4. Original instance only

Round two identified a second activation risk on named verifier lookup.
Allow a single named bootstrap at preflight, solely to obtain the
authenticated original service's anonymous listener endpoint. Bind that
listener to this harness and the service's volatile instance challenge.
Drain and invalidate the named connection before the witness request.
Never resume an interrupted connection. Require a deployment with no
automatic relaunch, retries, queued activation or replacement on loss,
including during bootstrap. A second instance even if it refuses is a
qualification failure. If the platform cannot enforce this, stop.

Use only direct connections to that listener for the ceremony and
readback (SDK xpc/connection.h, anonymous listener and
xpc_connection_create_from_endpoint). Recheck both original audit
identities, instance challenges and phase on every message. The planned
readback connection is a distinct phase, never a resumed grant.
Quiesce and cancel preflight traffic before Supervisor creation. Only
the harness retains the opaque endpoint and private readback nonce.
No pending callbacks, calls, service rights in descendants or Mach
rights transfer across replacement. The custodian passively retains
anchors and volatile state. No service interaction during custody.
Death, expiry or interruption loses verification without lookup,
retry or interference with stop, shutdown or authoritative reap.

### 5. Retirement and readback

Only after clean exact reap, worker and channel shutdown, evidence
finalization and exhaustive writer closure may the authenticated
harness attest those conditions to the original custodian. Require
all transfer and message copies accounted for, no pending writes,
writable mappings or remaining writers at either end. Verify this
property of both pinned programs in qualification. Begin the continuous
nine-second budget immediately at final closure, before any readback.
Include connection, response, replacement, loader and verification.
Bound waits by remaining time and resample through final decision.
Never reset at verifier entry. Preserve all earlier timing limits.

Consume the original readback nonce once before retirement. Reject
any missing condition, manual outcome or uncertain custody. The service
checks all bound identities, owner metadata, no candidate, no extra
links or occupants, fixed sizes and record structure. It alone creates,
syncs and closes record.digest over the closed record. Exclusively
rename the same attempt directory within the protected parent, preserving
both subdirectories. Sync and recheck identities. Freeze mutation through
last read, including by service code with static access. Return only
eleven newly opened read-only descriptors for the round-one inventory
and a purpose-signed manifest binding each role, identity, size and hash,
exact membership, status, original witnessed request and receipt, both
instances, process birth identity, nonce and budget origin. No further
requests. Loss before complete validated transfer denies success.
Preserve evidence under the actual name on any failure. Never retry.

Drain and drop all service rights. Replace the harness by SETEXEC
with close-by-default, null outputs, eleven fixed read-only slots and
a bounded prefilled read-only stdin pipe sealed by writer closure for
the signed handoff. No directory, bookmark, writable evidence or service
session crosses exec. Require trusted replacement-only launch, continuous
kernel birth identity and same unreused PID, checking the new image and
launch constraints independently. Refuse standalone entry and replay.
Verifier checks pinned signatures, witness and session bindings, clock,
inventory, descriptor modes, types, identities, hashes, record.digest
and all original trace, timing and custody requirements independently.
No service verdict or owner file proves success. Retain containment duties.

Gate 2 must recalculate descriptor headroom including message copies,
pipe capacity and exec slots. Gate 4 must force original loss and idle
expiry before and during redemption, count activations from bootstrap,
prove no named fallback or inherited rights, preserved evidence and
unaffected reap, and reject duplicate, partial, stale and late handoffs.

## Qualification and stopping rules

The [offline study](https://github.com/Shrimpworks/capsule-experiments/tree/a424422ccf3d67c6eb8bbc662ff1aa73deedef57/experiments/typed-guest-transport-c5b19-gate1-feasibility)
checked 16 ideal delivery schedules, 32 abstract rights combinations,
replay across fresh sessions and failure when volatile identity or
witness independence is lost. No platform enforcement, signatures,
station or service were exercised.

Gate 2 must freeze the changed descriptor and directory layouts, sealed
message sizes, no-retry state transitions, owner ceremony and cryptographic
profile, platform APIs, manifests, per-role budgets and negative matrix.
Require the ecosystem checklist for XPC, Foundation scope, signature
reuse and every custom binding. No real implementation before ADR
adoption and separate approval. Gate 4 requires exact predecessor tests,
signed installed peer and stale denials, interruption and concurrent
grant tests, same-UID and sibling isolation, bookmark applicability to
this protected container, balanced revocation and reactivation, no leak
through inheritance or replacement, crash preservation, exact callback
closure and build review. The four weak dependencies remain outstanding.
If any requirement lacks a supported mechanism or fails, stop without
switching to shared rights, changing clocks or adding a lifecycle owner.
No real grant or live attempt follows from prospective acceptance.
