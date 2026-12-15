# C5b19 reopened Gates 1 and 2

December 14, 2026 · Decision owner is the Capsule maintainer.

**PASSED** for the comparison. **IN_PROGRESS — TRENDING_GOOD** for the
scoped design reopening. Revised gate acceptance, implementation of a
successor, Gate 4B and 4C admission, live work and product use are
**BLOCKED**. This is a recommendation for the benign experiment only.

**Choose option 2 for the next feasibility check.** Keep the current
unprivileged Supervisor and its one storage worker. Separate control of
the installed bytes from the right to write one attempt. In parallel,
require a bounded argument for the current runtime's child custody. If
that argument fails, evaluate the smallest in-process simplification in
option 3. A deployment change alone cannot settle the waiter question.

## What reopened

- [Gate 1](C5B19_GATE1_MECHANISM_DECISION.md) reopens who can change
  executable and evidence state, what guarantees the first load, and
  whether the exact parents can retain exclusive wait status and default
  SIGCHLD without automatic reaping for their entire custody intervals.
- [Gate 2](C5B19_GATE2_IMPLEMENTATION_PACKET.md) reopens the deployment
  layout, owner and mode checks, launcher and image binding, one-use
  grant and attempt binding, descriptor provenance, inherited limits,
  protected snapshot handoff and associated negative cases. Freeze
  replacements only after the Gate 1 mechanism passes.
- Preserve the original reviewed commits and [D1–D4](C5B19_GATE3_HANDOFF.md)
  as offline evidence for those bytes. Preserve prepared obligations,
  storage-independent stop, two pipes, wire and record formats, one
  worker, process and attempt caps, time bounds, the complete matrix
  and separate diagnostic review. Changed paths require fresh evidence.
  Neither the old implementation permission nor the offline clock verdict
  covers a successor.

## Evidence and method

**Documented requirements.** The [same-user threat model](security/THREAT_MODEL.md#same-user-attacker-tiers)
includes pathname races and retained write authority. A trusted OS
administrator is outside that attacker tier. [ADR-0029](adr/0029-select-authenticated-local-ipc-topology.md)
assigns registration and updates to a trusted installer or containing app
and keeps one unprivileged native-fronted Go Supervisor. It does not
establish that an installer has exclusive custody on this host.
[ADR-0047](adr/0047-prepare-teardown-obligation-before-launch.md)
preserves teardown progress when storage stalls.

**Observed locally.** Read the project at
[`fccf1a3`](https://github.com/Shrimpworks/capsule-corp/commit/fccf1a376b4259cb97a28035d9abeeaecbcffab1)
and [experiment at `5efead5`](https://github.com/Shrimpworks/capsule-experiments/tree/5efead56ab41a960ba9f2983d0b908fb7a89ea68/experiments/typed-guest-transport-c5b19-benign-teardown).
Reproduce the comparison with `git rev-parse HEAD`, the two gate records,
and focused reads of the following files in the pinned experiment.
The [clock and custody assessment](C5B19_GATE4_CLOCK_CUSTODY.md) records
the macOS 26.6.2 arm64, SDK 26.5 and Go 1.25.13 observations. This
comparison used no new installation, identity, launch or live probe.

| Existing behavior | Consequence for the design |
| --- | --- |
| scripts/run.sh replaces itself with ./harness. inputs/harness.c checks private_dir, image, inspect_receipt and root_unchanged against the effective UID. The owner can change UF_IMMUTABLE. | Repeated digest checks detect some changes. They cannot identify the bytes already mapped before main or exclude another writer with the same authority. |
| The same working directory supplies ./supervisor, ./fixture and ./oracle and permits mkdir of attempt and rename to snapshot. The receipt hashes case, root and file identities. | A read-only working directory breaks the attempt lifecycle. Changing ownership alone breaks admission. The local digest cannot independently issue or consume a one-use grant. |
| inputs/supervisor.c starts the storage thread and uses native posix_spawn. Each parent has one direct waitpid site. The Go archive preserves default SIGCHLD at initialization. | A thread shares process signal state. Direct calls and initial state cannot exclude later reaping or disposition changes. The verifier replaces the harness after custody and does not settle either parent's interval. |
| Go initialization can raise RLIMIT_NOFILE. inputs/fixture.c accepts getdtablesize from 4 through 65536. | A compatible shell soft limit is insufficient. Exact inherited limits and their stability require evidence before child creation. |
| [I2B3](MACOS_INSTALLATION_I2B3_SIGNING_PREFLIGHT_AND_STALE_PROFILE_BLOCKER.md) observed a stale signed profile writing current state in the stable container. | A new signature alone does not prove current-only access. [ADR-0045](adr/0045-select-versioned-supervisor-authority-epochs.md) is proposed. Its versioned identity is still a candidate. |

## Options against the same tests

| Option | Executable and evidence integrity | Waiter and limits | Cost, reuse and reversibility |
| --- | --- | --- | --- |
| 1. Harden the existing same-owner layout | Better checks improve detection. The reviewed layout still leaves the executor able to change deployment flags and names. No independent exclusion of writers. | Unchanged linked runtime and inherited-limit risk. | Lowest effort, all existing mechanics reusable. Keep the checks as regression coverage. **BLOCKED** as a standalone solution. |
| 2. Separate deployment ownership from execution | Can remove deployment writes from the executor if a platform mechanism protects all ancestors and updates. Writable evidence still needs isolation from peer and stale identities. | Keeps the current runtime. Requires independent waiter evidence and an explicit limit contract. | Moderate change to the packet and path checks. Reuses the core, bridge, worker and verifier logic. Can stop at the design test without modifying the host. **Preferred.** |
| 3. Reduce the native parent's runtime dependencies | Leaves the current deployment defect intact. | Removing unneeded linked code can reduce the proof burden. Moving code between threads does not isolate process-wide state. A different worker process changes custody, IPC, crash handling and the frozen tree. | Largest revalidation if the Go boundary moves. Preserve D1 vectors and D3/D4 models as regression inputs. Defer until a specific runtime path requires it. |

**What would change the ranking.** Prefer option 1 if an existing platform
boundary demonstrably excludes peer and stale writers, covers first load
and protects retained handles without changing the layout. Stop option 2
if it depends on a new always-on privileged helper or cannot protect
writable evidence. Revisit option 3 if a named linked component can reap
or alter disposition during custody and cannot be excluded in the current
build. Changing the process tree or moving authoritative Go state needs
a separate architecture decision. None of these options earns a pass by
eliminating another.

## Proposed authority split and failure cases

This table is a design analysis. No additional actor runs during an
attempt. Each row needs a mechanism and a negative test before acceptance.

| Resource | Proposed authority | Failure to rule out |
| --- | --- | --- |
| Versioned wrapper, images and ancestors | Trusted staging authority publishes before the attempt. Existing executor reads and executes only. No update during use. | Shadowed first load, writable parent, old writable mapping, concurrent replacement or mixed diagnostic bytes |
| Approval and consumption state | Owner grants once for the exact reviewed tuple. No local process may mint or reset a grant. Consumption must survive interruption. | Copying a valid digest to a second attempt, restart after uncertain consumption |
| Fresh attempt root | Harness creates and binds one directory. Supervisor receives only the fixed handles. Each lane writes its own outputs. Store worker alone owns its record. | Same-user peer or stale signed version gets another writable handle, replaces a name or observes a different root |
| Retired snapshot | Harness retires the original directory after authoritative custody and writer shutdown. Replacement verifier reads the same directory. | Prior writer survives handoff or verifier receives substituted content |
| Child status | Harness waits only for Supervisor. Supervisor waits only for fixture. The worker and verifier have no lifecycle authority. | Process-wide signal change, automatic reaping, another status consumer or unexplained runtime path |

Option 2 directly addresses the first row only. Moving the receipt beside
protected executables cannot make its consumption state durable by itself.
Separating writable evidence into another ordinary same-user directory
would reproduce the old problem there. These are explicit stop conditions.

## Proposed next checkpoint

The [Gate 1A and 1B results](C5B19_GATE1_FEASIBILITY.md) record the
subsequent checks. The two custody premises remain **BLOCKED**.

1. **Validate the authority table before coding.** Name the trusted staging
   authority, unprivileged executor, evidence writer and verifier. Specify
   who can create, update, rename, delete and retain handles in each area.
   Use a fixed, independently protected image location for the wrapper
   and four executables and one separate writable attempt root. Include
   ancestor directories, loader inputs and stale versions. Keep the
   daemon out. No runtime installer, new helper or second child.
2. **Test the design against a refusal matrix offline.** Require protection
   before first load and through final use. Model a changed ancestor,
   stale image, retained writer, mixed configuration, wrong attempt root,
   concurrent update, replaced snapshot, reused grant and interrupted
   handoff. A mode check or a successful model alone cannot establish
   platform enforcement. Record which platform control enforces each row,
   what evidence is available, and what still needs a named authorized host.
3. **Bound the runtime investigation now.** For each parent, inventory
   initializers, loaded dependencies, callbacks and every wait or signal
   disposition writer from before creation through authoritative reap.
   Account for the four unresolved weak dependencies in the prior report.
   Reject any unexplained interval, automatic reaping or competing waiter.
   Require compatible, owner-approved soft and hard descriptor limits
   before initialization and verify the effective values before spawn.
   Model a changed limit and values at 65536 and 65537. Refuse mismatch
   without changing user limits. If any premise stays open, name the
   first unproved component and stop before release work.
4. **Return for a decision.** Require independent Gate 1 review of both
   custody arguments. Then specify the exact Gate 2 paths, identity and
   update rules, grant consumption, descriptor and cleanup contracts,
   runtime pins and tests. Recheck the ecosystem policy and record any
   new architectural authority in an ADR before adoption. Require
   independent packet acceptance and separate implementation approval.
   Rebuild and review changed bytes before any later request for one
   ordinary attempt. Uncertain attempts preserve evidence and never retry.

Confidence is high that the current same-owner checks are insufficient
and moderate that option 2 minimizes rework. Availability of protected
staging, isolation of writable evidence and runtime closure on the named
host remain unknown. If no arrangement meets all three, keep the
experiment offline and return the failed premise to the maintainer.
