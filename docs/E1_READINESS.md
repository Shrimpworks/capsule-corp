# E1 prerequisite reconciliation

December 14, 2026 · Offline preparation **PASSED** · Run **BLOCKED**

The [proposal](E1_AUTHORIZATION_PROPOSAL.md) passed independent design
review. **Do not request a probe run yet.** The first dependency is an
offline correction to the experiment fixtures. Even fresh signatures
over the archived code would leave the cleanup and denial checks incomplete.

The [review draft](E1_MANIFEST_DRAFT.json) has SHA-256
`2c52ee8bed3c36ef922f5f7db05c7148e7f435e0b6422192b6b88335d4428753`
over raw file bytes including the final LF. It is a checklist with zero
permitted commands. Null means unknown and blocking. Historical values
are comparison data only. Never feed this draft to a runner or turn it
into permission by changing a flag. The frozen matrix and proposal are
bound by file hashes. Any change requires reconciliation and review.

## What the retained evidence supports

Read only public-safe files at the pinned revisions. Matched the E0
manifest to the signed preflight input hash, the probe source to E0's
inventory and the receipt to its own archive inventory. No local host,
private profile, key, bundle or platform state was inspected.

| Evidence | Disposition |
| --- | --- |
| [E0 construction](https://github.com/Shrimpworks/capsule-experiments/tree/dee784d40684100f8315720fab9a5cd3399f492b/experiments/macos-installation-i2b3-supervisor-authority-epoch-e0) | **PASSED** for unsigned construction. Keep its identities, sentinel bytes and negative cases as references. |
| [August 12 receipt](https://github.com/Shrimpworks/capsule-experiments/blob/ee00ae2abbce64ae6458b82d0b53d904ee39aeb6/experiments/macos-installation-i2b3-supervisor-authority-epoch-e1-signed-profile-preflight/evidence/result.json) | **PASSED** as historical no-launch preflight. Mac 26.5.2 (25F84), arm64, SDK 26.5. The draft separates all three role projections and preserves their CDHashes and file hashes. The certificate ends August 4, 2027, before both current profile expiry dates. Dates alone establish no current eligibility. |
| [Archive inventory](https://github.com/Shrimpworks/capsule-experiments/blob/ee00ae2abbce64ae6458b82d0b53d904ee39aeb6/experiments/macos-installation-i2b3-supervisor-authority-epoch-e1-signed-profile-preflight/manifest.json) | **BLOCKED** for exact reuse. The receipt's currentSupervisor.entitlementsSha256 has 62 hex digits. The request plist has a 64-digit hash. Never repair by inference or substitute requested for effective entitlements. Retain the original receipt unchanged. Require attributable readback or new evidence. |
| [Legacy binding](MACOS_INSTALLATION_I2B3_SIGNING_PREFLIGHT_AND_STALE_PROFILE_BLOCKER.md) | UUID, CMS, Team, certificate and named device corroborated. Exact legacy expiration and device-list digest are absent from the August 12 receipt. Earlier stable probe CDHashes cannot replace this negative control. Profile wildcard allowances never select effective role groups. |
| [Disposition of signed artifacts](https://github.com/Shrimpworks/capsule-experiments/blob/ee00ae2abbce64ae6458b82d0b53d904ee39aeb6/experiments/macos-installation-i2b3-supervisor-authority-epoch-e1-signed-profile-preflight/README.md) | **BLOCKED**. Signed copies were removed. Profile retention outside Git was reported only then. There is no reusable sealed tree or complete command manifest in this evidence. |

## Required offline work before a platform decision

The experiment maintainer should prepare a separately reviewed revision
in the experiments archive. Keep the [original source](https://github.com/Shrimpworks/capsule-experiments/blob/dee784d40684100f8315720fab9a5cd3399f492b/experiments/macos-installation-i2b3-supervisor-authority-epoch-e0/sources/probe/authority_epoch_probe.m)
immutable. Require synthetic refusal tests for each condition below.

1. **E1-09–12.** Pin the static verifier and inert group fixtures. Verify
   all roles and negative substitutions before any launch. Coordinator
   stays static. Split profile permissions from effective memberships.
2. **E1-01–03 and 14.** The source tolerates existing parent and sentinel
   entries. Cleanup unlinks by name. Require exclusive creation, a
   per-session creation record, identity and contents checks before
   removal, and positive absence readback. Stop on preexistence,
   replacement, alias or uncertain ownership. Permit no broad cleanup.
3. **E1-04–08.** Exit 74 covers both errors and unexpected successes.
   A failed mapping can follow a successful writable open. Require a
   separate observation for every acquisition and suboperation. Stop on
   first unexpected access, even if a later step fails. Freeze exact
   refusal stage, OS error class, exit, pre/post owner checks and retained
   rights per operation. Missing targets, unrelated failures and prompts
   cannot count. Bind E1-06's attempted names (legacy-stable-sentinel,
   e1-link-attempt, e1-rename-attempt) to the current test parent only.
   No successful foreign entry is permitted. Preserve unexpected residue.
4. **E1-15.** Define a reviewed, narrowly scoped baseline and final
   inventory of the exact experiment service, process history, installation
   locations, keys, roots, owners and stores. Require complete observation
   through cleanup. A source audit, an empty log or a final process snapshot
   cannot establish absence. No authorized Keychain inventory method is
   established. If independent absence cannot be shown without prohibited
   access, stop before launch and return the scope question to the owner.

## Decision sequence

- **Experiment reviewer** verifies the revised unsigned packet, negative
  vectors, cleanup and inventory plan. Changed code invalidates old signed
  hashes. Explicitly revise and review the frozen input baseline before
  accepting any new values. Never silently relax the exact-match rule.
- **Owner** separately considers a no-launch preflight covering only the
  exact target, private material checks, necessary signing and controlled
  retention through a later decision or expiry. This would need its own
  cleanup plan and grant. E1 grants none of those operations. Require
  strict current readback, valid device and certificate bindings throughout
  the window, exact peer requirements, whole-bundle inventory hashes and
  role-specific effective entitlement hashes. Keep private bytes outside Git.
- **Operator and stop owner** complete a new immutable manifest with every
  binding, reviewed command and result table, local destination and session
  field. Proposed ceiling is one pass, no retries, ten minutes total,
  thirty seconds per row including subchecks. Reserve the final two minutes
  for cleanup and absence only. Start no row that cannot fit. Earlier stops
  apply immediately. On expiry preserve uncertainty and stop all operations.
- **Owner** may then separately approve the exact final digest, scope and
  UTC window once. Bind the decision externally, consume before the first
  operation and reject replay, drift or incomplete evidence. No implied
  renewal. E1-13 remains excluded. Independent evidence review and C3c
  remain separate decisions. No installed acceptance or guest authority follows.
