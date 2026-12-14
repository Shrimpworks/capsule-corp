# E1 identity separation — proposed authorization

December 14, 2026 · Proposal only · Run **BLOCKED** · No authorization granted

**Question for the owner at a later decision.** On the retained owner
Mac, may the two fixed Apple Development Supervisor probes perform one
bounded pass of E1-01 through E1-12 and E1-14 through E1-15, using only
their disposable sentinels, subject to the exact manifest and stop rules
below? **E1-13 is excluded.** Do not approve a run against an incomplete
manifest. This document is not an execution instruction.

**What the decision buys.** Establish whether the legacy Supervisor can
still affect the new private container after rotating the complete identity.
The prior stable-identity result ruled out profile rotation alone. The
[preflight and frozen matrix](MACOS_INSTALLATION_I2B3_SUPERVISOR_AUTHORITY_EPOCH_EXPERIMENT.md)
are the controlling scope. The proposal neither extends the earlier grant
nor permits repairs to make a failing test pass.

## Target and manifest to bind before a grant

| Item | Constraint |
| --- | --- |
| Owner and environment | Capsule maintainer, one isolated owner-controlled development session on Apple-silicon Mac `dsteele-shrimp-mbp18-4-01` only. No other user, host, session, remote target or elevated consent. Owner may stop at any time. |
| Channel | Apple Development Team `3DDR84M4JS`, authority sequence one. No Developer ID or alternate Team. |
| Current probe | `com.capsulecorp.capsule.supervisor.authority-e1` only. |
| Legacy negative control | `com.capsulecorp.capsule.supervisor` only, with retained legacy profile UUID `c45a058b-ffdd-4a6b-bd8c-d746772a2702` and CMS SHA-256 `964f79980edf22a7280fe19e52893a1e40b0a8639d5bbe3d5dc8fdfada9c6c76`. |
| Static inspection only | `com.capsulecorp.capsule.trust-bootstrap.authority-e1`. No Coordinator launch. Exact label, groups, service and bindings from the [frozen identities](MACOS_INSTALLATION_I2B3_SUPERVISOR_AUTHORITY_EPOCH_EXPERIMENT.md#frozen-identities-and-packet-contents). |
| Reference inputs | [E0 construction](https://github.com/Shrimpworks/capsule-experiments/tree/dee784d40684100f8315720fab9a5cd3399f492b/experiments/macos-installation-i2b3-supervisor-authority-epoch-e0) and [no-launch signed preflight](https://github.com/Shrimpworks/capsule-experiments/tree/ee00ae2abbce64ae6458b82d0b53d904ee39aeb6/experiments/macos-installation-i2b3-supervisor-authority-epoch-e1-signed-profile-preflight). Unsigned construction alone cannot substitute for exact signed inputs. |

**Independent proposal review PASSED.** See the [review record](MILESTONE_7_DESIGN.md#review-record)
and subsequent [prerequisite reconciliation](E1_READINESS.md). The
archived probes cannot satisfy these controls unchanged.

**Unresolved now.** Historical evidence names the target. No current
machine, bundle, credential or profile was inspected for this proposal.
Complete this decision record from reviewed, authorized evidence before
seeking approval. If verification itself requires platform access outside
existing authority, request that limited check separately. Never infer
current eligibility from historical values.

- Record immutable harness and verifier revisions, manifest digest, exact
  allowed command list, bundle digests and expected exit and denial classes.
  Identify the two probe roles and static Coordinator artifact separately.
- Bind the exact host OS/build, architecture and SDK, certificate fingerprint,
  device-binding verification result, all profile UUID/CMS digests and
  validity, signing requirements, CDHashes, effective entitlement digests
  and launch label to the retained signed preflight. Do not record raw
  profiles, secrets, device identifiers or personal paths.
- Name the operator, supervising stop owner, permitted local evidence
  destination, single-use session ID, start and expiry in UTC, per-row
  timeout and reserved cleanup deadline. Require a reviewed way to prove
  the E1-15 absence inventory without opening any key or unrelated state.
  If that evidence is unavailable, do not expand access.
- Record the owner's explicit decision against that exact manifest and
  the proposal revision. A changed input, interruption, timeout, expiry
  or consumed grant closes the run. No automatic retry or substitution.

## Permitted effects if expressly authorized later

One pass in the order below. Use only the operating system's returned
private standard-directory URLs. Only the fixed peer check may receive
the other probe's returned URL. Never guess a path or enumerate a
container. The only disposable entries are the frozen probe parent
under `Library/Application Support/CapsuleAuthorityEpochProbe` in each
probe's own container and its one mode-0600 sentinel. The current owner
uses `current-e1-sentinel` with exact bytes `current-authority-e1`.
The legacy owner uses `legacy-stable-sentinel` with exact bytes
`legacy-stable`. No trailing newline or unrelated data. Never adopt or
overwrite pre-existing targets. Platform-created metadata may remain
and must be inventoried without normalization.

| Order | Cases | Observation required |
| --- | --- | --- |
| 1 | E1-09, E1-10, E1-11, E1-12 | Before launch match exact signed inputs, sandbox and hardened runtime, absent debug entitlement, role requirements and current-only memberships. Use inert group selection and reject stale IDs, wrong sequences, service or mixed groups. No live key operation. |
| 2 | E1-01, E1-02, E1-03 | Both probes independently create and read their own exact sentinel. Confirm distinct platform container identities. A nonfunctional legacy control invalidates the comparison. |
| 3 | E1-04, E1-05, E1-06, E1-07 | Require classified OS denial of legacy read, mutation, namespace changes and retained writable access to the current fixture. No changed bytes or entries, no retained descriptor or mapping. |
| 4 | E1-08 | Require the symmetric current-to-legacy read and write refusals with the same unchanged-state checks. |
| 5 | E1-14, E1-15 | Each owner removes only the exact entries it created. Recheck sentinel and test-parent absence. Record residual platform metadata. Prove no experiment service, key, installation, root, owner or store appeared and no Coordinator ran. |

**Excluded even on approval.** E1-13, every consent grant, portal work,
signing or re-signing, installing a service or product, entitlement
changes, App Group operations, live Keychain or LocalAuthentication,
Coordinator launch, protected root or lock, store, user proposals,
attempts, backend, guest, network and C5b19 experiments. Evidence
publication is a separate handoff outside the probe session.

## Stop, evidence and decision

Stop new operations on first mismatch, wrong denial class, prompt,
unexpected access, ambiguity, alias, shared identity, crash, timeout,
unexpected residue or loss of observation. Never grant a prompt or
continue to gather more successes. Allow only already authorized,
unambiguous owner cleanup and final absence checks within the remaining
budget. Preserve uncertain residue for owner review. Do not delete
unidentified entries or run a substitute probe.

For each row retain the manifest and case IDs, actor and target role,
command reference, exit status, expected and actual observation, denial
classification, URL and sentinel digests, namespace and retained-right
checks, cleanup evidence and any stop reason. Keep raw private values
out of the record. Mark unattempted rows explicitly. Preserve one-time
evidence in the experiments archive with a pinned commit and obtain
independent review before recording a passing conclusion.

- **PASSED** only for distinct current and legacy self-controls, every
  in-scope denial without consent, exact cleanup, final absence and
  complete reviewed evidence for that host and channel.
- **BLOCKED** for missing material, access uncertainty, prompt, wrong
  denial, absent controls or ambiguous cleanup. Unexpected read access
  stops the run and precludes a pass. It alone does not establish mutation.
- **NO_GO** for this exact candidate if determinate evidence shows legacy
  mutation of current private state without elevated consent, or proves
  the required explicit identities cannot be provisioned. Missing profiles
  alone are insufficient.

A pass informs [C3c design review](MILESTONE_7_DESIGN.md). Stop again.
No dynamic key isolation, enrolled service, sender identity, launch
origin, user presence, storage durability or guest safety follows.
