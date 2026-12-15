# Milestone 9 — installed no-guest alpha preparation

December 14, 2026 · Offline preparation **PASSED**
· Installation, signing and platform tests **BLOCKED**

**Recommendation.** Keep M8 as the usable offline rehearsal. Require a
separate simulation-only profile under [proposed ADR-0051](adr/0051-separate-installed-simulation-authority.md)
if an installed rehearsal is pursued. Do not put a mode switch on the
execution path. First determine whether the required evidence can be
obtained on the designated target without expanding its authority.

## 1. Baseline and reproducible check

[PR #436](https://github.com/Shrimpworks/capsule-corp/pull/436) merged at
`d30dc84dba44c31f72ea0fcfe1097298ba7f4d8b`. Main and the reviewed
`5d70919514a91c85255c92d89818e2989535a8ef` both resolved to tree
`d3b6959f9d9f545a2e618708caf0d5122092b46c`. Seven hosted checks passed,
nightly Go was skipped and no unresolved threads remained. The full
Go suite and `pnpm integration` passed again on that merged tree.

Run `pnpm simulation:boundary` after frozen install. The
[Go fixture](../internal/execution/registrationstate/simulation_boundary_test.go)
uses the existing planner on the public known answer. It calls no signer,
service, installed store or workload. It exercises three questions.

| Test | Evidence | Limit |
| --- | --- | --- |
| Separation | The execution verifier accepts the existing public envelope and rejects the unsigned simulation object. The simulated reader rejects that envelope and substitutions in every decision field. | The execution envelope is an independent known answer. The simulation comparison encodes the same fixed decision on both sides. No signature for simulation and no proof that two validly signed objects are mutually exclusive. |
| Recovery | Registered, consumed and completed images have separate generations. Reject missing, truncated, changed, stale and repeated transitions. Cross-check the M8 and V1 readers against foreign state. | One constructor creates the images and expected bytes. Independent assertions check the consumed decision, stable run ID and exact result. The generation survives in memory. A temporary copy exercises readers. No durable atomicity, authorization or rollback guarantee. |
| Admission | Apply the existing five-stop evaluator with synthetic inputs plus projected size, reserved completion growth, identity, peer, owner, review, presence and no-launch conditions. | Hypothetical facts only. There is no live readiness flag. A positive fixture can never authorize a session. |

The fixture's strings and JSON encoding are deliberately private to Go
tests. A changed key label is not a cryptographic negative control.
No simulation record enters M8, and M8 still uses its historical public
approval. The command dependency guard covers current Go commands only.

## 2. Component disposition

| Component | Can carry forward | Must remain isolated or be replaced |
| --- | --- | --- |
| [Proposal resolver](../packages/protocol/src/job-proposal-resolver.ts) | Closed fields, exact limits and byte commitments | Replace the fixture policy, profile and caller assumptions. A new registered simulation plan must bind its domain before approval. |
| [Registration component](../internal/execution/registrationstate/component.go) and [M6 validator](../internal/execution/registrationstate/custody_store_test.go) | Registration and validation semantics, refusal vectors, independent rechecking | Never import a test store, fixture role list or deterministic IDs. Review a pure validator with a distinct plan contract before product use. |
| [Broker projection](../internal/execution/brokerapproval/projection.go) | Independent locator fetch, escaped source, digest and length display | Require separate native simulation rendering and consent. Never issue a decision from the HTML walkthrough or enable an ineligible projection. |
| [Execution verifier](../internal/execution/approvalattempt/production_verifier.go) | Negative control for foreign bytes | No simulation key or new fallback in this verifier. Keep execution methods absent. |
| [Passive policy](../internal/execution/registrationstate/internal_alpha_fixed_store_policy.go) | Five threshold comparisons | Supply trusted measurements and persistent stop handling before use. The checker alone cannot confer admission. |
| [Lifecycle](../internal/execution/registeredlifecycle/component.go) and [completion](../internal/execution/completioncomposer/producer.go) | Ordering, recovery and audience test cases | Keep FakeBackend, execution attempts, transcript types and committed execution records out of the proposed simulation installation. Use a fixed simulation result only. |

**First reusable implementation candidate.** A bounded validator with
immutable copies and no key, clock, storage or I/O authority. Keep it in
tests until the new plan and independent binding source are frozen.
No existing component is approved for installation by this inventory.

## 3. Minimum installation and persistence contract

One named Apple-silicon development Mac, one owner, concurrency one.
Bound one exact UTF-8 main.mjs and canonical JSON to 262,144 bytes each.
No ambient files, guest, network, runtime, arbitrary paths or backend
choice. Enroll only the reviewed CLI, daemon, Broker, one-shot Coordinator
and Supervisor identities. Require signed manifests and exact on-disk
readback, approved profiles, sandbox, hardened runtime, absent debug
permissions, role-specific authenticated IPC and no shared writable
authority. No generic HTTP mutation endpoint. Reject replacement bytes
after registration and return only a locator to the CLI.

| Transition | Required durable invariant | Refusal or recovery |
| --- | --- | --- |
| Fresh bootstrap | Separately authorized, versioned enrollment with a nonreused installation and explicit predecessor disposition. Preserve the Coordinator/Supervisor split in [M7](MILESTONE_7_DESIGN.md). | Unknown state cannot be treated as fresh. Never create on ordinary open. |
| Ordinary open | Match descriptor, keys, epoch, owner session, private local APFS root, lock and generation. Verify all references and pending obligations before accepting work. | Missing, retired, mixed, substituted, unverified or duplicate state fences new work. No automatic repair, fallback or restore. |
| Register | Atomically publish fresh simulation locator, exact source, input, manifest, plan, bindings, limits and validity. Reserve worst-case remaining growth. | Refuse unknown sizes and excess limits. A submission retry may create a new registration. It cannot revive an earlier decision. |
| Review | Independent display and fresh presence. Preserve the exact signed simulation decision, verified role and replay identity. | Cancel on focus loss, timeout or failed verification. No software fallback. |
| Consume | Under one owner recheck trust, time, limits and registration. Publish the consumed nonce and unique simulation ID in one transaction. | If the outcome is unknown, fence and reopen. Retry by committed identity only. No second run. |
| Finish and inspect | Commit one synthetic result last. Bind the simulation ID, registration and evidence to the same installation and epoch. | Recheck the owner before disclosing content. Return only a labeled summary to the agent. Expiry cannot prevent committed recovery. |
| Retire | Close admissions, preserve replay history and settle cleanup before discarding disposable authority. | No promotion, shared keys, migration or recovery into an execution installation. |

Apply the [M7 stop policy](MILESTONE_7_DESIGN.md#3-store-compatibility-and-admission)
conservatively to retained simulation runs. Stop before a 129th, at 16
referenced segments or at 8 MiB active including projected growth. Startup
verification above two seconds or durable p95 above 250 ms stops admission.
Unknown measurements stop first. Account for the timing ledger, pending
writes and cleanup. The fixture also tests committed recovery at the run limit without fresh consent and refusal on loss of trust. A capacity stop preserves verified recovery and
inspection. A trust failure cannot be bypassed as a capacity stop.
The engine, measurement policy, trip latch, exact vectors and physical
durability remain undecided. Do not activate the fixed-file oracle.

## 4. M7 dependency disposition

| Dependency | Current decision | What would change it |
| --- | --- | --- |
| C3b artifact readiness | **BLOCKED**. The historical receipt has an incomplete entitlement digest and signed trees were removed. | New reviewed native packet, independent verification of inputs and separately authorized no-launch signing and custody. Never fill missing bytes from requested entitlements. |
| E1-15 observation | **BLOCKED**. Neither final visibility nor continuous independent coverage of key state is established within current exclusions. | Evidence covering every exact target and interval with scope, identity, loss detection, continuity and cleanup, or an explicitly reviewed replacement requirement. No implicit waiver. |
| E1 container comparison | **BLOCKED**. The [diagnostic](IDENTITY_DIAGNOSTIC_PROPOSAL.md) remains ungranted and supplies no positive E1 credit. | Full independently reviewed authorized E1 results, including all denials, cleanup and inventory. A changed tuple needs its own qualification. |
| C3c | **BLOCKED**. Keep ADR-0038 and ADR-0045 Proposed. The incomplete evidence disposition applies. | Resolve E1, then freeze descriptor, exact bootstrap and store vectors, owner and engine compatibility. Require explicit disposition before implementation. |
| Protected state, peers and Broker | **BLOCKED**. Test identities and supplied booleans do not qualify installed roles. | Separate grants and evidence for owner exclusion, key nonmembership, trusted launcher and peer checks, precise replay, crash recovery, presence and retention. |
| Simulation profile | **BLOCKED**. ADR-0051 is Proposed. | Approve the design, qualify its distinct installation tuple independently, verify mutually exclusive signed domains and replay across upgrade, then review the sealed build and a bounded session proposal. |

Do not substitute a passing experiment on the execution tuple for evidence
on the simulation tuple. The [E1 handoff](E1_OFFLINE_HANDOFF.md) and
[observation decision](E1_OBSERVATION_FEASIBILITY.md) remain controlling.
The [parked native candidate](adr/0049-park-c5b19-native-candidate.md)
does not block offline design and remains closed to runs.

**Next decision.** Assess whether owner value from native display and
presence justifies qualifying a second identity tuple. Until a decision,
continue using the offline workflow. The [ungranted draft](E1_MANIFEST_DRAFT.json)
remains unchanged. No authorization request is ready.

## Independent review

**PASSED** for offline preparation against d30dc84. Fresh GPT-6.3 Astra
High reviewed staged diff blob `6f03e46074f1ae64da7dde984bb14e76078f0ec6`.
It identified a shared constructor in the recovery oracle. Added independent
checks for the consumed decision, nonce, stable simulation ID and literal
completion label. Also rechecked owner, identity, peer and no-launch
conditions on recovery. Fresh GPT-6.2 Sol High reviewed those changes in
`9ad7cd9818680b16d3d61ba81a3840dc07e49e0c`. Reviewers read source. The
author ran the offline tests and repeated the focused race check three
times. No review or test changes installed eligibility.
