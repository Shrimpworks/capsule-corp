# C5b19 Gate 4 plan for the offline successor

December 14, 2026. Owner is the Capsule maintainer.
[Gate 4R](C5B19_GATE4R.md) **PASSED** through owner acceptance.
[ADR-0049](adr/0049-park-c5b19-native-candidate.md) parks this native
candidate. The remaining plan records conditional requirements only.
Native qualification is **BLOCKED**. [Gate 3 v2](C5B19_GATE3_V2_HANDOFF.md)
**PASSED** for the simulated implementation at
[443cb17](https://github.com/Shrimpworks/capsule-experiments/tree/443cb17a2dad55d8ba6070bc013ca46fb606a993/experiments/typed-guest-transport-c5b19-custody-v2).
**BLOCKED** for Gate 4B and 4C acceptance, installation, operational keys,
live execution and product admission. This plan grants no such authority.

## First decision — can the exact launch model work?

The [read-only investigation](C5B19_LAUNCH_IDENTITY_RESEARCH.md)
**PASSED** for the static comparison. The exact mapping remains **BLOCKED**.
Resolve job origin and message identity before proposing a native candidate.
The [controlled deployment and XPC comparison](C5B19_CONTROLLED_LAUNCH.md)
identifies the remaining decisions before message 1 and at message 4.
The [independent admission review](C5B19_ADMISSION_REVIEW.md) **PASSED**
for the paper comparison. Keep the XPC baseline. Require evidence of
launch origin before considering transport changes.

Neither exclusive launch nor an independently trusted initiating parent
has been established. No change to the frozen gates or live authority.
The baseline below retains the signed launch constraints in the
[reviewed specification](https://github.com/Shrimpworks/capsule-corp/blob/b1cf21853de968e73290653494f4a593a7ff8496/docs/C5B19_GATE2_SUCCESSOR.md#role-enforcement).
A single mismatch in how the platform identifies a launcher across exec
can make the candidate ineligible before any runtime work. Resolve this
question before investing in signing, installation or a native adapter.

All six rows below are **BLOCKED** for platform evidence. These are
the required identities from Gate 2. They describe the hypothesis to
check against the [platform constraint contract](https://developer.apple.com/documentation/security/defining-launch-environment-and-library-constraints)
and the pinned SDK. For each row retain a precise source reference,
self and library constraints, applicable parent PID and birth continuity,
and the result of each later authorized negative test.

| Image | Required launcher / responsible image | Question to resolve | Negative case |
| --- | --- | --- | --- |
| Interpreter | launchd / launchd | Can provenance be confined to the owner login job? | Same shell under another job |
| Harness | interpreter / interpreter | Does wrapper replacement preserve birth and bind that specific invocation? | Direct shell entry or second login |
| Supervisor | harness / harness | Does only the enrolled harness confer the fixed five-handle transfer? | Same-team sibling or altered descriptor |
| Fixture | Supervisor / harness | Is responsibility retained without inheriting store or service access? | Different ancestor or leaked right |
| Verifier | harness / harness | Can the outgoing image be identified separately from the unchanged OS parent? | Standalone invocation or replay under a different birth |
| Custodian | launchd / launchd | Can the job activate once and authenticate both anonymous connections? | Original service lost before redemption |

Classify each row as supported by a cited contract, requiring a separately
authorized probe, or incompatible. Record unknowns as **BLOCKED**.
If the mapping is incompatible, reopen the affected mechanism and packet
before changing it. Never substitute a PID-only check or an extra service.

## Gate 4B — ordinary profile first

The [Gate 4A split](C5B19_GATE4_ORDINARY.md) still applies. The original
ordinary build and [runtime inventory](C5B19_GATE4_CLOCK_CUSTODY.md)
are references. The successor archive contains inert profiles, a virtual
descriptor table and public test keys. It has no deployable release.
Keep the refusal entry and the reviewed archive unchanged.

| Order | Evidence to produce | Condition to advance |
| --- | --- | --- |
| 1. Offline feasibility | Launch matrix above plus a map from each simulated observation to the platform API, owner and missing native code | Every gap has a bounded test and failure outcome. No known conflict with Gate 2. |
| 2. Candidate definition | Separate archive revision and implementation proposal for native role adapters. Include toolchain, dependency review, ordinary-only manifests, budgets and recovery plan. | Obtain separate approval before native implementation. No mixed or instrumented images. |
| 3. Offline byte review | Two clean exports, generated code, flags, object and image hashes, loader inventory, drift and restoration results, and replay of the full simulated matrix | Explain every difference and the duplicate archive linker warning. Resolve the four weak edges and all reachable wait, signal, limit and callback paths. Show no diagnostic dependency. |
| 4. Platform evidence proposal | Name one owned isolated host, exact roles and hashes, synthetic data, finite probes, prohibited effects, cleanup, retained evidence and abort criteria | Obtain explicit permission before any installation, key use, service activation or platform probe. No child experiment under this plan. |
| 5. Qualification decision | Retain actual observations from separately authorized checks and independent review of the exact candidate | All applicable Gate 2 rows must pass. Record residual unknowns and refuse admission on any missing premise. |

For each check retain the expected and observed result, source and image
identity, configuration, evidence path, reviewer and restoration result.
Pin the archive commit in the canonical decision. Preserve uncertain
evidence and stop on unexpected authority, an extra activation or a
missed bound. Reopen affected decisions on any change to shared inputs.

## Evidence that simulations cannot supply

- Prove denial of alternate launch, same-UID access, stale peers and
  competing owner sessions. Establish independent witness custody, trusted
  time and disk-restore refusal without importing the fixture credentials.
- Establish original-instance XPC behavior, sender continuity, writer
  disposal before acknowledgment, no inherited service rights and
  revocation of store access before fixture creation. Track all real
  descriptor copies, mappings and callbacks through the last read.
- Establish continuous exclusive wait authority. Repeat broken-then-valid
  observations and ordinary close failures separately. Require no restored
  watchdog or absence authority on loss. Preserve independent stop and
  containment. Reject a finalization time earlier than the authoritative
  wait. Include sleep, replacement and final read in the nine-second budget.
- Require the entire [qualification matrix](C5B19_GATE2_SUCCESSOR.md#qualification-and-removal)
  including negative cases. Review the real verifier independently of
  service conclusions. Passing replay alone cannot close these rows.

## Separate decisions

Gate 4C stays compile-only pending its own exact review, including sanitizer
initializers before the alarm, interposition, subprocesses, waiter behavior
and diagnostic output. Never deploy combined output. Gate 6 requires both
profiles. Even a future Gate 4B pass requires integration and an explicit
owner grant before Gate 5A, limited to one zero-delay ordinary normal
attempt. No retries, automatic progression, guest work or campaign authority.
