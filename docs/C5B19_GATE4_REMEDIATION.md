# Gate 4 offline remediation, December 14, 2026

[Gate 3 remains PASSED](C5B19_GATE3_HANDOFF.md) at its original pin.
Gate 4 acceptance and execution remain **BLOCKED**. No deployment, owner
receipt or live experiment was created. The [first review](C5B19_GATE4_REVIEW.md)
describes the original candidate. The following changes are confined to
the experiment archive.

## Changes and checks

| First finding | Correction | Remaining question |
| --- | --- | --- |
| Exclusive child custody | The Supervisor rechecks disposition before polling, before the sole signal attempt, during post-signal waits and before accepting terminal status. The verifier requires the observed stages. | Snapshot queries cannot prove that no other waiter exists between observations. Native approval of this premise stays false. |
| Image and evidence identity | Require a matching host, immutable image flags and repeated identity and hash checks. Compare the original read-only directory passed as verifier stdin with the reopened directory and both process observations. | Deployment must exclude a concurrent owner changing flags, names or the root. |
| Runtime inventory | Retain the generated cgo units, exact and path-normalized hashes, selected standard library inputs and sanitizer runtime digest. Remove the sibling library search path. | Static inventories alone do not prove the loaded runtime has no competing wait or helper behavior. |
| Shutdown and cleanup | Correlate Supervisor PID, directory, control endpoint, shutdown and clean EOF against harness observations. Exit on verifier timeout without a diagnostic write. | The verifier remains read-only. The harness retirement procedure has only simulated and static evidence. Unknown states require preservation. |

The original simulation failed the new changed-disposition test and
admitted an image lacking the immutable flag. The corrected offline
suite exercises five custody refusals, including a changed disposition
after the live probe and at reap. It also rejects a substituted directory
handle, changed custody PID, damaged observations and missing evidence.
The fixed wire frames, record and 256-byte lane layouts remain unchanged.
Supplemental evidence is local to the experiment.

## Inspection scope

The initial remediation candidate was
[`c34722a`](https://github.com/Shrimpworks/capsule-experiments/commit/c34722a4dd0e908c6604fd558bd77a3816927cef).
Source and disassembly show one direct waitpid site per harness and Supervisor.
The linked Go archive checks the signal table during initialization.
The Darwin SIGCHLD entry has notification, unblock and ignore flags.
Go 1.25.13's archive initialization skips installing its own handler for
this default disposition. This does not establish lifetime exclusivity.

The pinned sanitizer library interposes wait and signal functions.
Disassembly shows its symbolizer subprocess path calls StartSubprocess and
IsProcessRunning, which can reach internal_waitpid. No live behavior was
inferred from imports alone. Never infer permission to run the instrumented
variant from the ordinary build or vice versa.

## Second review and revised candidate

GPT-6.2 Sol High returned **BLOCKED** on `c34722a`. I accepted the four
findings. The revised [experiment tree](https://github.com/Shrimpworks/capsule-experiments/tree/520d253f2dcf09d6f2a7e51eb1511f8fb70136d6/experiments/typed-guest-transport-c5b19-benign-teardown)
at `520d253f2dcf09d6f2a7e51eb1511f8fb70136d6` includes the following corrections.

1. The three instrumented C images export sanitizer defaults requesting
   raw addresses for offline symbolization. Address and undefined-behavior
   checks remain enabled. The runtime starts before the fixture can arm its
   alarm. The hooks and pinned search path do not establish bounded startup
   or the absence of subprocesses.
2. The native code re-resolves the recorded root path, compares it with
   the current directory and checks the executable path reported by dyld.
   The Supervisor binds descriptors 4 and 5 to distinct empty, owned control
   and worker logs under descriptor 3, and requires a read-only FIFO on 6.
   A pathname check after entry cannot authenticate the original load.
3. A mutation moving shutdown to the endpoint passed the previous reader.
   The revised reader requires shutdown after or at the terminal write
   result following absence. It rejects that mutation.
4. The harness hashes the record and retires the successful attempt with
   a no-overwrite rename to `snapshot` under the same root. This retains
   the original inode for the verifier. It does not recursively delete
   evidence. Uncertain outcomes require preservation and owner review.

## Reproduction of the reviewed revision (520d253)

Use a clean, private copy of the pinned archive directory on the frozen
host and run only `scripts/check.sh`. The suite builds native images without
launching them. Test binaries use simulated effects and synthetic files.
The verifier in these tests substitutes the synthetic waiter premise.
The packaged native verifier refuses approval. No test creates a receipt.

The clean-directory check passed Go tests, race, vet, 125 histories,
14 mutation rejections and 46 packaged classifications. The local build
and clean-directory build matched the 54 portable `gate4.sha256` entries
in `inputs/ORIGINS.json`. The earlier `d4` inventory remains historical.

| Readback | Result |
| --- | --- |
| 20 source files | `SOURCES` SHA-256 `97c821d7333e33e34eced549e72dc51c52d6aab89a5d00eb8ae597ddf2db9a5d` |
| 59 build outputs | Local `SHA256SUMS` SHA-256 `e654f724528cbb25c4c4cf9679422bc71300427d7ff2f874363a24ae0f3e1590` |
| Generated units | 36 raw hashes checked against retained Go WORK files. The cross-directory inventory normalizes work and source prefixes. |
| Go standard library | 701 selected inputs listed by relative path and hash |
| Runtime | Xcode ASan SHA-256 `fe1e17021123184ac0380808606a7cce00ad657158d2d4f62916970df1e8eaef` |

Check `SOURCES` from the source tree, then `SHA256SUMS` and
`generated.raw` from the reported build directory with `shasum -a 256 -c`.
Keep that directory and the WORK directory named in `work.log` together
for inspection. The full manifest includes local paths. Compare portable
hashes across builds. Inspect indirect symbol tables with `otool -Iv`
alongside `nm`, the load commands and arm64 disassembly. Inline stub names
alone can misidentify calls in Go images.

## Final dual review and decision

The third round reviewed `520d253`. GPT-6.1 Sol High returned **PASSED**
for the bounded offline fixes. GPT-6.3 Astra High returned **BLOCKED**.
Both withheld approval of the actual runtime. I accepted both additional
findings and made these corrections in the [follow-up](https://github.com/Shrimpworks/capsule-experiments/commit/0bf4f96f50ece3fc901602c11a8479a983a283d9).

- **Contradictory process identities.** The previous positive replay assigned
  PID 42 to both the Supervisor and its fixture. I reproduced the false
  pass using internally consistent sidecars. The new positive uses 41 and
  42. The reader rejects a Supervisor PID equal to the control creation PID.
- **Ambient descriptors.** The harness now checks the entry set and uses
  Darwin's process replacement flag with close-on-exec by default. Only the
  original read-only directory and two null outputs are explicitly passed.
  Local disassembly shows the replacement flags `0x4040`. Simulated checks
  cover a sparse extra descriptor and a missing standard input. Actual
  inheritance was not exercised.

The final changes have **PASSED** local offline verification only.
A fresh copy of `0bf4f96` passed the same suite and matched all 54
portable hashes against a separate build of the corrected sources.
All 20 source entries, 59 output entries and 36 generated units verified.
The final `SOURCES` digest was
`f32e0556a27617a75ebd44ed570b012b3070527a80fb2d8ee3df8e53d53fbb52`.
The local `SHA256SUMS` digest was
`60888de0706bc56e7895702520efd2099eaa773fffc834ccb4cec5f924de8a0e`.
The agreed three rounds are complete. No additional reviewer has passed
the follow-up. No change has enabled native execution or first-run authority.

### Next decision at the end of remediation

The [Gate 4A decision and ordinary review](C5B19_GATE4_ORDINARY.md) supersede this recommendation.

Keep Gate 4 **BLOCKED**. The remaining questions concern exclusive control
of the deployment through initial load and later image use, all linked waiter
and disposition behavior, and sanitizer initialization before the alarm.
Resolve whether the instrumented configuration can satisfy the same bounded
process tree. If it cannot, return to packet review before changing scope.
Any additional independent verification needs a new review decision.
Keep the follow-up focused on the two corrections and the outstanding
runtime evidence. A separate owner decision remains necessary for live work.
