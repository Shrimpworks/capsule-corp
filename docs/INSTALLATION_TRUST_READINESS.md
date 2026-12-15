# Milestone 7 preparation — installed identity and trust

December 14, 2026 · Offline preparation **PASSED** against 06a2b37.
Installed identity separation, Milestone 7 acceptance and live work **BLOCKED**.
Owner-only internal alpha **IN_PROGRESS — TRENDING_GOOD**.

A fresh GPT-6.3 Astra High reviewer passed this offline preparation
against the E1 packet. See the [review record](OFFLINE_INPUT_CUSTODY.md).

The [offline design review](MILESTONE_7_DESIGN.md) reconciles the storage
and authority candidates. The [E1 proposal](E1_AUTHORIZATION_PROPOSAL.md)
specifies the retained target and the inputs still needed before a grant.

**Recommendation.** Keep versioned Supervisor authority as the candidate.
The next evidence question is whether a runnable legacy Supervisor can
still change a fresh identity's private state. Preserve the signed preflight.
Do not begin protected-store implementation or promote either proposed ADR.
This document grants no permission to run a probe, sign, install or launch.

## 1. Starting evidence and boundaries

- [Stable-identity observation](MACOS_INSTALLATION_I2B3_SIGNING_PREFLIGHT_AND_STALE_PROFILE_BLOCKER.md)
  and [ADR-0045](adr/0045-select-versioned-supervisor-authority-epochs.md)
  rule out rotating only the profile under the stable identifier. That
  exact path is **NO_GO** because stale write authority survived.
- The [frozen E1 packet](MACOS_INSTALLATION_I2B3_SUPERVISOR_AUTHORITY_EPOCH_EXPERIMENT.md)
  owns all names, bytes, versions and oracles. Its E0 construction and
  [signed readback](https://github.com/Shrimpworks/capsule-experiments/tree/ee00ae2abbce64ae6458b82d0b53d904ee39aeb6)
  **PASSED** for their exact inactive scopes. Neither observed container separation.
- C3b concerns access to disposable private containers. It cannot settle
  [C5b19 launch origin](adr/0049-park-c5b19-native-candidate.md), prove
  sender identity, activate approval or establish guest teardown. Keep
  those gates independent. No permission carries from one gate to another.

## 2. C3b E1 evidence request for later owner decision

Before requesting a run, the experiment owner must name one owned,
isolated Apple-silicon Mac and record OS/build, architecture, SDK,
Team, channel, certificate fingerprint, device binding verification,
profile UUIDs/digests, exact probe revisions and hashes, isolation,
stop owner and cleanup budget. Reconcile these with the frozen packet
and signed preflight. Keep raw profiles, credentials, device identifiers,
private URLs and unrelated data outside the evidence bundle. Any missing
binding or changed input requires reconciliation before authorization.

The narrow request would cover E1-01 through E1-12 and E1-14 through
E1-15 only. No portal registration, consent, Coordinator launch, live
Keychain operation, service registration, protected root, owner, store,
attempt, network or guest. Require a fresh explicit grant before any
platform action. The following groups preserve the packet's prelaunch
checks ahead of container operations.

| Cases | Evidence required | Stop or disposition |
| --- | --- | --- |
| 09–12 | Recheck signatures, profiles, exact effective groups, hardened runtime, absent debug entitlement, label and requirements. Inert queries name their exact group. Stable-ID substitution, mixed service/group and wrong sequence refuse. | Any mismatch, wildcard, extra authority or ambiguous readback stops before launch. |
| 01–03 | Only current and legacy Supervisor probes obtain their own platform-selected URLs and create and read their exact disposable sentinels. Both self-controls succeed and container identities differ. | Shared identity, unexpected existing contents, guessed location or unusable negative probe invalidates the comparison. |
| 04–07 | Legacy access to the current sentinel must deny open/read, truncate/write, create/link/rename and retained writable descriptor or mapping acquisition. | Require classified OS refusal, unchanged bytes and namespace and no retained authority for each row. |
| 08 | Current access to the legacy sentinel must deny symmetric read and write. | Require the same denial and unchanged-state evidence in reverse. |
| 13 | Excluded. A consent-granted negative would require a separate decision and quarantine. | Stop at any prompt. Never count consent as a passing observation. |
| 14–15 | Each owner removes only its own experiment-created sentinel. Recheck absence and inventory residual metadata and all forbidden effects. | Preserve ambiguous residue. Stop for owner review if cleanup or final absence is uncertain. |

For each case retain the case ID, exact actor and target identities,
command and exit status, expected and observed result, refusal class,
before/after digests, retained-right disposition and cleanup readback.
Stop immediately on first unexpected access or mismatch. Record skipped
rows. A crash, prompt, timeout, wrong denial or missing observation is
**BLOCKED**. Determinate legacy mutation without elevated consent or
proven inability to provision the required identities makes this exact
candidate **NO_GO**. Missing profiles alone are **BLOCKED**.

Require independent review of the complete row ledger, identity readbacks
and final absence inventory. Pin any future one-time harness and evidence
to an immutable experiments archive commit. A **PASSED** result supports
only the named development identities on that exact host configuration.
It grants no replacement, distribution or production security claim.

## 3. C3c decision record to prepare offline

After sufficient C3b evidence, the maintainer must decide both
[ADR-0038](adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
and ADR-0045. Both remain Proposed. Record the disposition separately
for each and demonstrate consistency before C6a.

| Decision | Required resolution |
| --- | --- |
| Accept | Bind the one-shot Coordinator ceremony to one versioned authority descriptor. Freeze exact installation and Supervisor identities, epoch, signed roles, groups, service, engine and genesis version. |
| Amend | Name the changed assumption, revise the descriptor and affected replay, replacement and negative fixtures, then requalify any changed identity or authority. |
| Reject or supersede | Keep protected creation disabled until a reviewed successor closes stale authority, sole ownership and forward transition. No fallback to stable identity, a shared group store or a guessed path. |
| Evidence insufficient | Keep C3c **BLOCKED**, name the exact missing observation and request only that bounded follow-up. |

Freeze the distinction between a fresh bootstrap and ordinary open.
The Coordinator alone constructs and signs the request and final record.
The Supervisor alone journals admission, creates and locks its private
root, verifies genesis and returns a typed observation. Preserve exact
envelopes and canonical replay identity. Death, expiry after admission
or response loss cannot create a second authority. Ordinary open must
never create, adopt or repair state. Retired authority cannot reopen.

Reconcile proposed fixed-v1 bootstrap with the selected engine, later
storage formats and Milestone 6 input custody before choosing a store.
Specify generation, capacity, disclosure and transition rules. Test
unknown, mixed, replaced, missing and interrupted states with attempts
disabled. The [threshold checker](INTERNAL_ALPHA_FIXED_STORE_STOP_POLICY.md)
alone cannot enforce persistent stop policy or authorize restore.

## 4. Separate later evidence gates

1. **Protected state.** After C3c, require distinct authorization for
   installed key, service and root experiments. Check old/new role
   separation, exact key groups, exclusive owner, descriptor-relative
   identity rechecks, pre-attempt verification, crash replay and cleanup.
   Keep attempts disabled through bootstrap.
2. **Authenticated IPC.** Freeze the versioned CLI installation profile.
   Apply [ADR-0044](adr/0044-select-private-xpc-internal-alpha-cli-adapter.md)
   and [ADR-0029](adr/0029-select-authenticated-local-ipc-topology.md).
   Deny wrong peers, roles, purpose, epoch and method before application
   effects. Preserve bounded admission and independent Broker readback.
   The daemon receives no approval key or execution authority.
3. **Native approval.** C6b1c signed readback is inactive. Follow the
   [Broker evidence brief](BROKER_LIVE_SIGNING_EVIDENCE_BRIEF.md) for
   a separately authorized disposable target. Require fresh user presence,
   cancellation and focus-loss refusal, no software fallback, same-byte
   verification, one-use consumption and no key residue.
4. **Convergence.** Only after these gates and a separate owner decision
   may an installed no-guest integration be considered. Require independent
   review of failures as well as success. Preserve the
   [alpha exit criteria](ALPHA_VERTICAL_FLOW_READINESS.md) and the hold
   on runtime, guest and product admission.
