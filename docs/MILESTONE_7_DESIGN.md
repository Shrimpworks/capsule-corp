# Milestone 7 — offline installation and trust design

December 14, 2026 · Design **PASSED** against fbd8985.
Installed evidence, C3c disposition, product wiring and Milestone 7
acceptance **BLOCKED**. Only the custody principle is adopted.

**Maintainer decision.** Adopt the atomic custody rule
in [ADR-0050](adr/0050-retain-canonical-inline-input.md) as a design
constraint. Keep the private test image out of the product. Adopt neither
the installed format nor a new IPC method on this evidence. The next
platform evidence question is the [E1 proposal](E1_AUTHORIZATION_PROPOSAL.md).
An ADR decision never grants permission for that experiment.

## 1. ADR-0050 adoption review

[Milestone 6](OFFLINE_INPUT_CUSTODY.md) exercised two known answers,
one serial owner and one public signature. It demonstrated exact input and
source recovery after reopen, rejection of paired loss with stale commitments,
and unchanged committed replay. It did not test an installed writer, user
content, storage rollback, arbitrary jobs, power loss or traffic at capacity.

| Option | Assessment | Recommendation |
| --- | --- | --- |
| Same transaction | One generation owns plan, role bindings, registration, manifest, source and canonical input. Reopen can reject partial state before selection. Increases retention and write amplification. | Select the invariant. Measure the encoded cost before selecting an engine. |
| Separate sealed content reference | Could reduce rewriting large payloads. Requires independent admission, immutable identity, atomic publication, liveness through recovery and orphan accounting. | Revisit only if the single-generation budget fails. No fallback at runtime. |
| Resupply by caller or reconstruct from digest | The digest identifies bytes but cannot produce them. Resupply reopens authority at attempt time and makes recovery depend on another party. | Reject. No path, picker, host reference or replacement bytes at execution. |

The adopted principle in ADR-0050 is “one registration owns one
verified source and canonical input pair for its full referenced lifetime.”
The registration update publishes all fields or none. Response loss
does not imply abort. Submission retry may issue another registration.
Approval consumption and attempt creation are one later transaction.
Attempt-ID lookup verifies the consumed approval and registration in the
same generation before returning immutable bytes to the Supervisor alone.
Expiry prevents new admissions. It must not prevent already committed
replay, reconciliation or cleanup. Resolve unknown custody by fencing,
never by issuing another attempt.

**Audience and retention.** The submitting daemon already handles its
proposal. The Supervisor returns a PlanRegistration of at most 4,096
bytes to the daemon. The daemon returns only the 16-byte locator to
the CLI. Neither reply grants content retrieval. Preserve [ADR-0043](adr/0043-freeze-broker-rendering-and-approval-verification.md)
source display, input digest, byte count and explicit values-unavailable
warning. Never claim approval of displayed input values. No payload in
the agent summary, logs, shared group or evidence exports. Keep referenced
bytes through recovery. No eviction, automatic restore, implicit migration,
secure deletion promise or retention of non-disposable user data. If
value inspection is required, stop for a separate Broker contract decision.
A signed receipt still requires [ADR-0015](adr/0015-supervisor-transcripts-and-composed-receipts.md).

## 2. Resolve bootstrap and authority versions together

**Recommended C3c outcome if C3b succeeds.** Amend
[ADR-0038](adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
to preserve its ceremony and replace its historic stable IDs, fixed
group names and fixed-v1 assumption. Bind those fields through the complete
[ADR-0045](adr/0045-select-versioned-supervisor-authority-epochs.md)
authority tuple. Keep ADR-0045 as the preferred candidate subject to
exact descriptor and state-engine vectors. A passing E1 is necessary,
insufficient by itself. Keep both Proposed until C3c review. If identities
cannot separate, stop this candidate. Do not rotate only the profile.

| Binding | Proposed rule and refusal |
| --- | --- |
| Authority scope | Initial installation has nonzero installation ID, authority sequence one, explicit predecessor absence and reason. Legacy residue is never epoch zero. Require exactly +1 and the prior digest on a future transition. Release version and installation trust epoch remain separate. |
| Role identity | Bind the versioned Supervisor and Coordinator, Team/channel, explicit App IDs, bundle and signing IDs, allowed code hashes, entitlement and profile digests, UUID, hardened runtime, peer requirements, LaunchAgent label and bundle-relative program. Require exact private-container association via platform API. Never sign a live path. |
| Names and keys | Bind the complete versioned IPC-only App Group and service, separate root, anchor and evidence groups, key authorization digests, request/record schemas and independent release/trust references. No mixed suffixes, implicit groups, shared state or wildcard peers. |
| Engine | Bind immutable engine ID, state schema and version, genesis construction rules, owner-lock mechanism, capacity policy, payload encoding and create/open/transition disposition. Fail before opening a mismatched engine. No heuristic reader or V0 digest backfill. |

**Digest construction order for C3c.** Freeze component, method, schema,
policy and engine identities first. Compute a descriptor over immutable
inputs only. Bind that digest in the authority epoch and both signed
bootstrap payloads. Never include a record's own digest in its preimage.
Keep later observed root/owner identities, actual genesis digest and
retained request digests in the signed final record. For reciprocal references, propose
committing the release and trust candidate payloads without reverse
links first. Bind those component commitments and the descriptor in
the authority epoch. Then sign the final release and trust bindings
over the candidate commitments and authority-epoch digest. Recompute
both directions at open. This requires explicit schema review before
freezing bytes and cannot reinterpret a current object. Reject circular dependencies and
unspecified placeholders. Require independent exact-byte vectors for
every cross-reference before adoption.

Separate the signed static descriptor from subsequent key bindings.
Preflight verifies the descriptor, including required key purposes,
groups and creation policy. It cannot commit to a future public key.
Only after service enablement and fresh presence may the Coordinator
create the installation-root key. Bind the resulting public authorization
to the verified descriptor in the signed request and verify continuity
through the final record and anchor. Bind other generated authorizations
only when available. C3c vectors must fix each signing point and reject
premature, missing or substituted bindings before dependent effects.

### Bootstrap and recovery state table

These are proposed future transitions, all with attempts disabled.
E1 exercises none of them.

| State | Sole permitted advance | Failure or replay |
| --- | --- | --- |
| Unenrolled | Prove legacy service and process absent without accessing legacy state. Verify signed static descriptor, enabled versioned Supervisor and exact peers. The app may request setup. Only the Coordinator obtains fresh presence, creates the nonexportable root key and signs a closed request. | No ordinary startup creation. Unknown prior state stops. |
| Request admitted | Supervisor validates purpose, audience, identity, expected UID, 32-byte nonce and initial window of at most five minutes. Journal the exact request before creation. | Before durable admission, expiry refuses. Afterwards resume only identical canonical payload and nonce. Equivalent signatures cannot replace retained bytes. |
| Preparing | Supervisor alone creates private staging and owner, takes the exclusive nonblocking owner lock, verifies attempts-disabled genesis and persists publication intent. | Require descriptor-relative no-follow checks, exclusive publication, sync and readback per ADR-0038. Missing root after publication intent requires repair. |
| Published | Supervisor returns a bounded observation. Coordinator verifies and signs the final record. Supervisor retains it and a create-only anchor. Complete the pending journal only after both read back exactly. | Response loss replays retained envelopes. No second key, owner, record or store. Any uncertain side effect fences. |
| Ordinary open | Match anchor and root record, recheck private parent, root, owner and owner session, then open the named engine without creation and verify all referenced history. | Recheck root and lock identities before store use. Reject substitution, bad links, wrong owner, extra files, mixed generations and unverified state. No ordinary normalization or repair. |
| Retiring | Disable new admissions, reconcile live obligations and preserve non-reuse and evidence. A changed tuple requires a separately reviewed forward transition. | No restore activation. Lost live state retires the identity. No authority resurrection, silent reset or cleanup inferred from loss. |

## 3. Store compatibility and admission

The proposed fixed-v1 bootstrap cannot silently create the v2 archive
oracle or the M6 test image. Recommend a **new, explicitly versioned,
fresh-genesis-only candidate** using the verified v2 ownership, history
and lookup requirements plus atomic custody. Never interpret a successful
old decode as migration. A future transition must preserve grants, attempts,
quarantine, cleanup debt, replay history and exact referenced bytes or
refuse. C3c must name exact bytes and digest before C6a implementation.

Use one local APFS owner and one active attempt. Follow the
[existing checker](INTERNAL_ALPHA_FIXED_STORE_STOP_POLICY.md). Verify
the entire store at startup and again under the same owner immediately
before consume/create. Unknown state always wins over numeric capacity.
Re-evaluate under the writer lock. Keep historical lookup and recovery
available under a capacity stop without granting new authority.

| Dimension | Admission rule for new work |
| --- | --- |
| Retained attempts | Count hot and archived once. At 128 stop. With 127 a final admissible attempt can reach 128. No 129th. |
| Active bytes | Stop at 8,388,608. Preflight the encoded candidate plus reserved growth strictly below that limit. |
| Referenced segments | At 16 stop. Budget new references and outstanding cleanup before further work. |
| Startup verification | Exactly 2 seconds passes. Longer, missing or wrong-session evidence stops. |
| Durable commit p95 | Exactly 250 ms passes. Greater or unavailable evidence stops. |

**Proposed measurement policy for review.** The Supervisor measures
monotonic time from entry into the serialized durable transaction through
the final durability barrier. Measure all state-changing publications,
including recovery. Record aborted or uncertain writes separately and
fence unknown outcomes. Use nearest rank (ceiling of 0.95 × N) over
the current installation's retained successful samples, including
verified genesis for the first sample. No empty window, session reset
or caller-supplied latency. Journal measurement intent with the commit
sequence. Close the sample after the barrier before further admission.
Keep timing-only bookkeeping separate from measured authority commits
to avoid recursion. Any lost sample, gap or unverified history stops.
Budget the ledger itself. Require fault tests for every interruption
and an owner-approved instrumentation format before implementation.
Latch a verified threshold trip across restart for this disposable
identity. No daemon reset. This is stricter than the passive checker
and needs an explicit decision.

**Capacity calculation.** The 11,799-byte M6 snapshot is a small known
answer. At the transport maxima, 16 raw source/input pairs alone reach
8 MiB. In the test JSON representation each 262,144-byte field requires
349,528 base64 bytes. Twelve such pairs consume 8,388,672 bytes before
any metadata. Even eleven pairs are no promise of fit. Before registration
reserve exact encoded growth for registration, approval, attempt,
lifecycle, completion, audit, timing and mandatory recovery writes.
Reject if any upper bound is unknown or the reserve cannot be honored.
Do not clamp user limits. Test last-fitting, equal, over-limit, aborted
and interrupted transactions plus restart after each stop.

## 4. Transport and approval compatibility

Keep the frozen [CLI adapter](adr/0044-select-private-xpc-internal-alpha-cli-adapter.md)
and [Supervisor methods](adr/0029-select-authenticated-local-ipc-topology.md)
unchanged. The CLI requires a versioned installation profile outside I0.
Authenticate direction, role, service, purpose, audience, session, active
installation and epoch before application effects. Reject invalid headers
and exhausted slots before body copy. Diagnostic HTTP remains read-only.

| Surface | Candidate disposition |
| --- | --- |
| CLI to daemon | One strict proposal up to 2,097,152 bytes, four admitted, 8,388,608 aggregate, 10 s. Reply is only a nonzero 16-byte registration locator. |
| Daemon to Supervisor | A future distinct registration method adds only the canonical input field. Existing V0 stays at 328,337 application bytes. Candidate bound 590,481 before framing. No replacement parameters at execution. |
| Broker to Supervisor | Re-fetch by 16-byte locator. Existing reply cap 332,433, 2 s. Show exact escaped source, commitments, profile, limits, expiry and warnings. No caller display strings. |
| Approval and attempt | Existing 528-byte approval and 32-byte attempt request maxima. Preserve five-second admission deadlines and replay rules. Only the Supervisor consumes the grant and issues an attempt. |

Keep four connections per service, one in flight per connection, eight
Supervisor requests total and zero application backlog. Charge the
actual application bytes against 2,626,696 before copying. Four maximum
candidate registrations cost 2,361,924 bytes, leaving 264,772. Eight
would exceed the byte budget even if count alone allowed them. Do not
raise the cap or permit V0 downgrade. Propose retaining the five-second
registration deadline subject to verification. A missed deadline or
lost reply does not prove abort. Hold slots until actual completion or
fenced recovery. Require generated field-authority vectors, independent
cross-language decoding, cap-plus-one, mixed-method saturation and
cancellation tests before any method change.

Only a separately enrolled native Broker may use a fresh, nonreused
LAContext and protected approval key after independent same-byte review.
Bind purpose `capsule.plan.approve` and audience `capsule.execution-supervisor`.
Invalidate the context after every outcome, including success.
Cancel on focus loss, replacement, expiry, context failure or owner
refusal. Require exact key purpose, installation, epoch, grant lifetime,
nonce, plan and registration checks. No software fallback. Require
[the signing evidence gate](BROKER_LIVE_SIGNING_EVIDENCE_BRIEF.md)
before connecting the protected owner. Browser practice stays ineligible.

## 5. Offline decision checks

These are worked design cases, not observations of an installed system.
Retain them as acceptance criteria for the future versioned contracts.

| Change to a valid case | Required decision |
| --- | --- |
| Same approved plan, different 118-byte input | Refuse before registration publication. Never select by length alone. |
| Existing V0 registration lacks input | No attempt under the successor. Issue a fresh registration with complete custody and require a new approval. |
| Exact committed attempt after expiry or a capacity stop | Return the original binding for recovery. Do not run admission or create a new attempt. |
| Bootstrap replay with equivalent signature, same canonical payload and nonce | Resume the existing transaction. Keep the first received envelope. |
| Same Team, different allowed code hash set, old group, missing owner or changed engine | Refuse ordinary open. Repair cannot adopt the new tuple. |
| Current root with prior anchor or missing publication target after intent | Fence without creation. Require a separate recovery decision. |
| Unknown segment plus 128 retained attempts | Unknown state wins. A known threshold cannot explain away corruption. |
| 19 measured commits at 250 ms and one at 251 ms | Rank 19 of 20 equals 250 ms. Two at 251 ms would trip the proposed latch. |
| Registration, evidence or service from a different epoch | Reject before body effects. A signature cannot repair the binding. |
| Focus loss after render or unsupported key access | Cancel, invalidate the context and require fresh review. Never substitute a software key. |

## 6. What can advance

1. Maintainer adopted the scoped ADR-0050 principle on December 14.
   No platform permission is implied.
2. Complete the E1 run manifest and obtain a distinct explicit decision.
   A refused or uncertain observation keeps affected work blocked.
3. After independently reviewed E1 evidence, decide ADRs 0038 and 0045
   together at C3c. Freeze descriptor, bootstrap, engine and limit vectors.
   Return any unresolved authority gap for revision before C6a.
4. Separately authorize protected state, peer and key evidence in the
   [preparation order](INSTALLATION_TRUST_READINESS.md). Only then
   consider an installed no-guest integration. C5b19 remains parked
   under [ADR-0049](adr/0049-park-c5b19-native-candidate.md). Neither
   E1 nor a working Broker qualifies a guest or platform teardown.

## Review record

Offline author review **PASSED** for the design and proposal only.
Compared identities and reference digests against the frozen packet,
checked all 14 proposed case IDs in order and the E1-13 exclusion,
recomputed capacity examples and checked local link paths. The pinned
Go 1.26.12 CI suite and 314 Node tests passed. The separate full Go lint
audit retains 50 existing revive findings. No independent platform
validation is claimed.

Independent review **PASSED** on December 14, 2026. Fresh GPT-6.3
Astra High reviewed the design, proposal and principle-only adoption
(staged diff from fbd8985, Git blob 6de32e52b2b28aeb26a7eeafb17e8e0e4f247500).
It checked the frozen contracts, identities, case order, exclusions,
arithmetic and links. Author follow-up clarified the daemon and CLI
replies and separated static preflight from generated key bindings.
The subsequent [manifest reconciliation](E1_READINESS.md) is author
work. The review covered no archive revalidation or platform behavior.
