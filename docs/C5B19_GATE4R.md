# Gate 4R — separate launch authority from teardown evidence

December 14, 2026 · Capsule maintainer decision packet · base 6ac9a8b

R1–R4 **PASSED** for offline analysis. R5 **PASSED** for paper review. Gate 4 planning
**IN_PROGRESS — TRENDING_GOOD**. R6 adoption, Gate 4B/4C and live work
**BLOCKED**. No ADR, threat model, gate acceptance or permission changes.

**Recommendation for R6.** Preserve the XPC baseline. Prioritize one
documentary test of OS-enforced exclusive launch. The fallback is a
trusted parent that can prove its own origin and bind a particular child
before authority. Neither qualifies today. Park native selection if both
lack a documented root. R4 records the passive comparison. Resume
trace work only for an identified coverage gap. No new native experiment is proposed for approval.

## R1. What each requirement protects

The [original fault](adr/0047-prepare-teardown-obligation-before-launch.md)
was storage publication delaying teardown. The narrower question is whether
a pending write can prevent an already authorized, prepared and exactly
owned stop. The prerequisites in that sentence can be modeled as inputs
to a calculation. Every actual invocation still has to establish them.

| Requirement and source | Failure prevented | Minimum offline evidence | Before native reliance |
| --- | --- | --- | --- |
| [Release and roles](C5B19_GATE2_SUCCESSOR.md#role-enforcement) | Same-user substitution, stale image, duplicate login | Change origin while holding approved bytes fixed | Prove exact protected release, epoch, environment and all six launcher/responsible pairs including exec. Reject alternate shell or second harness even before consent. |
| [Activation and authentication](C5B19_GATE1_CUSTODIAN.md#4-original-instance-only) | Wrong first caller, restart, peer swap or disclosure | Compare original, forwarded and lost-session histories | One named activation, original anonymous listener, no retry. Authenticate actual sender and intended recipient on each delivery, including endpoint and nonce. Prove both P records at 4, live continuity and verifier transition. |
| [Independent spend](C5B19_GATE1_CUSTODIAN.md#2-independent-consumption-before-transfer) | Replay after crash or restored disk | Mutate serial, epoch, time and receipt | Trusted local ceremony, exact station request and signed decision, independent irreversible register before signing, local spend before transfer. No cloned memory, uncertain time or regrant. |
| [Confinement and handoff](C5B19_GATE2_SUCCESSOR.md#closed-exchange) | Unauthorized writers, blocked cleanup or false evidence | Vary scope, phase, copies and inherited descriptors | Store-only worker access, eight validated writers plus bookmark at 6, disposal and barrier through 9/10 before spawn. Only prescribed handles pass. No service rights in descendants or fixture store access. |
| [Preparation and custody](adr/0047-prepare-teardown-obligation-before-launch.md) | Orphan, wrong target or start after cancel | Unknown preparation denies creation. Lost custody denies signal. | Durable obligation before target creation, publish identity before start. Supervisor alone owns one exact child, one signal-attempt latch, one pending operation maximum and exclusive wait. No capacity release before durable join. |
| [Runtime and timing](C5B19_GATE2_IMPLEMENTATION_PACKET.md) | Hidden waiter, callback, lock or changed clock conceals late stop | Compare action, force, exact absence and settlement separately | Resolve initializers, loader, limits, four weak edges, runtime wait and signal paths. Continuous ticks include sleep. Exact same-child terminal wait only. |
| [Retirement](C5B19_GATE1_CUSTODIAN.md#5-retirement-and-readback) | Mutable snapshot, replayed result or reset budget | Refuse loss, missing closure, expiry and unauthorized replacement | Clean reap, shutdown, finalization and writer closure. Consume readback nonce once. Eleven ordered non-aliased read-only descriptors at 8. Nine continuous seconds from final closure through verification, including replacement. |
| [Product enrollment](adr/0012-installation-trust-domain-and-epochs.md) and [approval](adr/0011-supervisor-registered-plans-and-one-use-attempts.md) | Compromised daemon substitutes plan or resets authority | Reason about enrolled identities and registration only | Separate product gates for installation, trusted approval, recovery, guest and backend. No inference from test keys, paper witness or a benign child. |

This groups the [full negative matrix](C5B19_GATE2_SUCCESSOR.md#qualification-and-removal).
Every original row, profile and restoration obligation remains binding.
[Gate 3 v2](C5B19_GATE3_V2_HANDOFF.md) established simulated histories,
including 2,048 close/reap combinations. It did not measure a scheduler.

## R2. Who may authorize what?

Use the [same-user and compromised-daemon threat model](security/THREAT_MODEL.md).
Treat the OS, protected administration and independent witness as distinct
assumptions within the experiment. A trusted administrator choosing a
file does not identify the running invocation.

| Step | Source of authority | Recipient and limit | Stop condition |
| --- | --- | --- | --- |
| Enroll | Administrator fixes experiment epoch, binaries, jobs and independent pins | OS may admit only the intended role graph | Unknown job exclusion or competing session stops qualification before lookup. |
| Initiate | Authenticated local owner login plus OS binding to that invocation | Original harness alone may begin preflight | **BLOCKED**. Matching image, UID and nonce do not prove origin. |
| Establish session | Both original peers verify independent observations | Custodian and harness bind session, release, case and process records | **BLOCKED** independently on exact message-bound token evidence. No station request on ambiguity. |
| Spend | Independent station checks owner's exact decision, spends then signs | Both original peers independently verify the response. Custodian durably records spend before one bounded handoff | Loss burns the opportunity. No recovery from a restored local copy. |
| Create | Verified and consumed authorization, completed handoff and separately confirmed preparation | Supervisor alone may create the one fixed target. Actual custody is observed after creation. | An uncertain commit or incomplete handoff forbids creation. The cleanup obligation grants no right to execute. |
| Start | Same attempt, exact live custody, confirmed identity publication and open start gate within budget | Supervisor may release start once | Stop latch, late success, uncertainty or expiry prevents start. |
| Stop | Prepared cleanup obligation plus current exact custody | Supervisor alone may stop and reap that target. Worker reports storage outcomes only. | No signal on lost custody. Storage uncertainty cannot revoke independently proven cleanup or authorize a new start. No signal retry on lost response. |
| Verify | Original custodian retires after exact closure | Verifier reads the fixed snapshot within the original budget | Missing proof prevents a result. No service dependency during custody. |

**Product boundary.** An enrolled installation and active epoch constrain
the Supervisor. The daemon proposes, the Supervisor registers immutable
bytes, the [Broker](adr/0043-freeze-broker-rendering-and-approval-verification.md)
renders that registration and obtains one-use approval. Execution accepts
the registration ID alone. The Supervisor consumes the grant and creates
the attempt atomically before effects. Neither daemon nor Broker acquires
lifecycle control. The [proposed setup coordinator](adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
and [proposed authority epochs](adr/0045-select-versioned-supervisor-authority-epochs.md)
are not accepted per-launch trust roots. The witness is experiment-only.

**Selection test.** Swap which of two genuine, distinguishable tasks was
intended without changing arrival order. A receiver needs an independent
mapping from intent to task. A first connection, lock or fresh key cannot
supply it. The [previous counterexample](C5B19_ADMISSION_REVIEW.md) also
applies if a perfect Mach sender token is available.

## R3. Four alternatives under the same criteria

Mandatory checks are authorized origin and same-user denial, one-use
spend, sole Supervisor control, evidence integrity and storage-independent
stop. All four must keep the latter four controls from R1. None earns
credit for untested enforcement. No cost advantage offsets a missing check.

| Option | Origin and same-user challenge | Effect on other mandatory guarantees | Platform, cost and reuse | Disposition |
| --- | --- | --- | --- | --- |
| A. OS exclusion | Require an enforced exhaustive job set before entry through retirement. Show why another job with identical images cannot run. | Leaves spend, lifecycle, custody and stop design intact. Exact P and destination binding remain separate blockers. | Most reuse, macOS-specific. [Reviewed controls](C5B19_CONTROLLED_LAUNCH.md) protect files and constrain images without establishing exclusivity. | First evidence request only. Stop absent a documented restriction covering user jobs, reload, domains and duplicates. |
| B. Trusted parent | Require independently enrolled, exclusively initiated parent and OS-bound creation of one exact harness. Challenge a second parent and a transferred handoff. | Preserve witness and original peers. Parent gains no approval, store or lifecycle powers, cannot wait on the fixture or sit on the stop path. Reprove inherited rights and parent loss. | Concept portable, OS proofs specific. Changes ancestry, authority and process budget. No current parent demonstrated. | Fallback only if an existing authority independently satisfies the root test. Reject recursion or a new implicit helper. |
| C. Supervisor admission | The experiment harness starts the Supervisor after preflight. Asking it to vouch for that launch is circular. | Moving it earlier changes spend ordering and sole custody assumptions. Self-enrollment would collapse independent authorization. | Reorders the tree and needs an ADR. Product registration remains useful in its own scope. | Exclude as an independent origin solution for this topology. |
| D. Capability admission | A copied bearer or first claimant can win. Require prior issuer authentication, task binding, non-transferability and revocation. | Keep independent irreversible spend. A new right affects disposal and receiver custody. Never consult an issuer during stop. | Portable concept, platform-specific delivery. Adds enrollment and replay state. | Supplement to A or B only. It cannot choose the initial recipient unaided. |

**Exit test.** For A require a named enforcement point, owner, exact
scope and lifetime, and a documented refusal for each alternate origin.
For B require the same for the parent plus a protected child binding
before any lookup, key use, witness interaction or reservation. A code
signature or job inventory alone fails. Reconsider only on new evidence.
If neither packet exists, stop native work. Even a positive answer must
still clear the [sender and receiver comparison](C5B19_ADMISSION_REVIEW.md),
runtime and every Gate 2 row. No Mach rewrite is warranted by origin alone.

## R4. Isolate the engineering question

**Select passive traces only.** Compare fixed synthetic records with no
clock, process, service, external identity, key, file grant or guest.
This can falsify a proposed timing classification and expose a modeled
dependency. It cannot show that a real observer runs on time, that a
native stop is independent, or that a machine is safe. Do not relabel a
reduced native run as passive. A disposable host would still need a
trusted initiator, containment, evidence custody and a reviewed plan.

[Clock contract](C5B19_BENIGN_TEARDOWN_EXPERIMENT_PLAN.md#clock-and-observation-contract).
Use milliseconds relative to a synthetic origin. Assume confirmed
preparation, continuous exact custody, one pending identity write and
a child held before start. Cancellation at 100 supplies the action.
There is no wall anchor. Force and authoritative absence are separate.
The following examples test only the two inclusive latency inequalities
and whether absence strictly precedes settlement. Settlement means
control applies the matched reply (control event kind 8 in the
[implementation packet](C5B19_GATE2_IMPLEMENTATION_PACKET.md)).
Worker outcome kind 27, reply availability and reply application are
distinct. For example, outcome at 700, availability at 800, absence
at 900 and application at 1200 leave the write logically pending at
absence. This says nothing about physical I/O still being in progress.

| Synthetic case | Force | Absence | Settlement | Expected interpretation |
| --- | ---: | ---: | ---: | --- |
| Both bounds equal | 300 | 1300 | 1600 | Both within bounds, absence before settlement |
| Action late only | 301 | 1301 | 1600 | Reject despite 1000 from force |
| Force late only | 299 | 1300 | 1600 | Reject despite 1200 from action |
| Settled first | 300 | 900 | 800 | Timely, no demonstration of progress while pending at absence |
| Wait for settlement | 1600 | 1650 | 1600 | Reject despite prompt post-settlement absence |
| Alarm or missing wait | 300 | unknown | 1600 | No timing pass |

**Independent arithmetic check.** For each row evaluate
`0 <= absence - force <= 1000`, `0 <= absence - 100 <= 1200` and
`absence < settlement` separately. Missing absence is unscored.
All six matched. In a separate sensitivity check vary reply availability over
200, 300, 800, 1200, 1300 and 1600 ms. Keep action at 100 and absence
600 ms after force. Model immediate control application when available,
so the application timestamps here equal availability by assumption.
Compare fixed force at 300 with deliberately waiting until the later of
300 and reply application. The fixed model meets
both inequalities in six cases. The waiting model meets both in two,
although all six meet the force bound. At 800 the waiting model reaches
absence at 1400, or 1300 after action. Timely absence before settlement
occurs in three fixed cases and zero waiting cases. Equal timestamps
alone cannot prove order. Preserve control sequence for ties. These are invented numbers for arithmetic only,
without setup, callback or other qualification checks.

**Avoid duplicate fixtures.** The pinned [archive tests](https://github.com/Shrimpworks/capsule-experiments/blob/443cb17a2dad55d8ba6070bc013ca46fb606a993/experiments/typed-guest-transport-c5b19-custody-v2/tests/model_test.go)
already vary timing boundaries (641–661), delay and pending state
(975–1015), reply order, restart and repeated signal (1088–1129).
The [Gate 3 v2 handoff](C5B19_GATE3_V2_HANDOFF.md#what-was-exercised)
records 125 simulated histories. The [D3 report](C5B19_D3_MORNING_REPORT.md) records cancellation with
absence while publication was pending. This was a source comparison,
without rerunning the archive. One ordering cannot prove causation.
No new harness is justified by these examples. Require an uncovered
failure case before any separate archive proposal. Unknown preparation,
lost custody, late publication after cancellation and loss of Supervisor
lifetime must respectively prevent creation, prevent signal, keep start
closed and require recovery. Never infer completion from timely absence.

**Boundary for any later native proposal.** Require a named owned isolated
environment, fixed benign bytes and inputs, no guest or network, exact
role and descriptor inventory, bounded lifetime and cleanup, trusted
time, independent evidence and explicit abort on any unexpected right,
activation, loss or missed bound. No implementation or run permission.
Preserve [ordinary-first qualification](C5B19_GATE4_V2_PLAN.md), separate
diagnostic review and the first authorized normal zero-delay limit.
No direct jump to delayed cases. Changes to authority require owner
decision and scoped Gates 1–2 review, any necessary ADR including
[ADR-0048](adr/0048-separate-c5b19-evidence-custody.md) for changed
custody, and affected Gate 3 replay. Preserve the existing archive.

## R5. Independent challenge and R6 handoff

One fresh GPT-6.3 Astra High reviewer **PASSED** the documentary
decision with non-blocking follow-ups on the draft at SHA-256
`971d91477f4f71b90b274b711213826930eaebc793859c1d5d29b7c3bcb666e3`.
The reviewer upheld the option ordering and six timing examples.
After review the author separated creation, start and cleanup, clarified
both peers' witness checks, distinguished control settlement from worker
outcome, specified unauthorized replacement, cited the history count
and added the paired arithmetic check. No second review of those edits
or independent platform validation is claimed.

**R6 decision requested from the maintainer.** Keep the current design
frozen and park the native candidate until new evidence meets A or B.
The reviewed documents currently establish neither. Reopen on a specific
enforcement contract or independently rooted parent design, not a repeat
of the same inventory. Evidence of origin allows feasibility review only.
Adoption, implementation, installation and live grants remain separate.
