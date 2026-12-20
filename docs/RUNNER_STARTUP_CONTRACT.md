# Runner startup contract

19 December 2026 · Offline containment item 1 **PASSED** for the passive Darwin
checker and structural fixtures only. Live runner and admission **BLOCKED**.

The [B1 assessment](https://github.com/Shrimpworks/capsule-corp/blob/3173f77c4275476e3f344a9486566b29248bd0d1/docs/RESIDUAL_RISK_PROOFS_A_B.md)
considers same-user code starting a genuine runner with substituted process state.
This contract preserves [ADR-0041](adr/0041-freeze-passive-fixed-owned-guest-successor.md)
and the [v4 inventory](protocol/GOVERNED_DENO_CORE_C2B_MATERIALIZED_PROFILE_V4.md).
No frozen bytes, resource fields, product wiring or authority change. A future
runner needs a new materialization and separate review.

## Order and refusal

1. The Supervisor alone prepares the consumed attempt's durable
   [teardown obligation](adr/0047-prepare-teardown-obligation-before-launch.md)
   before creation. Uncertain preparation prohibits spawn. The Supervisor must
   construct the following state before exec, never inherit and sanitize later.
2. Enforce the inventory at process creation, including explicit replacement
   of 0–2. Close every other FD or refuse before **any** stream access, path
   or service lookup, library initialization that could consume state, or VM
   entry. No inherited Mach send/receive rights, exception ports, service
   handles or other discretionary capabilities outside the reviewed platform
   baseline. Unknown baseline or inability to enforce this on a direct B1
   launch blocks use. A cooperative parent alone cannot enforce it.
3. Require a sealed, App-Sandboxed hardened runtime with library validation,
   fixed verified dependencies and loader paths, no dyld environment,
   debug, unsigned executable memory or JIT exceptions. Audit the exact
   executable and transitive images from first load through dyld, runtime
   initialization, initializers, constructors and error paths. Require no
   ambient configuration, logging, helper, lookup, inherited I/O or VM effect.
   No such audit or platform launch guarantee is established here.
4. Recheck single-threaded before any payload operation. Only bounded local
   inventory inspection and closure may precede validation. On any uncertainty
   refuse creation or, in the child, call `_exit(125)` silently. No stdio,
   log, flush, ready byte, control read, result, root read, configuration,
   retry or partial execution. Closing extras is containment. The Supervisor
   retains cancellation, reap and absence duties. Exit status proves no result.
5. Structural success confers no authority. Require independent custody and
   item 2 below before protected use. Preserve v4 root verification, durable
   identity publication before start, ready/start sequencing and
   [typed transport](adr/0046-freeze-passive-typed-guest-transport.md).
   No change to `krun_disable_implicit_console`, `krun_disable_implicit_init`
   or `krun_disable_implicit_vsock`. This library calls none of them.

## Process state and B1 coverage

| Required state | B1 effect prevented | Remaining limit |
| --- | --- | --- |
| Exactly one argument, literal `capsule-host-runner`, then NULL | Flag, helper or path substitution | Anyone can copy argv zero |
| Empty exec environment including no `DYLD_*`, `LD_*`, locale, logging or runtime knobs | Loader and configuration redirection | An empty observation in main cannot prove earlier absence. v4 removes only macOS-injected `__CF_USER_TEXT_ENCODING`. The checker takes the empty normalized vector and refuses even that key if supplied. Never trust caller-supplied encoding or silently strip unknown entries. |
| Physical cwd `/`, umask `077`, no file creation | Relative lookup and permissive creation defaults | No authority to use absolute paths |
| Offline launch specification uses soft = hard 256 for NOFILE and 0 for CORE. CPU, FSIZE, DATA, STACK, AS, RSS, MEMLOCK and NPROC must each equal both values in the independently approved parent baseline, with aliases counted once. Missing, changed or additional limits refuse. | Inherited starvation, unexpected dumps and resource drift | No live baseline approved. Never use a limit as proof higher FDs are closed. No new job limits. ADR-0041 keeps one vCPU, 256 MiB guest RAM, 1,000 ms wall and concurrency one. |
| Empty signal mask and pending set, default dispositions for all catchable signals including PIPE, no alternate stack or armed timers | Inherited ignores, blocked cancellation and handler effects | Cannot prevent later signals or replace external teardown |
| No ambient rights, pre-main consumption or untrusted refusal output | Borrowed authority, leakage or blocking before denial | Requires platform enforcement and exact binary audit including direct launches |

## Host slots only

Each FD must be open with **FD_CLOEXEC clear** at handoff and observation.
The parent keeps all other copies close-on-exec or closed. No subsequent exec
is allowed. Each row needs a distinct live (device, inode) pair, nonzero inode,
exact type and access mode and a matching independently held Supervisor record
for that slot. Match the device number of the null device as well. Refuse
unknown, missing, stale, substituted or aliased endpoints. The parent must
exclude duplicate holders and preserve identity through handoff.

| FD | Object and access | Supervisor responsibility | B1 effect prevented by binding | Residual |
| ---: | --- | --- | --- | --- |
| 0 | `/dev/null` character device, read only | Open and pin exact null device | Stray stdin or terminal input | Parent must identify genuine null |
| 1 | Anonymous pipe, write only | Drain stdout | Redirected output | Reader custody and stalls |
| 2 | Anonymous pipe, write only | Drain stderr independently | Redirected diagnostics | Pre-main writes and stalls |
| 3 | Anonymous pipe, read only | Sole start-control writer | Substituted start stream | Start authorization and writer custody |
| 4 | Unlinked regular file, read only, mode 0400, nonzero device, 134217728 bytes | Pin immutable raw root without writers | Writable, linked or replaced root | Separately verify v4 SHA-256 `390a4786a20d45f1c691ec8c203f84f5e9d372a30e98f867cc8309a144ca6798` before use |
| 5 | Anonymous pipe, read only | Registered source writer, port 0 | Swapped source | Writer custody and frame binding |
| 6 | Anonymous pipe, read only | Approved inline input writer, port 1 | Swapped input | Writer custody and frame binding |
| 7 | Anonymous pipe, write only | Completion reader, port 2 | Diverted result | Reader custody, drain and commit validation |

No socket, path substitute or extra FD from 8 upward. This excludes borrowed
egress and local duplicates that delay EOF. A duplicate elsewhere can still
hold a stream open. Guest launcher 0–5 and runtime 0–2 are separate inventories.

**Containment item 2 remains BLOCKED.** Startup cannot authenticate the opposite
FIFO holder on 1, 2, 3, 5, 6 or 7. File metadata cannot distinguish a forwarded
peer or prove exclusive ownership. Require authenticated Supervisor and child
custody, then a fresh one-use Supervisor challenge over an authenticated,
non-forwardable channel bound to the consumed attempt, profile, child and
session. Wrong-first arrival remains possible. A PID, signature, first reply
or copied record cannot select the intended child.

## Offline evidence

Run `go test -count=1 ./internal/execution/hostrunnerstartup` on Darwin with
Go 1.26.12 and clang. The [C17 library](../internal/execution/hostrunnerstartup/native/startup.c)
checks argv, normalized environment, cwd and descriptor metadata against
explicit [parent-side fixture custody](C5B_NATIVE_LIFECYCLE_PROVIDER_CHECKPOINT.md).
It enumerates its own descriptors twice when extras are found, closes them
and still refuses. Enumeration failure, a full 1024-entry buffer or uncertain
close requires immediate exit, which disposes of all remaining handles.

The [test driver](../internal/execution/hostrunnerstartup/startup_darwin_test.go)
compiles a parent snapshot into disposable probes while retaining the endpoints.
The sparse root is a metadata stand-in. One probe maps failures to 125, another
checks exact reasons and closure, and a third mutates custody and flags.
Canaries check input consumption, output and root offset. The DYLD key is inert.

Subprocess results are **STRUCTURAL ONLY**. They cover post-loader checks,
not pre-main safety, root content, authenticated peers, rights, signal state,
umask, limit enforcement or any VM behavior. In particular the historical v4
refusal writes stderr and its close loop uses the soft limit. Neither suffices
for this contract. No live runner, guest or admission follows.
