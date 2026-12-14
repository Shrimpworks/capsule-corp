# Milestone 5 — from offline walkthrough to owner-only alpha

December 14, 2026 · Integration and assessment **PASSED**.
Internal alpha **IN_PROGRESS — TRENDING_GOOD**. Product admission and live execution **BLOCKED**.

**Recommendation.** Consolidate the reviewed work. Stop expanding the practice UI.
Next prove that the exact inline input survives registration, restart and
attempt selection. Prepare the installed identity decision separately.
Keep the current native timing experiment parked. No decision here amends
an ADR or authorizes installation, keys, services, probes or execution.

## 1. Integration and review

The four milestones are one linear history with a fifth prerequisite.
The integration branch `codex/alpha-readiness` preserves these commits and
targets `main` at `20efae8`. The combined draft is the recommended merge
vehicle. No dependency updates, product Go changes or new services were
introduced by the four milestones. The 25-file milestone diff is docs,
Go tests, offline scripts and package commands.

| Draft | Reviewed head | Contribution and boundary |
| --- | --- | --- |
| [#423](https://github.com/Shrimpworks/capsule-corp/pull/423) | `67b8517` | Gate 4 review and parking decision, including ADRs 0048 and 0049. Required context for the stack. |
| [#424](https://github.com/Shrimpworks/capsule-corp/pull/424) | `7f58f95` | [Submission](OFFLINE_BROKER_PREVIEW.md) to separate Broker readback on two fixtures. |
| [#425](https://github.com/Shrimpworks/capsule-corp/pull/425) | `1d1d22c` | [Review](OFFLINE_APPROVAL_EXPERIENCE.md) with local decisions, cancellation and expiry. |
| [#426](https://github.com/Shrimpworks/capsule-corp/pull/426) | `d771fb2` | [One attempt](OFFLINE_ATTEMPT.md), interrupted lifecycle and completion retry. |
| [#427](https://github.com/Shrimpworks/capsule-corp/pull/427) | `e278536` | [Results](OFFLINE_RESULTS.md), damaged-copy refusal, restoration and unsigned evidence. |

At inspection all five drafts were open and mergeable against their
immediate bases. Each milestone showed four successful checks, the
prerequisite seven. The nightly Go check was skipped on each. No submitted
GitHub reviews were listed. The scoped independent reviews recorded with
the milestones are separate from approval of the combined diff.
Before merging, compare the combined head with each source tip, recheck
the current base and required checks, resolve review findings and verify
the resulting main tree. Retire redundant drafts only after integration.
Do not also land the individual stack.

**Integration check.** [The regression](../scripts/offline-attempt.test.mjs)
builds both pages and compares each public projection field by field.
Only the registration ID differs. The walkthrough needs the pre-signed
fixture's registration. Neither page transfers an approval to the other.
Both 118-byte canonical inputs match their respective SHA-256 commitments.
This comparison reconstructs public known answers from test data. It does
not retrieve retained input from the Supervisor.

## 2. Assessment against the original goal

The [project success criteria](PROJECT.md#success-criteria) and
[ADR-0040](adr/0040-freeze-owner-only-internal-alpha-posture.md)
define a useful first user as the owner on one named Apple-silicon Mac.
That owner must be able to submit a new dependency-free UTF-8
`main.mjs` (maximum 262,144 bytes) with bounded JSON, inspect and approve
the exact work, and obtain a bounded, attributable result from a fresh
Linux/arm64 guest. Concurrency is one. A lost response must never buy
a second execution. The agent gets a fixed summary. The full result stays
user-only by default.

**Usability test today.** Run `pnpm walkthrough` and open
`dist/offline-attempt.html`. Review proposal 01, inspect the outcome,
compare its damaged copy and switch to proposal 02 for refusal. This
teaches the workflow. An owner cannot substitute a new job, inspect
input values, authorize it, run it or receive actual output. The build
already ran both scenarios. The page only selects stored examples.
There is no trustworthy percentage complete or release date while
installed authority and evidence of teardown remain unresolved.

## 3. What can transition

| Area | Reuse or preserve | Remaining production gate |
| --- | --- | --- |
| Submission and limits | [Resolver](../packages/protocol/src/job-proposal-resolver.ts), exact plan bytes, deterministic role checks and rejection vectors | Replace hard-coded trust, profile and policy in the [test planner](../scripts/offline-preview-planner.mjs). Authenticate the bounded [private XPC adapter](adr/0044-select-private-xpc-internal-alpha-cli-adapter.md). Reject unsupported limits without clamping. No HTTP mutation path. |
| Registration | Exact source, manifest and role checks in the [facade](../internal/execution/authorityplane/facade.go) | [FixedStore](../internal/execution/authorityplane/fixed_store.go) is an in-memory oracle. The attempt harness independently re-registers matching plans. A protected transaction must own the bytes and bind the resulting attempt without re-registration. |
| Approval | [Broker projection and verifier](adr/0043-freeze-broker-rendering-and-approval-verification.md), expiry and replay semantics | Native independent readback, safe rendering, fresh human presence for each approval, protected key use and installed verification. C6b1c is signed-artifact evidence only. Never promote browser events, fixture roles or public test grants. |
| State and recovery | Attempt IDs, idempotent replay, lifecycle ordering and [threshold checker](INTERNAL_ALPHA_FIXED_STORE_STOP_POLICY.md) | One protected owner on local APFS, verified startup and pre-attempt guard, persistent stop semantics and measured commit latency. Stop at the first ADR-0040 threshold. Retire identity on store loss. Restoring a test copy conveys no product restore authority. |
| Execution | Preserve v19 and v27 fixed experiments, [typed transport](adr/0046-freeze-passive-typed-guest-transport.md) and no-guest fault tests | Admit exact runtime and backend bytes separately. Require a sealed Supervisor adapter, immutable root, real runner identity, no loader, string code generation or ambient authority, exact limits and independent teardown evidence. Fixed experiments do not admit arbitrary input. |
| Output | [Completion-last checks](DURABLE_COMPLETION_CONTRACT.md), replay, digest and refusal vectors | Replace synthetic JSON and fake absence with trusted launcher integrity and authoritative cleanup. Enforce audience separation and [compose signed evidence](adr/0015-supervisor-transcripts-and-composed-receipts.md). Neither the practice page nor the legacy receipt schema is a product consumer. |

## 4. Native decision

Two questions have been entangled. [The original timing fault](adr/0047-prepare-teardown-obligation-before-launch.md)
concerns delayed publication blocking teardown. The current six-role
experiment cannot yet prove **which invocation may start**. Two genuine
processes can arrive in either order. Swapping the intended one while
holding observations fixed must change the authorization decision.
A matching image, UID, nonce or first arrival cannot make that selection.

- **Preferred if evidenced.** An OS enforcement contract must identify
  its owner, enforcement point, scope and lifetime and exclude alternate
  jobs and duplicate starts before authority. The retained evidence lacks it.
- **Fallback if independently rooted.** A parent must itself pass the
  same origin test and bind the intended child before lookup or any right.
  Reassess inheritance, duplicate parents, loss, process budget and
  authority. A new helper would require an ADR.
- **Do not pursue as shortcuts.** Supervisor self-admission is circular
  in this topology. A bearer capability, different transport or different
  guest backend alone cannot establish the original recipient. More timing
  simulations cannot answer a launch-origin question.

Keep [ADR-0049](adr/0049-park-c5b19-native-candidate.md) in force. No new
platform evidence was gathered. If neither route meets the
[Gate 4R exit test](C5B19_GATE4R.md), leave Gates 4B/4C closed to runs.
A separate teardown design could be considered only with equivalent
pre-launch ownership, bounded stop independent of storage, authoritative
absence and recovery evidence under a newly reviewed decision. No such
replacement is accepted. If origin evidence arrives, reassess message
sender and receiver custody, affected Gates 1–2, Gate 3 replay and
ordinary-first qualification before requesting any run.

## 5. Recommended sequence and decision points

1. **Milestone 6, offline input custody.** Protocol and Supervisor owners
   should first specify the versioned change. The resolver retains canonical
   bytes, but the test planner returns their digest and the plan binds length.
   The current registration holds no input bytes. Prefer atomic custody
   alongside source over late caller resupply. Compare a separately sealed
   immutable reference only if the bounded store cannot meet its budget.
   Specify audience, retention, capacity, expiry, epoch, migration and
   method caps. Budget before implementation. At the ADR-0046 payload
   ceilings, 16 pairs of 256 KiB source and 256 KiB input would consume
   the entire 8 MiB active-store stop limit before metadata if held
   inline. This is a sizing bound, not a measured capacity. Refuse early
   when space is insufficient. Never silently shrink approved limits.
   Decide explicitly whether the Broker can show values.
   Preserve digest-only disclosure until the coordinated change is reviewed.
   Reconcile ADRs 0029, 0040, 0043, 0044 and 0046 before changing contracts.
   No new Supervisor responsibility without an ADR.
2. **Offline acceptance for that design.** With public fixtures, prove
   submission through independent readback and attempt-ID-only selection
   from one retained record. Require exact source and input after reopen,
   denial of crossed or same-length altered bytes, oversized input,
   stale epoch and partial writes, and one attempt after response loss.
   Use the existing matching grant only. Keep alternate cases negative.
   If no coherent store fits, stop at the design finding. No fabricated
   approvals, hidden data in agent summaries or browser authority.
3. **Parallel installed-trust preparation.** Prepare the C3b E1 identity
   separation matrix and C3c decision packet offline. The signed-profile
   preflight does not establish installed container separation. A later
   separately authorized matrix must pass before disposition of proposed
   ADRs 0038 and 0045 and freezing bootstrap, epoch, create/open and
   storage bindings. Follow [ordered closure](ALPHA_VERTICAL_FLOW_READINESS.md#ordered-closure).
4. **Installed no-guest checkpoint, separately authorized.** After C3c,
   join authenticated CLI, protected Supervisor state and native Broker
   with the no-guest backend. Require real peer rejection, fresh presence,
   single consumption, stop limits and restart evidence. This would prove
   installation and authority without admitting a runtime.
5. **Execution and release, separately authorized.** Converge only after
   independent teardown evidence and C7 exact profile admission. Qualify a
   sealed known answer before arbitrary source. Exercise the minimum
   hostile, denial, cancellation, replay and restoration corpus on the
   exact signed installation with a fresh guest per attempt. Any unknown
   integrity or absence state blocks ordinary success. Require a usable
   owner result, fixed agent summary and verifiable composed receipt
   before declaring alpha.

Defer TypeScript, packages, file artifacts, additional users, distribution,
updates and restore. Host Oxc R4/R5 and F6 remain outside this narrow
path only under ADR-0040's restrictions.

## Verification

Local CI and all 314 Node tests passed. The author checked the PR ancestry and check summaries, compared the
milestone diff against `67b8517`, and ran the combined local gates against
`20efae8` with Go 1.26.12. Reproduce with `pnpm install --frozen-lockfile`,
`make ci CI_BASE=20efae8`, `pnpm test`, `pnpm preview`,
`pnpm review:offline`, `pnpm simulate` and `pnpm walkthrough`.
The focused integration check runs with `node --test scripts/offline-attempt.test.mjs`
after the protocol build. The full lint audit separately reports 50
existing revive findings. Changed-code lint is clean.

The author also ran the Milestone 4 local offline Chromium checks for
keyboard interaction, switching, damaged and original records, refusal,
cancellation, expiry and widths from 320 to 1280 pixels. The sampled
automated accessibility checks reported no violations. Browser tools
are local verification aids. No new native test, hosted approval,
independent review of this assessment or release qualification is claimed.
