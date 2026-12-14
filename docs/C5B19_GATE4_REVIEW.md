# C5b19 Gate 4 review

December 14, 2026 · First independent inspection of the built experiment

See the [remediation and subsequent reviews](C5B19_GATE4_REMEDIATION.md)
for the current candidate. The findings below describe the original build.

**BLOCKED** for implemented-byte acceptance and first-run authorization.
[Gate 3 passed](C5B19_GATE3_HANDOFF.md) for offline implementation.
A fresh GPT-6.3 Astra High review of the linked images and sources found
gaps in the evidence needed for a live decision. The findings below are
accepted for follow-up. No experiment image ran during this inspection.

## Candidate and reproducibility

The [frozen archive tree](https://github.com/Shrimpworks/capsule-experiments/tree/8b40c2c3fb5e7be6c7be2ae5a81d67e171cfb0db/experiments/typed-guest-transport-c5b19-benign-teardown)
is at `8b40c2c3fb5e7be6c7be2ae5a81d67e171cfb0db` on
`codex/c5b19-benign-teardown`. Its historical PLAN predates the final
D4 decision. The product repository records acceptance.

- **PASSED** for local build readback on macOS 26.6.2 (25G83), arm64,
  Xcode 26.6 (17F113), SDK 26.5, Apple clang 21.0.0 and Go 1.25.13.
  The independent D4 simulation and separate offline build matched all
  42 portable hashes in `inputs/ORIGINS.json`.
- From a clean copy of this exact tree, `scripts/build.sh` builds offline
  and prints a private output directory. Check `SOURCES` from the source
  root and `SHA256SUMS` from the output directory with `shasum -a 256 -c`.
  All 20 sources and 45 output entries verified. The latter include
  `SOURCES` and two path-dependent dependency listings in addition to the
  portable entries. The local output manifest hash was
  `8d4f97f0098a8663208b597171aeae028d891136a773109bf5496351dac4db14`.
  The SHA-256 of `SOURCES` was
  `2071de5f962ce28257fa44b9b5210ec078df3b67e4267337c32831b1b29593ec`.
- Use `nm -m`, `nm -u`, `otool -L`, `otool -l` and `otool -tvV` on
  the images without launching them. Compare both generated Go digest
  tables and the cgo header. Each verifier is a Go executable built with
  cgo disabled. The sanitizer variant verifies instrumented C images.

**PASSED** for the inspected static checks. Both compiled verifiers'
embedded fixture and Supervisor digests matched their respective images.
Both harnesses call `release_sources` after spawn and before supervision.
Each harness and Supervisor has one direct waitpid call site. The
inspected Go archive initialization preserves default SIGCHLD. Later
runtime activity and dynamic libraries remain separate questions.

## Findings and required evidence

### P1.1 — Establish exclusive child custody at stop

The [Gate 1 stop condition](C5B19_GATE1_MECHANISM_DECISION.md) depends
on one parent, one waiter, default SIGCHLD and no automatic reaping.
`inputs/supervisor.c` checks the disposition in `c519_supervise` before
starting the worker. Later, `cleanup` uses `same_child` and `probe` without
rechecking that disposition. The linked Supervisor has Go runtime
signal-management code. The generated verifier in `scripts/build.sh`
sets both waiter and disposition premises to true.

**First correction.** Revalidate the premises at stop, demonstrate that
no other waiter or disposition writer can invalidate the interval, and
make the verifier reject missing or contradicted evidence. Simulate a
changed disposition, automatic reaping and competing-waiter uncertainty.
Each must prevent an unsafe action or a false absence claim. A second
query alone cannot prove exclusivity. Reopen packet review before any
change to frozen evidence fields or authority.

### P1.2 — Preserve executable and attempt identity

`inputs/harness.c` hashes open images during receipt inspection and
closes them. The harness and Supervisor later launch relative paths.
The owner-only root and read-only image modes do not establish that the
same inode remains in place. The verifier reopens `attempt` with no-follow
but does not compare it with the original directory identity recorded in
`inventory`. The custody PID and wait result agree within one sidecar
without independent corroboration of the Supervisor lifetime.

Require evidence of exclusive deployment and unchanged identities through
use. Bind the verifier to the original attempt and corroborate custody.
Test replacement of the root, image, attempt and custody evidence using
offline fixtures. Preserve uncertain attempts for manual review.

### P1.3 — Complete runtime and generated-source review

The generated header exports `BridgeApply`. The inspected worker path
runs through `c519_worker`, Go `sync.Once` and the store effects.
The enrollment mutex and owner lock are on that path. Native control
uses separate pipes and continuous ticks. The shutdown code bounds the
reply drain and has no unbounded join. These observations do not establish
live timing or scheduling behavior.

The ordinary Supervisor's additional runtime signal site targets its own
process. The oracle also imports signal and exec symbols through Go.
Inventory initialization, generated cgo units, runtime callers and
disposition changes before concluding that the verifier and worker
cannot affect lifecycle targets. Symbol names alone are insufficient.

The instrumented native images search `@executable_path` before the
Xcode runtime directory for `libclang_rt.asan_osx_dynamic.dylib`.
The observed Xcode library had SHA-256
`fe1e17021123184ac0380808606a7cce00ad657158d2d4f62916970df1e8eaef`
and imports wait and signal functions. Pin the actual runtime resolution
and review its initialization, descriptors and waiter behavior separately.
This digest records an observation, not approval of a future deployment.

### P2 — Verify shutdown, timeout and cleanup

The verifier reports a classification before checking the custody sidecar.
It cannot independently establish worker EOF from the raw evidence. Its
nine-second timeout path writes to inherited standard error before exiting,
which can block. Record and validate the shutdown observation separately
from storage settlement. Report success only after all checks and ensure
a blocked diagnostic sink cannot prevent timeout exit.

The archive retains every directory for manual cleanup. The packet calls
for cleanup of the exact owned directory after authoritative status,
worker shutdown and record snapshot. Reconcile that procedure before
release. Preserve every unresolved or uncertain attempt.

## Keep first-run authorization separate

The host profile is checked at build time. The receipt covers a case,
root and image identities. It does not establish the runtime host profile.
`scripts/run.sh` and both native admission paths refuse release. This
is the intended state for this review. A future release design must
preserve refusal without a separate owner decision and bind the exact
reviewed environment and images. Changing either switch changes reviewed
bytes and requires renewed inspection.

## Decision boundary

Resolve the findings offline against the
[frozen packet](C5B19_GATE2_IMPLEMENTATION_PACKET.md). Repeat independent
review of the resulting bytes before requesting separate owner permission.
No fixture, Supervisor, live storage worker, guest or live reproduction
is authorized. Gate 5 and product admission remain **BLOCKED**.
