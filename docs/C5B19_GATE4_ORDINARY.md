# C5b19 ordinary review

December 14, 2026. **PASSED** for Gate 4A scope and ordinary offline
reproduction. **BLOCKED** for Gate 4B acceptance, Gate 4C, live work
and product admission. [Gate 3](C5B19_GATE3_HANDOFF.md) remains closed.

The [continuous clock and custody assessment](C5B19_GATE4_CLOCK_CUSTODY.md)
supersedes the clock findings and next steps below.

## Decision

A fresh GPT-6.3 Astra High reviewer compared the [exact amendment](https://github.com/Shrimpworks/capsule-corp/commit/2f19114b9388df2c226b8417eb80b5b2998cadd7)
against Gates 1–2, the original matrix and [prior review](C5B19_GATE4_REMEDIATION.md).
No conflicts were found. Accept the [split](C5B19_GATE2_IMPLEMENTATION_PACKET.md#gate-4a-amendment--separate-configuration-decisions)
for offline work. The ordinary configuration can advance independently
if its full dependency chain excludes the diagnostic runtime. The sanitizer
configuration still needs its own review of initialization before the
alarm, subprocesses, signal handling and waiting. Gate 6 still needs both.

## Offline evidence

Use two fresh private exports of the [archive revision](https://github.com/Shrimpworks/capsule-experiments/tree/f571ec74305e44f751b4a5646fad17eae1e66154/experiments/typed-guest-transport-c5b19-benign-teardown)
on the unchanged pinned macOS profile. Run `scripts/check.sh --ordinary`
from each experiment directory. In a third export use `scripts/check.sh`
for combined compatibility only. The prior build refused the new option.
Both scripts now reject empty, unknown or extra arguments with status 64.

All three suites **PASSED** with 125 simulated histories, 14 rejected
mutations, five custody refusals and 46 packaged classifications.
Only test variants and a synthetic verifier handled simulated effects.
The 30 portable ordinary hashes matched both fresh builds and the prior
pins. The combined build matched all 54 pins. For each build verify
`shasum -a 256 -c` on SOURCES from the source root and on SHA256SUMS
and generated.raw from the output root, retaining the Go work directory.
This covered 20 sources, 35 ordinary outputs (59 combined) and 36 generated
units per build. Local paths make the full output manifests build-specific.

| Record | SHA-256 |
| --- | --- |
| SOURCES | `197fcbfeaa6cc73a1465431b78dee4fa899d20ddb59c44aadbda7bc70d1147dd` |
| First SHA256SUMS | `7a265020500a714f5854df3e8427b9a02a784bd2904aea20dafe2920bce93e75` |
| Second SHA256SUMS | `25de67bceb60cd18b0533d3be867682049691656d217be05139acdd34a2e0e4a` |
| fixture | `4a7d83931c926b4107d0b2c658df79ff1cbcbcce3e24241fe624956eb92328e7` |
| supervisor | `72f1d6c480ea3e0ef8a77bf22492e2fd71276067a061e2810fea71a9b7ddf50f` |
| harness | `ae6a7b5689b560ef057767f41f2edb75eb46cc761ee0c07ba3cacc660669bf8f` |
| oracle | `8ac72325d7fc0139f6959bf073c77318947bcc5c740fdfad72418c0268c16fee` |

In a disposable copy, the inventory reader accepted the intact directory
and rejected a hidden extra, instrumented fixture, sanitizer record,
missing verifier, symlinked verifier and substituted harness as verifier.
This tests the offline snapshot. It cannot establish custody after checking.

Static `otool -l` and `otool -L` inspection found only libSystem for the
fixture and harness, additional CoreFoundation and Security dependencies
for the Supervisor and libresolv for the verifier. No rpath, injected load
environment, direct sanitizer dependency or sanitizer entry point appeared
in these load commands, symbols, imports or indirect tables. This leaves
transitive platform behavior and actual loaded identity unproved.

## Independent ordinary review

GPT-6.3 Astra High reviewed `f571ec7` and the first ordinary build.
**PASSED** for the inventories including 701 Go inputs, direct separation,
distinct Supervisor and fixture PIDs and the descriptor correction.
The reviewer identified the PID comparison in the verifier and the
harness replacement flags (0x4040), original directory input, two null
outputs and no fallback. One direct waitpid site per parent and preserved
default SIGCHLD at Go archive initialization are limited observations.

Gate 4B **BLOCKED**. I reproduced two false accepts with the synthetic
verifier using a worker lane collapsed to tick 1 and a mixed snapshot.
The [correction](https://github.com/Shrimpworks/capsule-experiments/commit/8efe056d5635fdf074e52f0946f4b79dd3499cec)
requires a request before or at matching worker handling, and a reply
prewrite before or at control receipt. Completion may lag receipt. Timing
fixtures now move the corresponding final worker exchange when shifting
control time. No worker observation advances the control watermark.

The same revision checks deployment names before launch, the initial
attempt files and the final successful snapshot. The wrapper stays outside
the deployment. The [archive plan](https://github.com/Shrimpworks/capsule-experiments/blob/8efe056d5635fdf074e52f0946f4b79dd3499cec/experiments/typed-guest-transport-c5b19-benign-teardown/PLAN.md)
lists the allowed files by phase. The new pins are under `gate4b_review`.
Earlier hashes above describe only the first review.

The first combined reproduction rejected a stale harness.asan pin.
A one-line change in the test section shifted diagnostic source locations.
The ordinary images and instrumented harness instructions were unchanged
under disassembly. Only that diagnostic pin changed in the
[final export](https://github.com/Shrimpworks/capsule-experiments/commit/a00eacd91beb7f7816aa0631b995cb2a083e3c2a).
Two independent ordinary exports and one combined export **PASSED** the
same suites and all source, output and generated-unit checks above.
The active portable hashes matched in both configurations.

| Final record | SHA-256 |
| --- | --- |
| SOURCES | `82de565ee7ae3c4a26eb4c7397b15c86e4341a6910ac29d43edb37a1586c6766` |
| First SHA256SUMS | `a8f6b277bc58f83abc62cd42dd8596074a0357f3cd16e616b67b469da2717bf8` |
| Second SHA256SUMS | `7079c220120eda13e122b02637ef795b9871be1fab4d6a20bdf0cea9c84ebe5f` |
| fixture | `4a7d83931c926b4107d0b2c658df79ff1cbcbcce3e24241fe624956eb92328e7` |
| supervisor | `4f1dc22ebe1ee27313664d70129cf2a44df0d2b1ad64ab673ff0e9653aa23769` |
| harness | `bc5dbff90d8c6a4b5a542c6484c0a6f8708b1aa6be1f6ea1ff2dd69379159621` |
| oracle | `6f08441004c4705de84e4400710c4ac12286f6f1c82c4b0a472f1fc20b9601b6` |

### Second review

GPT-6.2 Sol High independently **PASSED** the scoped corrections at
`a00eacd`. The reviewer verified the 30 ordinary and 18 source pins,
directory checkpoints, causal checks, direct library separation and
preservation of the PID and descriptor corrections. No third review of
these corrections is needed.

The retained C test covers missing initial files. For additional local
coverage I compiled only the exact functions from exact_names through
initial_files with a test main checking deployment_names("attempt") and
initial_files(). In a private synthetic directory I provided the five
deployment names and attempt containing control, harness, worker and
inventory as empty placeholders. The intact set passed. Adding a hidden
extra or removing inventory separately failed. This was a temporary check.
It establishes name checks only and creates no valid authorization.

### Clock decision still required

The separate nine-second verifier budget uses Go time.Now and NewTimer.
Go 1.25.13 runtime/sys_darwin_arm64.s calls mach_absolute_time. The
pinned SDK's mach/mach_time.h distinguishes mach_continuous_time, which
advances during sleep. A suspended host could therefore resume and accept
a result after nine elapsed seconds. This does not change the native
Supervisor timing measurements.

Keep this **BLOCKED**. Treat sleep as elapsed for this budget. The next
offline change should reuse the reviewed continuous clock with bounded
wake checks and a final sample before success. Test exact expiry, sleep
across expiry, invalid timebase and regression using simulated observations.
Review any added generated units and runtime linkage before use. Reopen the
original gates for an ABI or process change. Keep the verifier read-only
and without signal, wait or cleanup authority.

## Remaining conditions

Before asking for a grant, establish custody of the first loaded image
through final verifier use. Account for writers with the same user ID,
directory replacement, pre-main initialization and inherited state.
A digest of named files and a repeated path check cannot prove this.
Trace all linked code that can reap a child or change SIGCHLD between
the last probe and the action. Preserve refusal on uncertainty.

Keep the shell and native release switches and the verifier's linked
waiter premise false. Any release mechanism needs review of the new bytes
and a separate one-use owner grant. Gate 5A is limited to one ordinary
zero-delay normal attempt after acceptance and integration.
