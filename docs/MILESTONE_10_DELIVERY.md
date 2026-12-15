# Milestone 10 — shortest credible path to the internal alpha

Offline delivery and planning **PASSED**.
Installed operation, live evidence and alpha admission **BLOCKED**.

**Recommendation.** Use the existing interactive rehearsal for feedback.
Spend the next engineering cycle on the feasibility of the execution
installation. Defer a separately installed simulator. A second set of
identities would require separate qualification and could resolve neither
of the two open questions below. No credible delivery date follows until
both have viable evidence plans.

## What an owner can try now

After [development setup](../README.md#development), run `pnpm rehearse`.
Wait for success and open the printed local file. Review the public
example, simulate approval, choose **Inspect outcome**, then compare
**Original record** with **Damaged copy**. The former shows a synthetic
result and unsigned preview. The latter must withhold the result.
Try cancelling a review before approval. No file import or real signing.

The command builds the protocol once, runs the [M8 integration checks](MILESTONE_8_INTEGRATION.md)
and [M9 separation checks](MILESTONE_9_PREPARATION.md), then generates
the existing [M3/M4 walkthrough](OFFLINE_RESULTS.md). These are separate
fixtures. The page does not display a new M8 run or prove its outcome.
A failed command can leave an older page in place. Never use the file's
presence as a success signal. No service, install or submitted code is run.

## Scope decision

| Option | What the owner learns | Disposition |
| --- | --- | --- |
| Existing offline walkthrough | Can I identify the proposed bytes, decline, and distinguish a synthetic result from refused recovery? | Use now for feedback. It cannot establish trusted native display or presence. |
| Separate installed simulation | How does native review feel on a particular signed simulation build? | Defer unless a specific native usability question justifies a second installation. [ADR-0051](adr/0051-separate-installed-simulation-authority.md) stays Proposed. No shared runtime switch or simulation key in an execution consumer. |
| Execution installation with launch disconnected during qualification | Can the intended roles protect registration and approval on the actual target? | Prioritize after prerequisites. Qualify inactive controls on the intended identities. Recheck every changed binary, entitlement and binding. No test grant, simulated decision or inactive build authorizes a later launch. |

This changes sequencing only. [ADR-0040](adr/0040-freeze-owner-only-internal-alpha-posture.md)
remains the acceptance contract. Keep one named Apple-silicon Mac, one
owner, one active attempt, one exact UTF-8 `main.mjs` up to 262,144 bytes,
bounded JSON and one fresh disposable Linux/arm64 guest per attempt.
Defer TypeScript, packages, the host parser as an admission gate, automatic
updates, restore, distribution and multi-user support. Keep the existing
fixed-store exception conditional. No production storage decision here.

## Two independent feasibility decisions

### A. Can the installation experiment be observed within its authority?

**BLOCKED** under the [E1 observation assessment](E1_OBSERVATION_FEASIBILITY.md).
The exact barrier is the difference between an empty final inventory and
evidence that nothing prohibited happened during the interval. A key
created and deleted between snapshots would evade the former. E1 excludes
Keychain operations. Adding the observer to a protected group changes the
authority being tested. File or process events cannot fill that gap.

**Next deliverable for the installation reviewer.** Start with the
[seven absence classes](E1_OFFLINE_HANDOFF.md) and try the key class first.
For each class identify the exact target, independent evidence source,
authority it requires, baseline, start and end boundaries, detectable gaps,
final readback and cleanup. Reject any source that changes the tested
membership or cannot distinguish absence from lost visibility. Require a
new documented mechanism before repeating the feasibility review.

- Keep E1-15 unchanged. A proposed prevention argument would have to rule
  out every writer and route over the entire interval, account for existing
  state and still satisfy final inventory. It would require a separate
  reviewed change to the evidence contract. No such proof exists here.
- If key coverage remains unknown, stop before rebuilding or signing.
  Escalate the experiment design for explicit disposition. A
  [container-only comparison](IDENTITY_DIAGNOSTIC_PROPOSAL.md) can at most
  eliminate a candidate under its own rules. It earns no positive E1 credit.
  Defer it unless early elimination changes a concrete implementation decision.
- Only after feasibility, reconcile the reviewed native revision, missing
  signed trees and incomplete entitlement digest. Obtain separate permission
  for signing and verify actual artifacts before completing the exact E1
  manifest for a distinct owner decision. Preserve positive self-controls,
  classified cross-denials, continuous coverage and cleanup. No grant exists.

### B. Can the right process be identified before authority is available?

**BLOCKED** independently of A. A matching signed executable alone cannot
distinguish the intended launch from another instance. Apply
[ADR-0049](adr/0049-park-c5b19-native-candidate.md) and the
[Gate 4R exit test](C5B19_GATE4R.md). Keep the current candidate parked.

**Next deliverable for the lifecycle reviewer.** Only consider a new
enforcement contract excluding alternate starts across all relevant domains
and lifetimes, or a design with an independently rooted parent that binds
the child before even lookup. For either, identify the first authority,
who enforces exclusivity before it, what survives parent loss and how
duplicate starts, inherited rights and ambiguous teardown fail closed.
Account for the process budget and any new privileged responsibility.
If neither case can be supported, return a deployment-model decision to
the owner before further native work. Do not repeat the old inventory.

A viable argument permits feasibility review only. Reopen affected specs
and ADRs, qualify sender and receiver custody, replay, ordinary operation,
loss and teardown under separate grants. Any replacement must meet the
same product lifecycle requirement. Passing A gives no credit here.

## Delivery order and exit tests

The two paper reviews can proceed independently. Stop each at its first
unresolved prerequisite. Do not sign a second profile to keep busy.

| Checkpoint | Required evidence before advancing |
| --- | --- |
| 1. Installation trust | After A, independently accept the complete C3b E1 evidence. Resolve ADR-0038 and ADR-0045 together at C3c and freeze descriptor, bootstrap, engine and limit vectors. Follow [M7](MILESTONE_7_DESIGN.md) for protected state, exclusive owner, keys, peer checks and recovery. Missing state must never bootstrap itself. |
| 2. Registered review | First qualify authenticated IPC and [disposable native signing](INSTALLATION_TRUST_READINESS.md#4-separate-later-evidence-gates) under separate grants. Require a further owner decision before installed no-guest integration with execution disabled. Use the signed CLI and private authenticated IPC. Commit the plan, roles, manifest, exact source and canonical input together. Verify that the native Broker independently fetches by locator, shows exact commitments and limits, cancels on focus loss and requires fresh presence. Deny replacement bytes, reuse for new authority and software-key fallback. Keep HTTP read-only. |
| 3. Governed execution | Require B and the ordered ADR-0040 fork, exact composition and separately authorized fixed benign guest gates. Reconcile earlier evidence against the exact candidate before reuse. Pin all runtime and guest bytes, limits and profile. Verify no ambient authority, loader or string code generation. Close lifecycle and independent absence evidence before joining the product. |
| 4. Owner acceptance | Reconcile all prior evidence by scope and requalify installation-specific controls on the exact signed candidate. Disposable and historical results cannot qualify the installation. Under separate authorization run the full ADR-0040 corpus including denials, transport, root/device, restoration, loss and replay. Verify one-use consumption, registration-ID-only execution, fresh guest, completion trailer last, teardown, durable result, owner-only content and bounded agent summary. Require independent acceptance of the exact build. |

Registration retries may produce a fresh registration. After attempt commit,
an exact retry following response loss must recover that same attempt
without a second launch.
A missing trailer or uncertain process absence must never yield success.
The five [store stops](MILESTONE_9_PREPARATION.md#3-minimum-installation-and-persistence-contract)
must block new work while preserving verified recovery. A successful demo
or benign guest alone closes none of these checkpoints.

**Next milestone recommendation.** Seek a concrete key-observation or
prevention argument and an independent launch-origin argument in parallel.
If neither has new evidence, make a deployment-model decision before
funding more native implementation. Keep M8 available for product feedback.
No installation, platform observation, authorization change or execution
is requested by this plan.

## Verification and review

[PR #437](https://github.com/Shrimpworks/capsule-corp/pull/437) merged at
`28e070903b8d75b75849627bfb9e1900016e8826`. Its tree matches the reviewed
`4a0337e`. Two local rehearsals passed and produced the same SHA-256
`e9d41f9127415fee22cc646f0b0029ad2f5aa762082081b9de1085c6e06174ae`.
This checks repeatability on this checkout only.

Fresh GPT-6.3 Astra High review **PASSED** on staged diff blob
`19c365d90ff841dbef77bca910643381a897dd38` against 28e0709.
The reviewer read source and logs. The author ran the checks and
compared the HTML hashes. After review the author clarified disposable
versus installed evidence, no-guest permissions and committed retry
semantics. No independent platform verification or user study is claimed.
