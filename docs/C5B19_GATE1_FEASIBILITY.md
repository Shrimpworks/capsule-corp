# Gate 1A and 1B feasibility results

December 14, 2026. Decision owner is the Capsule maintainer.

**PASSED** for the bounded investigation and offline reproductions.
**BLOCKED** for both Gate 1 premises, Gate 1 acceptance, successor
implementation, revised Gate 2 approval, Gates 4B–6 and product use.
[Original D1–D4 acceptance](C5B19_GATE3_HANDOFF.md) covers only the
original offline scope. It does not establish native snapshot parity.

**Continue option 2 as a design candidate.** Separate protected publication
from the writable attempt. Resolve writer shutdown and the lock-file
contract before freezing a successor. Defer option 3. Even the harness
without Go reaches the same system frameworks through its dependencies.
No specific competing runtime waiter was established. Replacing the
Supervisor now would leave the deployment and evidence defects intact.

## Scope and reproduction

The [comparison](C5B19_GATE12_OPTIONS.md) at `c02d5af` defines the question.
The [separate evidence directory](https://github.com/Shrimpworks/capsule-experiments/tree/f429d39d393d997b9e510c5c7eb8c993127c39f0/experiments/typed-guest-transport-c5b19-gate1-feasibility) contains the source
pins, commands and limits. The original [20-file tree](https://github.com/Shrimpworks/capsule-experiments/tree/5efead56ab41a960ba9f2983d0b908fb7a89ea68/experiments/typed-guest-transport-c5b19-benign-teardown)
was unchanged. On the [prior ordinary profile](C5B19_GATE4_CLOCK_CUSTODY.md)
we compiled isolated predicates using synthetic data, checked a proposed
state model, and read the ordinary images and platform metadata statically.
No installation, profile change, grant, live experiment or guest was used.

## 1A — Deployment and evidence

### Two discrepancies in the current tree

1. **Owner lock.** The first publish uses Worker.publish → effects.Lock
   → c519_owner. The native worker creates an empty regular file named
   `owner` and holds its lock through exit. Releasing the descriptor
   leaves the entry. The harness renames the whole directory. In the
   isolated Go test the original exactSnapshot accepted ten placeholders
   and rejected the same set plus `owner`. This predicts rejection of
   the native success layout. It does not invalidate the previous
   synthetic classification counts. Those cases omitted the entry.
2. **Writer lifetime.** The original release_sources closed four spawn
   copies and the pipe reader in the fake-close test. The harness caller
   still holds the two original writable control and worker handles at
   retirement. Successful replacement or exit ends their lifetime.
   Close-on-exec does not prove shutdown before rename. No actual
   modification or verifier inheritance was observed.

### Proposed handoff ledger for the next packet

| Interval | Permitted authority | Required refusal or preservation |
| --- | --- | --- |
| Before first load | Trusted prepublication freezes the wrapper, image chain, ancestors and loader inputs. The unprivileged executor cannot replace them. | Reject stale versions, retained write access, mixed images or uncertain update exclusion. |
| Grant and attempt creation | The owner authorizes the exact tuple. An independently protected one-use record binds the new evidence parent and attempt. | Refuse copied requests or uncertain consumption after interruption. No local receipt may reset authority. |
| Successful Supervisor transfer | Supervisor receives only the prescribed directory, lane writers and cancel reader. Harness retains its directory anchor, own logs and cancel writer. | Close both original lane writers as well as copies and reader. Latch any uncertainty, preserve containment and reap obligations, prohibit clean retirement. |
| During custody | Only the named lane writes its outputs. The single worker needs directory create and rename rights for its record. | Deny other writers, stale identities, retained mappings and competing access. Separate directories alone cannot enforce this. |
| Reap and retirement | Require worker shutdown, authoritative reap, no outstanding writer and identity-bound retirement. Preserve `owner` as expected evidence of the directory layout. | Validate the exact empty regular entry, owner, mode, links and original identity. Its presence cannot prove lock ownership. Reject omission, substitution, a remaining candidate or extra file. Preserve uncertainty. |
| Verifier replacement | Bind the evidence parent separately from the image location. Keep the original directory as read-only stdin and null outputs. | Current relative snapshot lookup assumes a shared working directory. Reject a substituted parent, retained writable authority or interrupted handoff. |

**Platform gap.** [ADR-0029](adr/0029-select-authenticated-local-ipc-topology.md)
allows trusted prepublication. It does not implement that guarantee.
The [stable container](MACOS_INSTALLATION_I2B3_SIGNING_PREFLIGHT_AND_STALE_PROFILE_BLOCKER.md)
failed the stale-profile test. The [versioned successor](MACOS_INSTALLATION_I2B3_SUPERVISOR_AUTHORITY_EPOCH_EXPERIMENT.md)
has preflight evidence only. Proposed [ADR-0045](adr/0045-select-versioned-supervisor-authority-epochs.md)
keeps the bootstrap group IPC-only. Do not put attempt state there.
A role-limited writable evidence location shared across these exact
components, with peer and prior-version exclusion, remains unproved.

## 1B — Parent runtime and limits

The retained dependency digest matches the previous four-root graph.
Each parent reaches 164 names including itself without weak links.
The harness has eight images listing initializers and the Supervisor
nine. Including weak links gives 604 names each, four unresolved
(libobjc-env, libmlc_rt, IntelligencePlatformLibrary_AppleInternal,
RemoteProcessingBlock). The digest covers UUID and dependency metadata.
The separate inventory text records selected imports and initializers.

The first common gap is libSystem initialization and later callbacks.
The harness reaches Foundation via libSystem, libxpc and CoreFoundation.
The Supervisor reaches it via CoreFoundation. Foundation imports waitpid
and signal. These facts establish neither a call nor its target, argument
or timing. The direct wait sites and Go archive initialization reviewed
[previously](C5B19_GATE4_CLOCK_CUSTODY.md) remain narrow evidence.
The pinned runtime's default SIGCHLD forwarding path returns for the
ignore flag. Exclusive waiting and disposition stability across the
last check and the action remain unproved. Keep the verifier premise false.

**Proposed limit rule.** Check a finite owner-approved equal soft and
hard RLIMIT_NOFILE before runtime initialization and before each spawn.
Require sufficient descriptor headroom independently. Four temporary
copies need simultaneous descriptors at or above ten. Check the effective
table bound separately. The fixture floor of four is insufficient to
size the harness. Refuse mismatch without silently changing any limit.

| Soft / hard | Go attempts a write after successful query | Proposed decision |
| --- | --- | --- |
| 65536 / 65536 | No | Eligible only with stable readback, compatible table and headroom |
| 65537 / 65537 | No | Refuse above ceiling |
| 65536 / 65537 | No | Refuse unequal pair |
| 65535 / 65537 | Yes | Refuse before initialization |

The pinned syscall.init.0 calls Getrlimit, adjustFileLimit and setrlimit.
These are model results for the branch condition, not observed values or
successful writes. No shell limit or application option proves inheritance.

## Review and next decision

See the later [Gate 1 revision verdict](C5B19_GATE1_REVISION.md) for
the isolated corrections and unresolved authority requirements.

The fresh GPT-6.3 Astra High assessment confirmed both source findings
and the static evidence boundary. It identified two model gaps. I
reproduced a changed publication passing at finish and a fresh copy being
reserved twice. The revised model compares the publication tuple at both
ends and tracks consumption separately from caller facts. It rejected
nine precondition cases, sixteen handoff faults, replay and simulated
restart. Atomicity, retained spent state and continuous exclusion are
explicit assumptions. Fresh GPT-6.2 Sol High review (instance 2 of 3)
**PASSED** the two model corrections at `f429d39`. No actual authorization implementation exists here.

Before a revised Gate 1 decision, require a named platform arrangement
for staging and writable evidence, a durable one-use mechanism and an
argument covering both parents' runtime intervals. Start with the
libSystem callback boundary common to both. If an unavoidable competing
path is identified, isolate that dependency for option 3 review. If the
only solution changes authority or requires a helper or process, obtain
an ADR decision first. No implementation, grant or launch follows from
this assessment.
