# C5b19 ordinary verifier and custody assessment

December 14, 2026. [Gate 4A and earlier reviews](C5B19_GATE4_ORDINARY.md)
stand. **PASSED** for offline clock and direct call-site checks.
**BLOCKED** for Gate 4B admission, diagnostics, first run and product use.
No native experiment, host sleep, live worker, receipt or grant was used.

## Clock

The [archive change](https://github.com/Shrimpworks/capsule-experiments/commit/5efead56ab41a960ba9f2983d0b908fb7a89ea68)
reuses the [C5b19 platform row](ECOSYSTEM_REUSE_AND_ADOPTION.md) and
the same clock.c and clock.h as the Supervisor. The generated read-only
verifier uses the existing pinned cgo toolchain instead of its former
Go-only link. No new module, deployment helper, process, wire or authority.
The maintainer owns requalification on platform or toolchain changes.
Rollback leaves execution closed and invalidates clock acceptance.

The first sample in verifier main starts the separate nine seconds.
A one-millisecond Go ticker schedules checks. Continuous samples and
checked wide arithmetic decide validity at each wake and on result,
including when completion and a wake are both ready. Invalid timebase,
zero or regressing samples and elapsed time at or beyond nine seconds
cause exit 124. No inherited diagnostic write is required. This cannot
guarantee scheduling while asleep, bound pre-main work or preclude
descheduling between the last sample and process exit.

Synthetic tests cover both sides of the deadline, equality, a jump
across expiry, repeated and regressing samples, invalid ratios, zero,
wide values and failure latching. The first experimental external link
failed dyld_info inspection of chained fixups. The retained external link
omits DWARF, keeps symbols and requires dyld_info inspection of each
image. The verifier now also links CoreFoundation. Revisit the generated
C wrappers, runtime and system dependencies on any change.

## Deployment integrity

**BLOCKED** on the existing model. The four images and receipt share
the effective UID of the process. The 26.5 SDK sys/stat.h defines
UF_IMMUTABLE as 0x2 within the owner-changeable UF_SETTABLE mask
0xffff. The 0700 directory protects against other users. The same
principal controls the namespace and those flags. A later named-file
digest and _NSGetExecutablePath comparison cannot attest to code already
loaded before main. The shell wrapper also starts outside this inventory.

The retained directory tests now cover intact, missing and extra
initial occupants. They cannot prove exclusive control between samples.
Do not add more pathname polls as a substitute. Before changing
architecture, require a documented, independently verifiable source of
exclusive control from staging through verifier exit, covering the
launcher, ancestors, loader environment, images and writable evidence.
If a separate provisioning identity or immutable image volume is needed,
return to Gates 1–2 for the changed trust boundary. No such arrangement
is assumed or provisioned here.

## Process custody

**PASSED** for direct ordinary call sites. scripts/check.sh resolves
arm64 branches through the indirect symbol table and compares caller
lists. It checks the pinned binaries and does not analyze arbitrary
indirect calls or prove lifetime exclusion.

| Image | Direct observations |
| --- | --- |
| Harness | One waitpid and one kill from reap. Spawn in main and replacement in replace_with_verifier. Disposition query in exclusive. |
| Supervisor | One waitpid in probe, spawn in create_child, kill in cleanup plus the Go runtime self-signal trampoline. Disposition queries in c519_supervise and waiter_premise plus the runtime trampoline. |
| Fixture | SIGALRM query in enter. No waitpid site. |
| Verifier | No waitpid or spawn site. Runtime self-signal and sigaction trampolines and a syscall execve trampoline remain linked, as in the Supervisor. Imports alone do not establish invocation. |

Go 1.25.13 runtime/signal_darwin.go marks SIGCHLD for notify, unblock
and ignore. The archive branch in runtime/signal_unix.go skips installing
a handler for it at initialization. That leaves later library behavior
and the interval between a probe and a lifecycle action to establish.
Keep linkedWaiterReviewed false.

For a local static dependency check, traverse dyld_info -uuid -dependents
from the four ordinary image names (arm64) and follow absolute platform
dependencies (arm64e), including weak edges. Of 607 names, 603 returned
metadata. Four weak targets were unresolved for that architecture
(libobjc-env, libmlc_rt, IntelligencePlatformLibrary_AppleInternal and
RemoteProcessingBlock). The resolved links did not name the Clang
diagnostic runtime. libSystem re-exports libsystem_sanitizers.dylib,
UUID D88EC709-9AA8-3083-B22B-D3CB39678D71, with ASan ABI exports.
Do not claim that the loaded process contains no sanitizer support.
The static graph cannot establish runtime loading, initializer behavior
or lack of other waiters. No runtime observation was attempted.

## Reproduction

On the unchanged macOS 26.6.2 25G83 arm64 profile, export the pinned
experiment tree twice and run `scripts/check.sh --ordinary` in each.
Use a third export for `scripts/check.sh` only. Verify SOURCES from each
source root and SHA256SUMS and generated.raw from the output directories
using `shasum -a 256 -c` before disposing of the Go work directories.
The archive retains 31 ordinary and 56 combined portable hashes under
gate4b_clock. Each export matched 20 sources. Ordinary builds matched
37 output entries and 73 generated units, combined 63 and 110.
The fixture, harness and Supervisor match the prior ordinary pins.

| Record | SHA-256 |
| --- | --- |
| SOURCES | `250114a864a14796b8bcf434fd55cf5963c820754b30730ca5ad294f4a7359cf` |
| Ordinary verifier | `41704a775b94a9a0d8f91b960cd306fda18dfa613422acab342472397bfec4a9` |
| Ordinary verifier normalized units | `db13f84e2b7cf09a37f7dedb12515efc3890830c5c531172af5f8e89c82b8d19` |
| First SHA256SUMS | `9f55e4af4cc33332514c4012b0c5000b365f803809d2dc5749ec2fb82daa6101` |
| Second SHA256SUMS | `19d11a32098ee22fe58df06b2f2c4f6e5e1d011b1c2fa78ee933441ff2e1a035` |

## Independent review and next decision

The [scoped reopening](C5B19_GATE12_OPTIONS.md) records the subsequent
comparison and proposed direction.

Review instance 1 of 3. Fresh GPT-6.3 Astra High **PASSED** the ordinary
clock, generated units, direct wait and descriptor paths at `5efead5`.
The reviewer independently matched the 20 sources, 37 outputs, 73
generated units and 701 Go inputs. Both ordinary exports and the combined
suite passed 125 simulated histories, 14 mutation refusals, five custody
refusals and 46 packaged classifications each. No new implementation
defect was reported against that scoped clock change.

Accept the inherited-limit concern as an additional admission condition.
The Supervisor contains syscall.adjustFileLimit and a setrlimit import.
Go 1.25.13 syscall/rlimit.go can raise the soft RLIMIT_NOFILE during
initialization when below the hard limit minus one, subject to the Darwin
adjustment in rlimit_darwin.go. fixture.c refuses getdtablesize outside
4 through 65536. A shell limit alone cannot establish what the fixture
inherits. Bind and verify compatible effective and hard limits across
initialization and launch before admission. Refuse uncertainty without
changing user limits. No limit was changed or measured in a live process.

**BLOCKED** for Gate 4B. The next decision belongs at packet review.
Determine whether a named isolated provisioning arrangement can prevent
same-owner writes through use and whether the exact linked runtime can
meet the sole-waiter invariant. Require a reviewed argument for both
before investing in release plumbing. If either requires a new helper,
authority, ABI, host or process tree, reopen the original gates first.
A clock pass gives no execution permission. The three release switches
remain false and no request for first-run authorization is pending.
