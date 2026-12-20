# C3c decision packet — Supervisor state owner

**2026-12-19 · Step 2 preparation IN_PROGRESS — TRENDING_GOOD.**
**C3c disposition, C6a and installed state BLOCKED on proof A and subsequent review.**
Both ADRs remain Proposed. This paper review freezes no bytes, selects no
engine and authorizes no experiment. See the [offline capacity results](C3C_OFFLINE_CAPACITY.md) for the separately approved campaign.

The [December 17 choices](CORE_MVP_DECISION_BRIEF.md#owner-choices)
retain continuous observation, one bounded review of new evidence and
the [owner-only alpha](adr/0040-freeze-owner-only-internal-alpha-posture.md).
Keep disposable input review by digest and length. Skip a second simulation
install. If neither proof has a new basis, stop native work for deployment
redesign. Proof B (launch origin) remains independent of state ownership.

## What must stay true

- [ADR-0038](adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
  assigns **one-shot authorization** to the Trust Coordinator. Only after
  exact service enablement, peer checks and fresh presence may it create
  the nonexportable installation root and sign a closed request. It checks
  the Supervisor observation and constructs and signs the final record.
  The app can request setup. No generic signer or daemon key access.
- **Only the Supervisor creates** private state, owner and disabled
  genesis. Journal exact admitted bytes before creation. Use private API
  association, descriptor-relative no-follow operations, exclusive creation,
  nonblocking BSD flock, sync, publish intent, exclusive rename and readback.
  Complete only after the retained record and create-only anchor match.
  Retry only the admitted payload and nonce using retained envelopes.
  A lost reply never authorizes another creation.
- **Ordinary open never bootstraps missing state.** Match anchor and record,
  descriptor and generation before acquiring and rechecking the enrolled
  owner and opening the named engine without creation. Verify all history.
  Unknown prior state, missing publication after intent, changed links,
  stale peers, mixed versions or incomplete evidence fence use. Require
  repair review for uncertain effects. Retire lost or corrupt live identity.
  Never normalize, reset, restore into service or infer freshness from absence.
  Require a future empty-root test to compare directory entries before and
  after refusal and detect even transient creation attempts.
- [ADR-0045](adr/0045-select-versioned-supervisor-authority-epochs.md)
  proposes changing the entire authority tuple together. Keep release,
  installation trust and Supervisor authority sequences independent.
  Require absence of legacy service and process without reading legacy
  state. No profile-only rotation, shared writable state or live paths.

## Evidence before disposition

| Scope | Retained result and boundary |
| --- | --- |
| I2B1 and I2B2 | PASSED for passive objects, narrow wrapper and unsigned construction. I2B3 signed entitlement preflight PASSED within its historical scope. A stale Supervisor wrote current state under the stable identity. That isolation path is NO_GO even with peer checks. |
| [C3a and C3b receipts](STATUS_LANGUAGE.md#current-workstream-dashboard) | C3a E0 PASSED for reproducible unsigned construction. C3b PASSED only for historical no-launch profile/signature readback. Only portal registration of the macOS-style group is NO_GO in the group correction. Keep the intended group identity. |
| [Fixed store](INTERNAL_ALPHA_FIXED_STORE_STOP_POLICY.md) | F2–F5 PASSED locally for full verification and migration, segment activation, lookup, atomic mutation, growth, backup, read-only restore admission and known-orphan cleanup. Passive comparisons PASSED. Supplied p95 proves no timing source. F6, restore activation and physical durability remain BLOCKED. |

**A / C3b BLOCKED.** Follow [M9 §4](MILESTONE_9_PREPARATION.md#4-m7-dependency-disposition)
and the [E1 inventory](E1_OFFLINE_HANDOFF.md#inventory-feasibility-decision).
First supply independent continuous and final absence evidence, especially
for keys under the existing exclusions. Cover all seven classes with named
targets, observer readiness, baseline, sequence and clock bounds, gap
detection, cleanup and final accounting. A snapshot misses transient writes.
A prevention argument needs separate review of every writer and route.

Then reconcile the exact native revision, missing signed trees and incomplete
effective-entitlement digest under separate authority. Require an independently
verified [manifest and grant](E1_AUTHORIZATION_PROPOSAL.md), excluding E1-13.
Retain exact host, OS, Team, profiles, hashes and role mapping, working self
controls, classified legacy/current cross-denials in both directions, sentinel
identity, cleanup and independent C3b disposition. A diagnostic, failed self
control or observation gap earns no positive credit. E1 cannot qualify keys,
peers, owner lock, trusted time, persistence or restart.

## Joint dispositions for later review

Every cell below is **Proposed / draft**. Decide each ADR explicitly in one
review after C3b. Incomplete evidence keeps both Proposed. For any advancing
pair require the same tested tuple, a reconciled field and signer matrix,
independent exact-byte agreement and rejection cases for every reference,
bootstrap replay and interruption table, engine/genesis compatibility,
create/open and retirement rules, and approved limit accounting before C6a.
The invariants above apply to every alternative.

| Option | ADR-0038 draft text and required evidence | ADR-0045 draft text and required evidence |
| --- | --- | --- |
| Adopt | “Retain the ceremony and bindings as written.” Requires proof overcoming the stable-ID write finding and compatibility of fixed names and fixed-v1 genesis with the selected tuple. Current evidence contradicts this option. | “Select whole-tuple versioning as written.” Require positive E1 for that exact tuple, unambiguous descriptor construction, first issuance and predecessor checks, mixed-tuple refusal and demonstrated compatibility with the chosen ceremony. |
| Amend | “Preserve one-shot enrollment and replace historical identities, groups and fixed-v1 assumptions with the reviewed descriptor.” Require a field-by-field replacement map, fresh-only engine rules, refusal of V0 substitution and replay across changed identities. | “Revise the affected tuple and commitment rules while preserving full identity separation.” Require a delta against the tested tuple, renewed C3b for changed identities, acyclic reference checks and refusal of skipped or stale transitions. |
| Reject | “Decline this bootstrap design and keep creation disabled.” Require a reproducible contradiction such as an unavoidable stale writer or a replay that authorizes a second creation, scoped to the challenged design. | “Decline this isolation tuple and keep enrollment disabled.” Require classified cross-access with valid controls or a demonstrated inability to bind or separate a required role. Missing observation alone is insufficient. |
| Supersede | “Replace the ceremony with a separately reviewed one-shot protocol.” Require a named successor ADR mapping signers, durable cut points, ordinary-open refusals and retirement, with equivalent or stronger evidence for each change. | “Replace the epoch design with a separately reviewed isolation boundary.” Require a named successor ADR mapping every identity, predecessor, exclusion and non-reuse obligation, new separation evidence and explicit disposition of old state. |

[M7 §2](MILESTONE_7_DESIGN.md#2-resolve-bootstrap-and-authority-versions-together)
prefers amending 0038 and retaining the 0045 candidate if separation succeeds.
If the commitment changes require amending 0045, record that explicitly.
A rejection without a qualified successor leaves C6a BLOCKED. Even a
favorable decision needs separate installed grants and evidence for service
and peer authentication, stale signer exclusion, presence, key nonmembership,
private APFS owner exclusion, crash recovery, time, restart and retirement.

## Candidate schemas for owner approval

**All choices in this section require owner approval**, including versions,
bounds, source assignments and signing points. These are review names only.
No numeric field labels, media types, digest preimages or wire bytes are assigned.

Propose closed deterministic CBOR maps with required integer labels under
[ADR-0019](adr/0019-bounded-deterministic-cbor-and-cose.md).
Each object carries type and unsigned version. Use unsigned 64-bit counts,
sequences and UTC milliseconds, unsigned 32-bit UIDs, bounded unsigned enums,
booleans, 32-byte SHA-256 digests, 16-byte nonzero installation IDs and UUIDs,
and nonempty ASCII identifiers up to 255 bytes unless narrowed below.
Bound nesting to eight, maps to 64 entries and arrays to 16 items
unless narrowed above or below.
Reject unknown, duplicate,
nonpreferred, trailing, overflowing or over-cap data before use. Signed
objects add distinct purpose, audience and versioned media type, embedded
COSE_Sign1 ES256, local key ID of 1–32 bytes and at most 512 bytes envelope
overhead. A key ID selects an independently authorized key only.

| Candidate and maximum encoded payload | Fields and authority proposed for approval |
| --- | --- |
| Identity V1, 8 KiB per role | Release authority supplies exactly one Supervisor and one Coordinator using ADR-0045’s same decimal eN suffix. Per role bind Team (10 bytes), channel, explicit App ID, bundle and signing IDs, 1–8 unique 20-byte CDHashes, entitlement and profile digests, profile UUID, hardened runtime, debug forbidden and peer requirement digest. Supervisor adds LaunchAgent label, bundle-relative plist/program identifiers and private association ID. Each peer checks actual platform identity, EUID and audit session independently. |
| Descriptor V1, 32 KiB | Release authority signs the static role pair, IPC-only group/service, three explicit role groups, required key policies, component, method, schema, engine and limit digests and closed root/lock/store names. Both roles verify against independent release authority before setup. Exclude future keys, observed paths, genesis and any reverse reference. |
| Engine V1, 4 KiB | Release policy binds immutable engine ID, state schema ID/version and format, codec, genesis rule digest, owner mechanism, capacity policy digest, fresh-only creation, open-existing-only and transition forbidden. Candidate is a new version with v2 history/lookup semantics and atomic custody. Supervisor verifies before engine access. No fixed-v1, v2 oracle or M6 image reinterpretation. |
| Key policy and binding V1, 2 KiB per role | Release fixes role, purpose, group, algorithm, creation and presence policy. Coordinator supplies root public authorization after presence. Supervisor retains the create-only anchor as exact record bytes, never as a signing key. Bind evidence authorization only on separately authorized issuance. For signing keys propose P-256 public point (65 bytes), key ID and authorization digest tied to descriptor and installation. Reject premature or missing required bindings. |
| Authority epoch V1, 8 KiB | Coordinator proposes fresh installation ID, sequence 1, explicit initial absence and reason. Bind descriptor, release and trust candidate digests and available key authorizations in the root-authorized request. Supervisor verifies against independent release/trust bindings. A later reviewed transition requires exactly +1 and prior epoch digest. Legacy residue is never zero. |
| Bootstrap request V1, 16 KiB | Coordinator alone signs for ADR-0038 request purpose and bootstrap audience. Bind installation, root authorization, epoch and descriptor digests, component and manifest commitments, expected UID, closed names and mechanisms, fresh 32-byte nonce, issue and expiry (positive window ≤300,000 ms), attempts disabled and no guest. Supervisor checks trusted time before durable admission. |
| Observation V1, 4 KiB and record V1, 16 KiB | Supervisor alone reports request payload and envelope digests, root and owner device, inode, type, UID, mode and link count, store name, format and actual genesis digest over the authenticated session. Coordinator checks facts, binds them with installation, root public authorization, epoch, descriptor, component and manifest commitments, immutable retention and protected-root-validated-disabled transition, then signs for ADR-0038 record purpose and Supervisor audience. |
| Limits V1, 2 KiB | Release policy fixes one owner, one concurrent attempt and the five stops below. Owner supplies resource ceilings. Resolve defaults before approval and reject excess without clamping. Supervisor independently validates and reserves growth. Budget one UTF-8 main.mjs and one canonical JSON input up to 262,144 bytes each under [ADR-0050](adr/0050-retain-canonical-inline-input.md). [Proposed ADR-0053](https://github.com/Shrimpworks/capsule-corp/pull/456) supplies a sizing scenario only. No registration authority follows. |

**Commitment order for approval.** Fix independent components, policies,
engine and static descriptor first. Commit release and trust candidate
payloads without reverse links. After authorized key creation bind their
commitments and descriptor in the epoch. Have the respective independent
authorities bind those commitments and the epoch digest in final release
and trust objects. Verify both directions before request admission and
again at open. The record alone adds observed state and retained request
digests. No object hashes itself. If final signing cannot occur in this
order, keep admission disabled pending a revised authority design.

## Five stops for owner review

The thresholds follow [M7 §3](MILESTONE_7_DESIGN.md#3-store-compatibility-and-admission)
and [M9 §3](MILESTONE_9_PREPARATION.md#3-minimum-installation-and-persistence-contract).
Decision 4 approved the offline scope. The [campaign results](C3C_OFFLINE_CAPACITY.md)
separate measured observations from injected comparisons and unavailable dimensions.

The offline campaign runs against the owner-held
`internal/execution/registrationstate` fixed-store v2 oracle. Use one
fresh disposable temporary directory per case, fake authority and owner
sessions, synthetic bounded content, no installed paths or live services.
Keep integrity failures separate from capacity. Record revision, build,
OS, hardware, filesystem, clock resolution, workload sizes, cold/warm
reopen conditions, barrier semantics, raw samples and cleanup outcome.
Repeat each workload on three independent roots and report separately.
Do not pool sessions to hide a trip.

| Stop for new work | Proposed observation under the writer lock |
| --- | --- |
| 128 cumulative attempts | Fully verify active and referenced history. Count each retained attempt once across hot and archived records. Reject duplicate or inconsistent identities. At 127 permit at most one further attempt if all other checks pass. |
| 8,388,608 active bytes | Record the verifier’s primary encoded length separately. Before registration require the projected encoded candidate plus worst remaining growth strictly below the cap. Include registration, approval, attempt, lifecycle, completion, audit, timing ledger, pending writes, temporary duplication and mandatory recovery/cleanup at peak coexistence. Count each allocation once. Unknown upper bounds stop. |
| 16 referenced segments | Count verified references from the active generation. Budget pending references and cleanup before publication. Never exceed 16. At 16 refuse new work. Orphans or missing references fail integrity first. |
| Startup verification greater than 2 s | Use the owner-held startup verifier’s monotonic interval around full active and referenced-history verification. Bind elapsed nanoseconds to installation, Supervisor, epoch and owner session. Reopen requires a new observation. Repeat full verification immediately before consume/create. |
| Durable commit p95 greater than 250 ms | Time serialized transaction entry through return of the final durability barrier with a monotonic clock. Include verified genesis and every successful state-changing publication including recovery. Sort retained installation samples in nanoseconds and select one-based rank ceil(95 × N / 100). No reset on reopen. Equality passes both time limits. |

Propose a Supervisor-only timing journal V1 with a 512-byte cap per entry,
the same scalar rules as above, installation, epoch and owner session,
commit sequence, operation, intent or outcome, elapsed nanoseconds on
success and corresponding state digest. Persist intent with the transaction
sequence, close after the barrier before further admission, and verify
continuity at restart. Separate timing-only writes to avoid recursion but
reserve their space. Record aborts outside the success population.
Never use the passive checker’s supplied p95 as product authority. Fence
uncertain outcomes, missing or empty samples, gaps, clock anomalies and
wrong sessions before comparing any number. Persist a verified trip for
the disposable identity across restart, without daemon reset. Preserve
only verified replay, inspection and cleanup under capacity pressure.
Trust failure always takes precedence.

**Evidence to request later.** Test small and maximum pairs, hot and
segmented stores, last-fitting/equal/over projections, restart at each
stop, interrupted intent, publication and sample closure, lost owner and
missing ordinary-open state with no creation or rewrite. Include a
20-sample rank check with one then two values above 250 ms. Label injected
durations as comparator tests. Label actual local timings and synthetic
size projections as engineering estimates. Where v2 lacks a real barrier,
ledger or custody representation, report that dimension as unavailable.
Never substitute a supplied p95 or projected byte count for a measurement.
Only a separately granted campaign on the exact selected engine and
installed tuple with independent review, APFS durability, interruption,
power-loss and recovery evidence could support installed claims.

## Open owner decisions

1. Which field sources, version assignments, caps, digest domains and
   signature profiles should proceed to schema review? Who authorizes the
   static descriptor and final reciprocal bindings before root admission?
2. Can later evidence keys be bound without changing the epoch? Which
   missing authorizations must fence each stage? Which identity changes
   require repeating C3b?
3. Which fresh engine, codec, genesis rules and barrier sequence should
   receive exact compatibility review? Should the peak reserve charge all
   temporary and ledger bytes to the active cap? What bounds cleanup?
4. Approve or revise the workload, repetitions, startup interval, sample
   lifetime, journal integrity and crash protocol, timing-only exclusion
   and persistent trip disposition. How is a trip preserved if the ledger
   cannot be written? Until resolved, refuse new work on uncertainty.
5. After proof A, which paired disposition should proceed? Require a
   separate decision before any byte freeze or implementation.

## Owner decisions — 2026-12-19

These decisions answer the five questions above and supersede the pending
approval language only within the stated scope. ADR-0038 and ADR-0045
remain Proposed. No bytes are frozen. C3c and installed state remain
BLOCKED on proof A and subsequent review.

1. **APPROVED for schema review.** Send the candidate schemas to review.
   See the [independent schema review](C3C_SCHEMA_REVIEW.md) for findings and proposed revisions.
   Authorization ownership follows [M7 §2](MILESTONE_7_DESIGN.md#2-resolve-bootstrap-and-authority-versions-together).
   Review must resolve the exact fields and signing points before any freeze.
2. **DEFERRED until after proof A.** Revisit later evidence keys, missing
   authorizations and identity changes that require repeating C3b.
3. **APPROVED for peak reserve.** Charge all temporary bytes and all
   timing-ledger bytes to the active cap. Engine, codec and genesis
   selection are **DEFERRED to compatibility review**.
4. **APPROVED for offline measurement.** Use the campaign as proposed
   above. Refuse new work on any uncertainty. Label results as local
   engineering estimates. They establish no installed APFS or power-loss
   evidence.
5. **DEFERRED until after proof A.** Decide the paired ADR disposition
   only after that evidence is available.

Planned order of follow-up work is schema review, then the offline
measurement campaign, then a deployment redesign study. This packet
records the decisions only.
