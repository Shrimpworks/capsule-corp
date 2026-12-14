# C5b19 revised Gate 2 implementation specification

December 14, 2026. **PASSED** for the prospective Gate 2 specification only.
Owner is the Capsule maintainer. [Gate 3 v2](C5B19_GATE3_V2_HANDOFF.md) covers offline implementation. Live work remains **BLOCKED**.

## Independent Gate 2 review

- Review instance 1 of 3, GPT-6.3 Astra High, **BLOCKED** at 091a16a.
  Accepted both findings. Revision 0358b53 supplies the release to
  the verifier with independent key pins, specifies the owner console
  and reconciles lane sizes with the frozen reader.
- Review instance 2 of 3, GPT-6.2 Sol High, **BLOCKED** at 0358b53.
  Accepted all three findings. Revision b1cf218 adds the authenticated
  writer closure exchange, fixes launch and protected input requirements
  and separates diagnostic release from combined offline output.
- Review instance 3 of 3, fresh GPT-6.3 Astra High and GPT-6.1 Sol High,
  independently reviewed [b1cf218](https://github.com/Shrimpworks/capsule-corp/commit/b1cf21853de968e73290653494f4a593a7ff8496).
  Both returned **Ready — PASSED**. Accept only the exact packet and
  inherited documents at that revision for all policy and release hashes.
  This entry records the outcome without changing the reviewed inputs.

The parent experiment remains **IN_PROGRESS — TRENDING_GOOD**. The maintainer
adopted ADR-0048 for this experiment and authorized only simulated work
on the successor. No installed proof or live permission follows.
Gate 4 must verify actual launch constraints, console and scope confinement,
service activation and writer disposal, clock behavior and runtime closure.

## Frozen scope and precedence

Apply [Gate 1 at 54c8787](C5B19_GATE1_CUSTODIAN.md) and
[ADR-0048](adr/0048-separate-c5b19-evidence-custody.md). This delta replaces
the [original packet](C5B19_GATE2_IMPLEMENTATION_PACKET.md) only for deployment,
launch inputs, evidence storage, grant, role count, descriptor transfer,
retirement and the earlier verifier clock origin. Inherit its exact host,
toolchain, configuration split, case table, fault points, operation bytes,
395-byte record, waiters, clocks, containment, oracle and stop rules.
Keep [continuous custody and limit checks](C5B19_GATE1_REVISION.md#3-runtime-trust-and-child-custody)
and every stronger refusal. Any conflict or unavailable prerequisite stops work.

In the archive use a new sibling typed-guest-transport-c5b19-custody-v2
based on the [20 frozen inputs](https://github.com/Shrimpworks/capsule-experiments/tree/5efead56ab41a960ba9f2983d0b908fb7a89ea68/experiments/typed-guest-transport-c5b19-benign-teardown).
Add only inputs/{custodian.c,peer.c,peer.h,scope.m,envelope.c,envelope.h,ceremony.m},
deployment/{job.plist,login.plist,harness.entitlements,child.entitlements,custodian.entitlements,release.bin,peer.bin,owner.bin},
station/witness.c, tests/{handoff.c,vectors.bin}. release.bin, peer.bin and owner.bin are offline
generated outputs, excluded from the source hash. No private material in source.
Build using inherited flags, Objective-C ARC for scope and ceremony, Security, Foundation,
libSystem and CommonCrypto. Link peer only to harness and custodian, scope to
custodian and Supervisor worker, envelope to these roles, station and verifier
(via bounded C interface in tests/oracle.go). No Foundation work in control.
Link ceremony and AppKit only into harness and station.
Fixture unchanged. Station is a separate offline build on the same pinned
profile, never installed on the experiment host. No new Go modules.
Keep scripts/run.sh refusal-only until separately approved. Gate 3 v2
may use simulated effects only after separate authorization. No Gate 3
credit from the predecessor for changed bytes.

## Deployment and sole activation

Freeze one configuration per release. Profile 1 selects only fixture,
supervisor, harness, oracle and custodian from an ordinary-only export.
Profile 2 selects only fixture.asan, supervisor.asan, harness.asan,
oracle.asan and custodian.asan from a separately reviewed instrumented
build using the inherited diagnostic flags. Use matching generated
bindings and instrumented C closure throughout. Publish only selected
images, retaining suffixes. Station and wrapper remain separately pinned
uninstrumented inputs. The combined output directory is never deployed.
Keep profile 2 compile-only pending 4C and separate 5B permission. Administrator publishes a fresh
read-only version under /Library/Capsule/C5b19/<lowercase epoch hex>/,
including the four images, custodian, signed job, release and wrapper.
Bind the interpreter, trusted owner launch context and all ancestors as in
[publication](C5B19_GATE1_REVISION.md#2-protected-deployment-and-one-use-state).
The wrapper replaces itself directly with harness. Only the exact configured
case, no search, environment override or disk-selected role. Require
authenticated owner initiation and no alternate entry before any authority.
Use separate signed sandbox identities for harness and custodian, sandbox
inheritance only for Supervisor, fixture and verifier. Empty application groups,
no network, debugging or general file grants. Permit only harness lookup and
custodian registration of the exact private name via scoped Mach exceptions.
Require denial by peer identity even with inherited lookup. Require effective
denial of any other activation source. No general bootstrap access.

Use a single administrator-controlled launchd job in the system domain
running as a dedicated **unprivileged** experiment account (same UID and
fixed audit context as the harness, separately pinned per role). Label and
sole MachServices key are org.capsule.c5b19.e<epoch hex>, value true.
Absolute Program, argv[0] identical, fixed UserName and GroupName,
LaunchOnlyOnce true, KeepAlive and RunAtLoad false, no other trigger,
restart policy, environment input or socket. Pre-enroll once in an isolated
boot with no re-registration, override, unload, session replacement or boot
transition until disposition. Burn the epoch on interruption. Never reuse
a job name. Require one named connection, no queued activation after
first check-in, no service recreation even on invalidation before hello.
Reject deployments lacking that property. See the pinned host launchd.plist(5)
and [Apple source manual](https://github.com/apple-oss-distributions/launchd/blob/main/man/launchd.plist.5).
The key alone is insufficient proof.

Use xpc_connection_create_mach_service once at each end, anonymous
xpc_connection_create(NULL, queue), xpc_endpoint_create and
xpc_connection_create_from_endpoint thereafter. One serialized state queue
per peer. No reconnect on interruption. Require kernel peer requirements
before activation and SecCodeCreateWithXPCMessage plus dynamic and static
validity checks on **each incoming message** including replies. Compare
pinned designated requirement, signing team, CDHash, executable SHA-256,
entitlements, EUID, audit session, installation, image role, birth identity
and live audit token. Pin originals through redemption. Require authenticated
message delivery on the anonymous route too. Use no reply path lacking
sender evidence. Deny before parsing capabilities. Never infer identity
from a claimed field. If public APIs cannot express the constraint, fail
qualification. No PID fallback.

## Role enforcement

Pin a single login invocation under an administrator-owned Aqua LaunchAgent
for the isolated owner account. This is launch metadata for the existing
wrapper, never another executable or waiter. Require RunAtLoad and
LaunchOnlyOnce true, KeepAlive false, no other trigger, fixed
/bin/sh with only the immutable scripts/run.sh argument and null streams.
Require isolated fresh login, owner authentication at the local console,
empty effective environment before script interpretation, protected script
bytes and interpreter, no user job control, debugger or competing session.
The script may only refuse or exec the absolute harness with the single
approved case. No shell remains. No script arguments confer authority.
Permit one harness instance for that epoch. Missing launch provenance
or unexpected original parent denies message 1. A second instance, even
before consent, disqualifies this installation.

Apply [signed launch constraints](https://developer.apple.com/documentation/security/defining-launch-environment-and-library-constraints)
and library constraints before load. Freeze this single candidate mapping.
Parent means kernel launch-constraint parent. Require the outgoing image
as launcher for exec, in addition to unchanged OS parent PID across exec.
Responsible denotes the original responsible executable at that launch.
No alternative match if the installed kernel attributes exec differently.

| Image | Launcher | Responsible | Only permitted entry |
| --- | --- | --- | --- |
| Interpreter | system launchd | system launchd | protected login job only |
| Harness | pinned interpreter | pinned interpreter | wrapper exec with same birth |
| Supervisor | harness | harness | five-role transfer |
| Fixture | Supervisor | harness | fixed gate spawn |
| Verifier | harness | harness | SETEXEC after 8 |
| Custodian | system launchd | system launchd | sole named job |

Use immutable job control and Apple platform identity for system images,
never re-sign them. For each custom role sign self constraints on exact
team and role signing identifier (org.capsule.c5b19.e<epoch hex>.<role>,
lowercase table name). Constrain launcher and responsible to the single
listed CDHash. Sign in dependency order. No self CDHash in its own
signature. Require library validation and a signed allowlist of exact
system library identities plus reviewed diagnostic dependencies only
for profile 2. Enforce final self hash separately by immutable publication,
exact image validation before each launch and message checks. No acceptance
based solely on a generic shell, parent PID or shared team. Require
kernel-enforced exclusion of other invocations of that shell in this
isolated login context. Inability to exclude them rejects this mapping.

For replacement compare P from 4 with current PID and both birth fields,
verify the former harness image and token against the custodian-signed
session and nonce in 8, and check current verifier image, audit session,
constraints and unchanged OS parent separately. Never equate token hashes
across exec. A direct invocation cannot supply both the live original
process and its signed retirement. Reject wrong launcher, responsible,
same-team sibling, shell re-entry, stale receipt and standalone verifier
before accepting evidence.

Peer policy is ASCII C5P2 followed by H(exact login plist) and seven
rows in order launchd, interpreter, harness, Supervisor, fixture, verifier,
custodian. Each row is index u8 starting at 0, launcher and responsible
indices u8 (255 both for launchd), CDHash[20], SHA-256 of executable,
then five SHA-256 values over exact signed blobs for designated requirement,
self, parent, responsible and library constraints in order. Use zero[32]
only for absent Apple system constraints. No absent designated requirement.
Pin these bytes outside signed images. Require exact entitlement and
code validity as above. Put only H(policy) into R. Retain all preimages
in the protected offline release inventory. No later profile discovery.

## Release and canonical bytes

All lists below concatenate in printed order. Unsigned big-endian integers
use widths in bytes, fixed byte strings have bracketed lengths. No padding,
optional values, duplicate keys, overflow, trailing bytes or unknown codes.
H is SHA-256. IDs and challenges are nonzero, generated by SecRandomCopyBytes
except preassigned serials and inherited attempt IDs. Object O is dev u64
(zero-extended Darwin u32), inode u64. Process P is PID u32, kernel start
seconds u64 and microseconds u32 from PROC_PIDTBSDINFO plus H(raw 32-byte
audit token) and image SHA-256. Require continuous original task identity
and launch constraints independently of P. Revalidate new token on exec.
Use local pinned experiment P-256 keys, Keychain access restricted to the
exact signing role, no export or fallback. SEC1 uncompressed public keys
[65], separate for station and service. Sig(kind,body) is raw r[32],s[32]
low-S ES256 over ASCII "C5B19/v2/" || kind u8 || body. Use SecKey
ECDSASignatureMessageX962SHA256 with strict minimal DER conversion,
normalize on sign, reject out-of-range and high-S on verify. No algorithm
negotiation. Signature covers all preceding body bytes of that frame.

Release bytes R are ASCII C5R2, epoch[16], installation[16], host[32],
config u8 (1 ordinary, 2 diagnostic), UID u32, GID u32, harness and service
audit session u32 each, soft and hard limits u32 each (4096 both),
station and service public keys, then 32-byte hashes in order of reviewed
packet commit (hash lowercase ASCII Git ID), source tree, build closure,
host profile, wrapper, interpreter, harness, Supervisor, fixture, verifier,
custodian, job, three entitlement files in manifest order, station image
and peer policy. Tree hashes cover sorted relative ASCII names with u16
length, name, u64 size and SHA-256 per file. Exclude generated release,
evidence and signatures over R from inputs. Build closure includes generated
units, flags, OS dependencies, requirements, loaded image and runtime pins
per configuration. Host profile binds boot, mount and owner context.
Use new purpose keys for this one release only. Prepublish H(R) under
independent protection to station, service and harness after all images
are built. Each must compare the protected pin before signing or accepting.
Supervisor and verifier authenticate that same digest via both signatures
using the independently embedded release-specific public keys. Enforce
actual image identity before entry. Never embed H(R) into a hashed image.

T = H(R), owner session[16], serial[16], AttemptID[16], original case ID
ASCII[16] right zero-filled (exact inherited table), UTC start and exclusive
end u64 Unix seconds, attempt and child counts u8 each (both 1),
H(original case row including fault parameters), H(approved clock, budget,
evidence and cleanup policy), O of protected parent, attempt, lanes, store,
owner and eight lane files in order below. Policy hash is H(exact reviewed
packet bytes followed by original packet bytes and Gate 1 supplement bytes
at the reviewed revision). Case hash is H(case field || exact frozen
240-byte fixed Bindings from the inherited build script). Require
T.AttemptID equal Bindings[80:96]. This inherited public vector stays
fixed across cases. Never use it for freshness. The unique session,
epoch and serial bind one authorized instantiation of the vector.
Synthetic installation, trust epoch and image fields in Bindings never
replace actual deployment checks in R. Session, serial, window and case come from the
prepublished owner grant. Preassign exact paths relative to private
container as epoch hex/serial hex/{attempt,snapshot}, with lanes and store
beneath attempt. Reserve empty identities exclusively before request,
no transferable rights. Owner checks live identities against authenticated
reservation and approves exact T. Both peers require trusted UTC inside
the window at request, consumption, transfer and before Supervisor launch
(harness checks final launch). Reject rollback, unavailable time or drift.
Expiry after launch never cancels containment duties.

## Protected inputs and time

Publish beside R exactly peer.bin (policy above) and owner.bin, the
latter ASCII C5G2, H(R), session[16], serial[16], AttemptID[16],
case[16], start and end as in T, then the two T policy/case hashes
in T order (case first). Require 180 bytes. These are public inputs,
never signing keys or consumable receipts. Administrator installs
identical bytes from the independent owner decision on each host.
Use fixed filenames release.bin, peer.bin and owner.bin under the
absolute version root, each root-owned 0444, single-link on read-only
storage. No generated control files in hashed build inputs. Grant
read-only literal file exceptions for those three files to harness,
station and custodian only. Any inherited public read permission confers
no authority. No exceptions for evidence. Walk each component using
openat with no-follow, directory and verified mount checks, compare
opened identities to protected publication, require exact EOF, recheck
metadata and close before proceeding. Require identical provisioned
pins and policy digest, H(R), owner tuple and active epoch. Refuse
missing, substituted or stale inputs. No local owner.bin creation.

Both sites require independently owner-verified UTC within one second
of a trusted offline reference before the ceremony and a non-adjustable
trusted clock through launch. Use clock_gettime(CLOCK_REALTIME) bracketed
by mach_continuous_time at first entry and every grant check. Convert
using checked timebase arithmetic to ns. Refuse any backward sample,
bracket over 10 ms, change in elapsed UTC versus continuous time over
100 ms from first pair, or unverified source, adjustment, sleep anomaly
or boot change. Require 0 < end − start <= 3600 seconds. Accept only
when the entire UTC sample ±2 seconds lies within [start,end). Station
checks before spending and signing. Each host checks locally, never
trusts transferred time. Expiry before transfer or launch burns the
pending request. Do not apply UTC to stop decisions.

## Closed exchange

Each XPC dictionary has exactly data key b containing kind u8 followed
by the named body and any signature. Only message 2 adds endpoint key e.
Only 6 and 8 add XPC FD keys f0 through f7 or f10 respectively (decimal
without leading zeros). All messages including signature fit 8192 bytes.
No arbitrary ports, strings, nested dictionaries or attached replies.
One in-flight message, one acceptance per phase. Pin the service nonce
from 2 and use the same anonymous listener for two distinct connections
(3–6 then 9–10 on the first, 7–8 on the second). Validate uninterrupted sender continuity. Consume phase
before responding. Terminal refusal on wrong phase, expiry, malformed
input, invalidation before completion or ambiguous dispatch. Drop all
copies without retry. No error response or authority restoration.

1. Harness sends H(R), session[16], serial[16], A[32] fresh harness nonce.
2. Service returns H(1), B[32] fresh instance nonce and endpoint. Drain
   named traffic, cancel and observe cancellation before 3.
3. Harness sends H(2), A, B, readback nonce N[32] freshly generated,
   case[16]. Keep N private to this pair through custody.
4. Service sends Q = T || P(harness) || P(service) || A || B || H(N)
   followed by Sig(4,Q). Require independent comparison to both peer
   observations. H(number) hashes full b including kind and signature.
5. Harness sends station receipt D = H(4) || 01 (one byte approving)
   and Sig(5,D). Owner transcribes 4 and 5 as exact lowercase hex via
   dedicated trusted offline display/input before spawn, bounded to 16384
   characters each. No clipboard, files, shell, device forwarding or
   application-to-application IPC. Use the ceremony below.
   Station validates 4, release, window and intended tuple, renders every
   field for comparison with the independent grant, records serial, epoch
   and H(4) as spent in the original paper register before signing.
   Apply all [witness loss rules](C5B19_GATE1_CUSTODIAN.md#2-independent-consumption-before-transfer).
   Both peers verify 5 against pending 4, latch first presentation even
   on error, then service creates epoch/spent/<serial hex> exclusively
   with H(4), syncs file and parent before transfer. Never clear it.
6. Service sends H(4), H(5), H(bookmark), Sig(6,those 96 bytes),
   u16 bookmark length and exactly 1–4096 bookmark bytes plus eight
   preopened writers. Verify all hashes and identities. Construct XPC FD objects, close every original
   before enqueue, refuse any ambiguous close. Release local message
   references immediately after enqueue. Harness duplicates once and
   destroys all received transport copies before the next two substeps.
   - Kind 9 (65 bytes) is H(6), H(4) from harness, sent only after
     the receive callback returns and all eight writers are validated.
     Service requires both 9 and completion of the ordered XPC send
     barrier following 6, plus completion of all local copy destruction
     on its serial queue. Mark transfer closed irreversibly. Missing
     evidence of disposal or outstanding writers forbids acknowledgment.
   - Kind 10 (129 bytes) is H(9), H(5), Sig(10,those 64 bytes) from
     service, emitted only after closure. It carries no rights. Harness
     must authenticate it before cancellation, then drain local callbacks,
     drop connection and confirm exact FD set before spawn. Require no
     outstanding application work or service dependence through custody.
     The final receipt attests copy closure only, never reap. Qualify
     XPC release semantics independently. No inference from enqueue alone.
     Lose either substep and refuse spawn. No retry.
7. Harness sends H(4), H(5), N, t0 u64 continuous tick, 0x0f u8 attesting
   exact clean reap, shutdown, finalization and closure (one bit each).
   Service accepts only original process and session after checks in
   [retirement](C5B19_GATE1_CUSTODIAN.md#5-retirement-and-readback).
   Consume N before mutation. No action on an ambiguous transition.
8. Service sends H(4), H(5), H(7), O(snapshot), 01 u8 success,
   eleven entries each index u8 (zero based), O, size u64, H(contents),
   then Sig(8,all preceding body fields) and eleven fresh read-only
   descriptors. Require exact order, no aliases. Drop rights and retire
   state permanently. Snapshot identity equals attempt. No subsequent RPC.

## Owner interface

Only the original foreground harness and separate offline station use
NSApplication on their main threads in physically controlled, dedicated
local console sessions. Use one NSWindow and a custom NSView drawing
grouped hex and decoded fields from bounded memory, with direct keyDown
handling for ASCII hex, backspace, confirm and abort. No editable text
services, paste, drag, menus, restoration, external events as authority
or alternate input. Require a second explicit confirmation over exact
decoded bytes before submission. Only the station signs. The harness
renders 4 and accepts 5, station accepts 4 and renders 5. No UI from
the service or descendants.

Allow normal sandboxed AppKit console interaction with OS display and
event services only. No accessibility, automation, capture, input monitoring
or new Mach exceptions. Include these system dependencies in the loaded
closure and FD budget. Require exclusive trusted seat, disabled remote
access, input injection and untrusted overlays. Abort on loss of focus,
session switch, unavailable console or uncertain input. End the bounded
modal loop before harness sends 5, close window, invalidate observers,
erase exchange buffers after protected copies, drain callbacks and require
no further event servicing through replacement. No UI session
handle transfers to children. Deny ceremony entry by construction.
Only the signed harness and offline station link ceremony.m, checked
against the exact designated role and one-use preflight phase before
opening NSApplication. After the phase latch no transition reopens it.
Exclude WindowServer session rights at spawn and replacement, including
special ports. Require the complete signed descendant and library call
graph to exclude UI initialization, display connections, dynamic UI
loading and input handling. No role accepts UI data after 5. This relies
on pinned code and runtime closure, never sandbox inheritance to remove
ambient GUI capability. Qualification must exercise focus loss,
injected and malformed input, residual callbacks, inherited handles,
denied ceremony entry and absence of UI calls in descendants and clock expiry during transcription. Refuse
if these premises cannot be established. No interactive fallback.

## Ownership, time and budgets

Only service creates directories 0700 and empty single-link regular files
0600 with no-follow and exclusive creation. Order for lanes is control,
worker, harness, inventory, origin, custody, observed, supervision.
Readback appends store/record, lanes/record.digest and store/owner in
that order. Only service creates record.digest after closure (32 raw
SHA-256 bytes). Owner remains empty and anchored. Worker alone creates
candidate and replaces record as inherited. Reject extra names, stale
identities, links, wrong owner, flags or sizes. Keep original trace schema
and sidecar checks, using T's O(attempt) for origin and supervision.
Replace textual inventory with H(4), O(attempt), case[16], Supervisor
PID u32, spawn tick u64 and success u8=1. Cross-check against original
24-byte origin, 64-byte custody, 81-byte observed, 48-byte supervision
and 256-byte harness entry. Require observed fixture and Supervisor
digests in order. Preserve scripts/build.sh lane layout including its
1550-byte trailer (3×397 + 3×98 + 57 + 8), zero-fill and count checks.
Control has 32768 slots and worker 1024, each slot 256 bytes. Require
exact file lengths 8390158 and 263694 respectively. Inventory is 77
bytes. Update the generated verifier entry in scripts/build.sh for
descriptor reads, time origin and envelope checks. Preserve the pure
oracle and all classification predicates. No directory writes by harness.

Both pipes start with u16 length and R. Embed both public key pins
and reviewed policy hash in generated trusted role builds before computing
R. Verify against those pins and both signed bindings to H(R), never
trust supplied keys alone. Bootstrap and verifier pipes then carry raw
b frames, each prefixed u16 size,
in order 4,5,6 and 4,5,7,8 respectively. Cap complete pipe payload at
8192 bytes. R is 767 bytes, T 386, P 80 and Q 642. Messages
4–8 are 707, 98, 164–4259, 106 and 805 bytes. Maximum complete
bootstrap and verifier lengths are 5839 and 2493. Pre-fill nonblocking with F_SETNOSIGPIPE, require demonstrated
capacity, exact write, writer closure before spawn, exact read then EOF.
No streaming or retries. Supervisor verifies all signatures, grant, release,
case, inherited bindings and descriptor identities before preparation.
Create ephemeral NSURL bookmark with implicit scope for store alone,
resolve without UI, mounting or implicit start. Start and stop security
scope explicitly in worker as specified in Gate 1 §3. Require confirmed
revocation before fixture creation and no bearer copies outside worker.
No token in fixture or verifier. If verification requires an extra process,
capability or uncontrolled callback, refuse.

- Entry allowlists are exact. Harness and service start with null 0–2.
  Harness passes Supervisor null 0–2, bootstrap reader 3, control and worker
  writers 4–5, cancel reader 6, supervision writer 7. Use five separate
  F_DUPFD_CLOEXEC copies >= 16 and close-by-default spawn. Close those
  five, original bootstrap and cancel readers and three original writers
  exactly once on success. Latch all ten close outcomes independently.
  Preserve first spawn tick and watchdog even on failure. Retain cancellation
  writer and five private writers only. Close after last use. No final
  writer flush in a custody-critical section. Fixture unchanged (null 0–2
  plus gate reader 3). Prove no inherited Mach rights or store access.
- After Gate 1 §5 closure start t0 immediately, including readback and
  SETEXEC in the same nine continuous seconds. Require ordered ticks
  from final custody through t0 and current time. Bound waits by remaining
  budget and resample through verdict. Keep earlier seven-second watchdog,
  shutdown and preparation clocks unchanged. Lost service cannot impede
  either parent. Ambiguity denies success and preserves actual names.
- Replace only on complete authenticated response with no service rights.
  Use twelve temporary copies >= 16. Verifier gets sealed stdin 0, null
  outputs, eleven read-only files 3–13. Verify 4,5,7,8, N, both original
  identities, replacement lineage, H(R), time and all entries independently.
  Recompute every digest using bounded positional reads and repeat metadata
  checks through last read. No directory lookup or service call. Only the
  independent inherited oracle can accept. Preserve uncertain outcomes
  for manual disposition. No automatic deletion, retry or PID recovery.
- Enforce 4096 soft and hard before initialization and at every inherited
  check. Require free slots 16–27 for staging (reserve by allocating
  distinct copies above targets, never overwrite unrelated open slots).
  Application FD ceilings including stdio are harness 64, service 64,
  Supervisor 32, fixture 4, verifier 14, station 8. Harness peak envelope
  allows 3 + 22 received and duplicated + 2 pipe + 12 staging + 25 other.
  Service allows 3 + 11 originals + 11 transport + 39 anchors and scratch.
  Supervisor allows 8 + 4 operation + 2 gate + 18 worker and setup.
  Count queued copies separately even when not table entries. Per process
  reserve at most 256 additional measured runtime descriptors after entry
  (fixture zero), inventory each and deny leaks across spawn. Verify table
  size and free capacity separately. Unknown headroom fails admission.

## Qualification and removal

Use [reuse map](ECOSYSTEM_REUSE_AND_ADOPTION.md) APL-2 for XPC and
Security sender checks, APL-3 for separate key ACLs and APL-6 for platform
crypto. Use Foundation only for the scoped bookmark. Keep native test and
narrow transport choices. Capsule owns bounded purpose frames because
generic routing cannot enforce these fixed roles and rights. No package,
resolver, generic decoder or new crypto primitive. Platform licensing,
OS support and transitive runtime are tied to the pinned SDK and host.
Owner is the Capsule maintainer for upgrades, advisories, removal and
requalification. Preserve prior evidence on withdrawal, retire keys and
job under owner control, disable the candidate. No downgrade to shared
storage. Implementation requires two reproducible clean offline exports
per affected configuration and retained source, flags, dependency inventory,
generated bytes, linked and loaded hashes, origin records and mutation
results. Any pin, authority or ABI drift reopens review.

Gate 3 successor tests use only passive data and simulated effects.
Gate 4 requires separate authorization for any installed probe. Retain
per-case input, expected and actual result, configuration, exact build,
clock log, role/FD inventory and restored baseline. Run each applicable
row per configuration plus the full original matrix. One unexpected
acceptance, unobserved effect or missing proof blocks the configuration.

| Control | Required negatives and acceptance oracle |
| --- | --- |
| Release | Substitute R, independent keys, protected pin, each input, job, ancestor, boot, UID, session, grant or configuration separately. Refuse before authority. Restore exact baseline between mutations. |
| Activation | Count from registration through disposition. Race lookups, lose service before hello, during exchange, idle, custody and each redemption edge. At most one instance, no fallback, no pass on incomplete transfer, unchanged reap. |
| Authentication | Wrong role, stale image, invalid sender, alternate entry, replay, wrong signature purpose, high-S, length ±1, extra key or FD, each reordered message. Refuse without new authority. |
| Witness | Concurrent serial, torn row, lost reply, spent rollback, restored disk with fresh challenges, uncertain clock, reused nonce, missing station. No second transfer. Reject memory-clone environments. |
| Confinement | Test sibling and same-UID denial, stale or wider bookmark, every start/stop fault, parent reactivation, path reopen, inherited rights and mappings. No fixture access, no stop dependency. |
| Handoff | Delay writer disposal, reorder or lose 9/10, require no early spawn. Vary every close subset × clean/uncertain reap (2048 histories), capacities below/at/above cap, wrong EOF, slot collision, limit drift and inherited 65536/65537 cases. Only complete clean closure eligible. |
| Retirement | Alter each entry and anchor, add name or writer, interrupt each sync/rename, lose service, substitute exec or replay snapshot. Preserve uncertainty, refuse pass. Inject sleep across t0, load and last read, reject expiry at nine seconds. |
| Runtime | Reconcile all strong and four unresolved weak edges, initializers, callbacks, waiters, signal dispositions, loader and limit mutations with exact binaries. Reject unexplained edges and any delayed stop. |

First ordinary attempt remains separately gated by 4B, explicit owner
grant and the original normal-only limit. No diagnostic fallback, guest,
product authority or live experiment follows from this specification.
