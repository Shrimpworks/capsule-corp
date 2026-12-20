# C3c independent schema review

**PASSED** for the offline paper review under [decision 1](C3C_SUPERVISOR_STATE_OWNER_DECISION.md#owner-decisions--2026-12-19).
**BLOCKED** for byte freeze of every candidate. C3c disposition, C6a and
installed state remain **BLOCKED** on proof A and subsequent review.
ADR-0038, ADR-0045 and ADR-0053 remain Proposed. No changes to ADR status,
authority, encoding or admission follow.

The proposed order can describe a first enrollment if the final signers
can actually participate. It does not yet explain how to admit a different
release under unchanged Supervisor authority. Resolve that distinction
before specifying bytes.

Reviewed the packet at `d27da5e` against [M7 §§2–3](MILESTONE_7_DESIGN.md#2-resolve-bootstrap-and-authority-versions-together),
[M9 §§3–4](MILESTONE_9_PREPARATION.md#3-minimum-installation-and-persistence-contract),
[the ceremony](adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
and [the epoch proposal](adr/0045-select-versioned-supervisor-authority-epochs.md).
The checks below substitute sources, change one reference at a time and
trace interrupted transitions on paper. High means possible authority,
replay or integrity disagreement. Medium means ambiguous interoperability,
accounting or availability. Both require resolution before freezing.

## Findings and recommended packet edits

| Candidate | Severity | Gap and required revision |
| --- | --- | --- |
| Identity | High | A matching suffix permits unrelated prefixes. Generate exact role strings from approved Team, channel and positive sequence with canonical decimal spelling. Distinguish explicit App ID, signed application identifier, bundle and signing IDs. Check exact label, plist and program components against the signed bundle, reject traversal, aliases and wildcards. Preserve the macOS group spelling and derived service, never portal rewriting. |
| Identity | High | Independent hash lists can admit an untested pair. Release must enumerate permitted paired builds and bind architecture, hash algorithm, ordered unique CDHashes, exact active profile digest and UUID, effective entitlement projection, sandbox, hardened runtime, absent debug privileges and exact peer requirements. Require full on-disk readback. Bind a distinct logical Supervisor ID to the role. Derive private association through the platform API. Neither a signed string nor a peer claim proves container exclusion. |
| Descriptor | High | Define exactly one role of each kind and a closed inventory by role and version of component, method, request, observation, record, state schema, engine, key policy and limit references. Match both peers to the same signed inventory. Explicitly map Coordinator-only root, Supervisor-only anchor and evidence groups, forbid implicit access and all shared state in the IPC group. Bind the private hierarchy, pending journal, staging, request, record, owner and store names and file policies. Require distinct fixed leaf names. |
| Descriptor | High | “Release authority” lacks an independent verifier input. Pin the trusted release role, channel, exact allowed version and revocation state outside this bundle. Require app preflight before registration and both roles to recheck. Check legacy service disabled/unregistered and process absent without reading legacy state. Enabled service, message-derived current peer, nonzero owner EUID and audit session checks precede body copy. Only prepare/observe and finalize on this setup service. |
| Engine | High | “v2 semantics” leaves multiple possible genesis and recovery states. Release must bind one schema/version, codec and format, disabled empty genesis rules, generation and history verification, atomic custody, owner exclusion, transaction barriers and capacity policy. Specify genesis inputs including installation, Supervisor, epoch and descriptor. Exclude future record, anchor and genesis digest itself. Supervisor recomputes exact length and digest. Refuse mismatches before engine access and verify history before use. No fixed-v1, archive oracle, M6, migration or fallback reader. |
| Key policy and binding | High | Separate signed-descriptor policy from generated authorization. Policy fixes exact role, explicit group, key use, algorithm, creation, nonexportability, presence and lifecycle. After enablement, peer checks and fresh presence only Coordinator creates the root and projects its public point. Require one canonical valid P-256 representation and unambiguous key ID scoped to policy, installation and descriptor. Derive authorization from those inputs excluding its own digest. Compare to independently authorized enrollment and protected key ID. A supplied point must never authorize itself. |
| Key policy and binding | High | Anchor is a create-only exact record envelope under Supervisor custody. Give it a storage policy, no public point or signing purpose. Exclude future evidence keys from static policy values and make unavailable roles explicitly disabled. Reject missing required authorizations before dependent effects. No late insertion into a committed epoch. No daemon, app, Broker or Supervisor may sign as root. |
| Authority epoch | High | Coordinator proposes the nonreused installation, initial reason and explicit absence only at sequence one. Require independently verified freshness and durable non-reuse history. Bind exact descriptor, typed candidate commitments and a closed set of role authorizations. Verify all indirect tuple members. Keep trust sequence, release version and authority sequence distinct even when equal. No independent epoch signer is specified. Require the final signatures and root request below together. |
| Authority epoch | High | A predecessor hash alone permits competing successors. Reject every transition in this fresh-only profile. A successor needs serialized comparison against current active digest, checked increment by exactly one, no overflow, fork, skip, reuse or rollback, and new identities, groups, keys and state. Quiesce approvals, listeners and attempts, prove terminal absence, preserve all grant, replay, archive, quarantine and cleanup history by reviewed handoff, commit once with new trust, verify and retire predecessor. Loss never resets eligibility. |
| Bootstrap request | High | Replace “component and manifest commitments” with separate containing release, installed profile replacing I1, component profile, installation manifest, trust sequence and candidate, final bindings and authority sequence/digest. Repeat or uniquely resolve Supervisor ID, root projection, signer ID and authorization, descriptor, private class, request/record entries, owner mode/link/lock, engine profile, disabled flags and replay rule. Coordinator derives these from verified inputs. Supervisor compares every repeat before journaling. No caller overrides. |
| Bootstrap request | High | Specify trusted UTC milliseconds with issue as earliest admission or retain an explicit bounded not-before. Require issue ≤ earliest ≤ now < expiry and positive expiry minus issue ≤ 300,000 using checked arithmetic at durable admission. Reject clock uncertainty, future issue and stale enrollment. Bind fresh unpredictable single-use nonce to exact payload and installation. Define crash rules below. |
| Observation | High | A digest pair does not authenticate the observer. Require live authenticated Supervisor response tied to outstanding request, peer/session, installation, epoch, descriptor and locked generation. Supervisor alone derives request digests and length from retained bytes, root and owner facts, store device/type/UID/mode/link count, name, format, profile and actual initial length/digest. Define platform ranges and root directory link policy separately from regular files. Reject stale, swapped or unsolicited observations. |
| Record | High | Coordinator reconstructs from retained request and checked observation only. Compare nonce, length, both digests, request type/version/purpose/audience, validity and replay policy, identities, names and all commitments. Preserve verified facts, exact retention policies, both disabled transitions, false attempts/runtime/backend/guest flags, commit-once and retained-response-only rules. Specify trusted finalization time and record delivery validity separately from continuing anchor verification. Expired delivery must never authorize reissuance. |
| Limits | High | A release digest cannot silently include future owner choices. Bind static policy, units, supported slots, defaults, absolute bounds, stop comparators and concurrency in the descriptor. Authenticate owner ceilings separately with installation, revision and freshness. Bind their digest, origin and resolved values to later registration and approval. Supervisor rechecks under lock. Reject missing, stale, unsupported or excessive limits without clamping. |

## Commitment and signature review

**High — reciprocal references.** Treat each step as depending only on
earlier steps. A digest reference requires the exact target to be
available, bounded, validated and retained.

1. Release fixes independent components, methods, schemas, identity pair,
   static key and limit policies, genesis rules and engine. Engine can
   reference capacity policy only if policy does not reference engine.
   Release signs the static descriptor for both setup verifiers. Keep it
   outside any component whose hash it contains.
2. Release and trust authorities separately construct immutable candidates
   from verified inputs. Include the descriptor reference, exclude each
   other's final objects, future keys and epoch. If installation is needed,
   reserve the proposed ID first. If trust requires a generated key, split
   that binding out or move candidate construction after authorized creation.
3. Coordinator binds the created root to static policy, descriptor and
   installation. Derive epoch from this binding, descriptor, both candidate
   commitments and initial transition fields. No binding hashes the epoch
   that depends on it.
4. Each independent authority signs its own final binding for enrollment
   and open verifiers over both candidate commitments, installation,
   descriptor and epoch. Neither final references the other final. Do not
   rewrite an already signed containing release. If an independent signer
   cannot participate locally at this point, block enrollment. The
   Coordinator has no implied release or general trust-signing power.
5. Coordinator signs the request for the ADR-0038 bootstrap audience over
   these verified references including both final binding digests. Only
   after durable admission can Supervisor create and observe. Coordinator
   signs the distinct record for the ADR-0038 Supervisor audience. Retain
   its exact envelope in root and anchor. No record or anchor digest enters
   an earlier object.

At admission and every open, independently validate signer authorization
and current admissibility, recompute each candidate and descriptor, follow
epoch references back to those exact inputs, then check **both** finals
name that same epoch and candidate pair. Match request and, when present,
record to this complete set. Reject a valid trust final from another pair,
a missing reverse link or a substituted component even with matching IDs.

**High — identity versus admission.** ADR-0045 permits an unchanged tuple
across releases. Changing only a release candidate changes the proposed
epoch digest even with the same sequence. Recommend immutable first-issue
commitments plus separately verified later admission bindings to the
unchanged epoch. Define which pair is checked at each stage and preserve
the original pair for replay. Alternatively split tuple identity from
admission commitments under explicit ADR amendment. Until resolved reject
all updates. Never silently recompute a different digest at one sequence.

**High — digest domains.** Specify a registry per referent and use,
distinguishing policy from authorization, candidate from final, release
from trust, descriptor from epoch, genesis rules from actual store, and
request payload from retained envelope. Bind type, version, role where
applicable and unambiguous lengths to exact validated inputs for new
commitments. Preserve existing raw content and artifact digest definitions
inside typed references. No self field, placeholder, normalized re-encoding
or signature as semantic identity. Envelope digest is retention evidence
only. Refuse a correctly sized digest in the wrong domain.

**High — profile confusion.** Apply [ADR-0019](adr/0019-bounded-deterministic-cbor-and-cose.md)
separately to descriptor, release final, trust final, request and record.
Require an exact authorized signer, purpose, audience, type, version and
protected content type combination per operation. ADR-0038 purposes and
audiences alone also match V0. Pin the entire profile before dispatch,
reject cross-version and cross-purpose substitution, and never negotiate
down. Require tagged embedded Sign1, only protected ES256, exact content
type and byte-string key ID, empty unprotected map, empty external AAD,
raw 64-byte signature, either valid S form. Reject DER, detached content,
extra headers and key discovery. Unsigned dependencies inherit only the
verified parent commitment. Observation has session authentication only.

**Medium — parser agreement.** Require one closed map per version, small
unsigned labels in deterministic order, definite preferred lengths,
exact required fields, typed absence variants, explicit enum sets and
field-specific ASCII grammar. Reject null defaults, duplicates, unknowns,
trailing data, invalid UTF-8, floats, bignums and unexpected tags.
Bound total items and bytes before allocation including nested protected
headers and embedded payloads. Define depth counting and reset rules.
[Go decodeProtected](../internal/protocol/bootstrapauthpassive/codec.go)
checks canonical equality and a fixed 32-byte key ID. The proposed variable
ID and 65-byte point cannot reuse the V0 ID and 77-byte COSE key decoder.
[TypeScript encodeCborHead](../packages/protocol/src/internal-cbor-primitives.ts)
rejects unsafe integers. Narrow shared counts, file identities and times
to exact supported ranges or require lossless wide integer handling and
boundary vectors around the safe integer maximum. Never round or infer units.

## Replay and durable cuts

**High — identical retry versus second creation.** Coordinator needs a
create-once ledger covering key creation through retained request and
record envelopes before delivery. Fence an uncertain key creation or
signature outcome. Serialize competing admissions. Before journal commit
recheck freshness. Afterwards only identical canonical payload and nonce
under still-valid authority can resume despite request expiry. Equivalent
signatures converge without replacing the first envelope. Different nonce,
payload, key or tuple refuses. After completion prepare returns the fixed
already-enrolled refusal. Lost finalize replies recover retained bytes only.

Require exclusive descriptor-relative no-follow creation on private local
APFS, root 0700, regular single-link owner and store 0600, nonblocking BSD
flock, synced staging, durable publish intent, exclusive rename, directory
sync and verified reopen. Missing root after intent or ambiguous publication
requires repair review. Require exact single-link 0400 request and record,
create-only anchor and exact readback before completion. No second genesis.
Ordinary open checks anchor against record, retained request and current
authority, reopens root from private parent and lock from root, reacquires
and rechecks owner session before store use. Verify generation and all
references without pinning the mutable store inode or comparing a later
generation directly to genesis. Missing or extra entries, lost lock, bad
links or uncertain history fence use without transient creation or rewrite.

**High — authority manifest.** The [passive manifest](../schemas/authority/field-authority-manifest.json)
distinguishes Coordinator installation authority, narrowing enrollment
profiles and public projections, and evidence-only Supervisor observation.
Preserve origin even inside a signed record. Add separate future profiles
and paths for every new field, including discriminators, derived references,
owner ceilings and observed facts. Record origin, resolver, validator,
effect, visibility, content status, binding and rejection. Require complete
coverage and role-swap rejection before adoption. V0 profiles grant no V1
authority.

## Bounds and compatibility

**Medium — maxima are independent ceilings, not a fit proof.**

| Check | Arithmetic and required refusal |
| --- | --- |
| Static graph | Two 8 KiB identities, three 2 KiB policies, 4 KiB engine and 2 KiB limits total 28 KiB before framing if embedded. Only 4 KiB remains in 32 KiB. Specify digest references versus inline values and cap count and cumulative lookup work. Eight raw CDHashes cost 160 bytes per role before framing. |
| Epoch and keys | Three hypothetical 2 KiB entries leave 2 KiB in 8 KiB before headers. Separate policy and binding maxima and forbid a fictitious anchor key. A 2 KiB policy budget cannot include a retained record. |
| Signed objects | With 512 overhead, descriptor ≤33,280 bytes and request and record each ≤16,896. Bound protected content type and header lengths and prove overhead at maximum. A maximum request cannot nest in a 16 KiB record. Use digests and exact length. A 4 KiB observation leaves 12 KiB before record framing if embedded. Bound IPC, journal and anchor storage separately, including both record copies. |
| Structural limits | [Passive V0](../schemas/cddl/supervisor-bootstrap-v0.cddl) has 34 request and 69 record fields. A flat record copy exceeds 64. Group repeated fields into bounded typed submaps and prove depth eight, arrays of at most 16 and aggregate items. Replace V0 seconds and 4,096 request-envelope length bound explicitly. Require field-by-field maximum encodings for every object. |

**High — capacity and custody.** Keep one owner and concurrency one.
Count unique verified hot and archived attempts under lock. At 127 allow
at most one more, at 128 stop. At 16 referenced segments stop and never
project above 16. Require peak active bytes strictly below 8,388,608.
Sixteen maximum raw pairs equal the cap. Twelve base64 pairs cost
24 × 349,528 = 8,388,672 before metadata. Reserve all pending and temporary
copies, timing entries, recovery, cleanup and remaining lifecycle growth
once at peak coexistence. Bound sample count and cleanup independently.
Unknown bounds or integrity failure stop first.

Reverify at startup and before consume/create. Stop above two seconds
startup or 250 ms durable p95, equality passes. At 20 samples rank 19
allows one slower value, two trip. Bind monotonic samples to verified
installation, Supervisor, epoch, owner session and transaction sequence.
Budget separate intent and outcome entries at up to 512 bytes each plus
framing. Preserve successful history across reopen, exclude timing-only
writes from timing and reserve their bytes. Missing closure, uncertain
barrier or unwritable trip latch fences new work across restart. Capacity
alone preserves verified recovery, inspection and cleanup.

**High — scope confusion.** Preserve ADR-0040 owner-only posture and
ADR-0043 exact source display, resolved wall-time and output limits,
fresh separate Broker approval and input digest/length only. Bootstrap
grants no approval or guest. Keep M9 simulation authority disjoint.
ADR-0044 SubmitMainMJSV0 stays strict JSON capped at 2,097,152 with
locator-only success. No new bootstrap or input field in frozen methods.
ADR-0050 requires atomic exact source and canonical input custody,
independent digest and length checks and retained history. Proposed
ADR-0053 sizes five fields at 65,536 + 562 + 95 + 262,144 + 262,144 =
590,481 bytes. Four plus four 528-byte approvals consume 2,364,036 of
2,626,696. This application budget neither funds storage nor activates
registration. No V0 retry, backfill or replacement bytes.

## Owner decisions and exit criteria

Ready to carry forward as design constraints are the role split, static
policy before generated keys, disabled fresh genesis, exact retained
replay and decision 3 peak accounting. No object is ready for byte freeze.

- Decide first-issue versus later admission semantics, independent final
  signer availability, trust candidate timing and the source of freshness.
  Approve the field replacement matrix, numeric ranges, time semantics,
  authorization profiles and maximum-size proofs before a separate freeze.
- Keep decision 2 key staging and identity requalification and decision 5
  paired ADR disposition deferred until proof A. Leave engine, codec,
  barriers and genesis to compatibility review. Decision 4 measurements
  remain separate engineering work.
- Require independent exact-byte agreement and negative vectors for each
  edge in both directions, signer and version swaps, limit boundaries,
  concurrent retries, every interrupted durable cut and empty-root open
  with transient creation detection. No vectors, measurements or installed
  evidence were produced here.
