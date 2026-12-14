# Gate 3 v2 offline handoff

December 14, 2026. **PASSED** at
[443cb17](https://github.com/Shrimpworks/capsule-experiments/tree/443cb17a2dad55d8ba6070bc013ca46fb606a993/experiments/typed-guest-transport-c5b19-custody-v2)
for the C5b19 offline successor. Parent experiment **IN_PROGRESS — TRENDING_GOOD**.
Gate 4B and 4C, installation, release, live execution and product admission
remain **BLOCKED**.

The maintainer adopted [ADR-0048](adr/0048-separate-c5b19-evidence-custody.md)
for this experiment only and authorized simulated effects. Use the
[exact Gate 2 packet](https://github.com/Shrimpworks/capsule-corp/blob/b1cf21853de968e73290653494f4a593a7ff8496/docs/C5B19_GATE2_SUCCESSOR.md)
for all policy hashes. The [original Gate 3](C5B19_GATE3_HANDOFF.md)
covers the predecessor. Its 20 files at 5efead56 remain unchanged.

## What was exercised

In the linked archive directory run `scripts/check.sh` on macOS 26.6.2
25G83 arm64, Xcode 26.6, SDK 26.5, clang 21 and offline Go 1.25.13.
The runner creates disposable private test output. The operational
entry always exits 77. No real guest, job, owner grant or service ran.

| Check | Observation |
| --- | --- |
| Close and reap | 1024 close masks × two outcomes. Only clean closure and confirmed reap remain eligible. |
| Inherited control | 125 simulated histories, five custody refusals and 14 rejected Supervisor mutations. |
| Verifier | 46 classifications. Normal and cancellation also pass the v2 workflow and restoration checks. |
| Byte integrity | Each position in the 5839-byte bootstrap, 2493-byte handoff and 198-byte acknowledgment pair mutated independently for both clean cases. |
| Authority | Public test P-256 scalars 1 and 2 only. Phase, expiration, lost service, writer disposal, scope failure, descriptor and replacement mutations exercise refusal. |

Two runs, including a clean Git export of the 38-file subtree, passed
the offline suite. The 35 source pins and 13 closure inputs were each
mutated in memory and restored. The linker warned that the generated
effects archive appeared twice and ignored the duplicate. No claim of
identical executable bytes follows. The retained release fixture SHA-256
is `2a199b4d24c12d3518d082aade78123394bebd99fae5fdd19b7fa6de77e2cc06`.
The [archive plan](https://github.com/Shrimpworks/capsule-experiments/blob/443cb17a2dad55d8ba6070bc013ca46fb606a993/experiments/typed-guest-transport-c5b19-custody-v2/PLAN.md)
describes the review input. This handoff owns the subsequent outcome.

## Independent review

- Review instance 1 of 3, GPT-6.3 Astra High, **BLOCKED** at dde29c9.
  Accepted all four findings. e3a099e distinguishes post-close watchdog
  outcomes, latches failed scope, sequences the register before signing
  and checks simulated replacement identity and elapsed time through verdict.
- Review instance 2 of 3, GPT-6.2 Sol High, **BLOCKED** at e3a099e.
  Accepted the findings. 4baa76a separates witness consumption, first
  presentation and durable service consumption. It checks independently
  constructed peer observations, stale signed frames, early scope failures,
  raw wait results, replacement provenance and matching timebase. It also
  verifies offline source and generated inputs before replay.
- Review instance 3 of 3 at 4baa76a. GPT-6.1 Sol High returned Ready.
  GPT-6.3 Astra High returned **BLOCKED**. Accept both findings.
  At 443cb17 a later sample cannot recover a lost custody premise and
  the observation clock cannot overwrite a later wait tick. Separate
  fault sessions exercise broken then valid observations, failed close
  containment and the wait 130 / observation 120 / finalization 121
  regression. These changes passed local checks.
- Review instance 4 of 4, explicitly authorized for the two corrections
  only. Fresh GPT-6.3 Astra High returned **Ready — PASSED** at 443cb17
  against 4baa76a. Static review confirmed that lost custody stays lost
  while ordinary close faults preserve the existing supervision duty.
  The authoritative wait cannot exceed its observation or finalization.
  The tests reject 130/120/121 and 130/130/121 and accept 130/130/131.
  The orchestrator separately rebuilt and reran the offline handoff suite
  including 2048 histories. Accept this exact simulated revision only.
  The review series is closed.

## Limits and next decision

The assertions cover simulated observations. No release-ready launcher,
executable installation, actual paper custody, XPC transfer, enforceable
launch constraint, protected clock, AppKit seat, Keychain ACL, bookmark
revocation or installed runtime behavior was demonstrated. Inert deployment
fixtures must never be loaded. The diagnostic profile has no admission.
No extension of the real Supervisor or production trust boundary follows.
Continue with the [Gate 4 plan](C5B19_GATE4_V2_PLAN.md). Preserve refusal
until independently qualified and explicitly authorized.
