# Milestone 3 — simulated attempt, completion and recovery

**PASSED** on December 14, 2026 against 1d1d22c. Scope is two fixed
public examples. Internal alpha remains **IN_PROGRESS — TRENDING_GOOD**.
Live work, installed trust and product admission remain **BLOCKED**.

## Try it

[Milestone 4](OFFLINE_RESULTS.md) extends this page with **Inspect outcome**
and a damaged-copy comparison. The acceptance record below covers Milestone 3.

Run `pnpm walkthrough` after installation. Open `dist/offline-attempt.html`
directly after a successful build. An earlier file may survive a failed
build. On each proposal choose **Start review** then **Simulate approval**.

- Proposal 01 reveals one recovered attempt, the six simulated operations
  and a stable completion digest. Compare the registration with the
  verification details. The result is synthetic JSON.
- Proposal 02 shows a binding refusal. Its source and input differ and
  the existing public envelope belongs to proposal 01.
- Reload and try decline, Escape, switching during review or expiry.
  These end the practice session without revealing an attempt for it.

The tests run before the page opens. The page selects recorded evidence
locally. No event goes to Go. No browser approval, signing, new grant,
guest, user-code execution, job output, receipt or persistent user history
is involved. Both projections remain ineligible. The limits of the
[practice UI](OFFLINE_APPROVAL_EXPERIENCE.md) still apply.

## Evidence and acceptance criteria

1. The [passive submission tests](../internal/execution/authorityplane/offline_review_test.go)
   exercise the compiled planner and separate Broker fetch. This run
   uses deterministic Supervisor test IDs matching the public signature
   fixture and a second distinct registration. Crossed locators must fail.
2. The [integration test](../internal/execution/registeredlifecycle/offline_walkthrough_test.go)
   checks a bounded SHA-256-pinned pair before decoding its JSON. A second
   temporary store independently registers the plans and compares both
   complete registration views, IDs and plan digests. This is a known-answer
   comparison across stores. It provides no installed transport or shared
   transaction. The wrong registration must refuse the public signature.
3. The [recovery harness](../internal/execution/registeredlifecycle/production_approval_integration_test.go)
   loses replies after approval and attempt commits. Reopening must yield
   one consumed approval and one attempt. Drive by attempt ID only.
   Lose the lifecycle commit response and interrupt after fake prepare.
   Require zero early completions, then reopen and recover through
   destruction without cleanup debt. Each fake operation must apply once
   even after terminal replay. The fake backend remains in memory.
4. The existing completion producer commits a fixed result last. Inject
   an indeterminate response after rename. Reopen, verify binding and
   sequence one, retry identically and refuse changed bytes. Require
   an unchanged digest. These are controlled response losses and component
   restarts. No power-loss durability or machine reboot claim follows.
5. The [builder](../scripts/review/build.mjs) requires successful tests
   and pins the exact public projections, attempt ID, operation names
   and completion digest. Review both pins together for any fixture change.
   [Node tests](../scripts/offline-attempt.test.mjs) cover substitution
   and outcome selection. No additional dependency, cryptographic primitive
   or execution authority is introduced.

## Independent review

**PASSED** for the two-fixture simulation. A fresh GPT-6.3 Astra High
reviewer found no actionable defects in the 16-file staged diff
`ad958d7d3fb2ec553e9b7d112aad08cd39605bc9` against 1d1d22c. The reviewer
ran the focused Node test and Go lifecycle and restart tests. After review,
repository lint prompted one static heading fallback in the hidden trace
before the page sets its outcome text. The author reran lint, browser
checks and CI on the corrected implementation.

Author checks included `make ci CI_BASE=1d1d22c`, `pnpm test`, all four
offline commands (preview, review:offline, simulate and walkthrough), a
substituted handoff and unexpected build arguments. All 314 Node tests
passed. Changed-code lint passed. The separate full Go lint audit retains
50 existing revive findings outside the changed files.

Offline Chromium checks covered both outcomes, switching, keyboard
operation, Escape, cancellation, expiry, projection mutation and reflow
from 320 to 1280 pixels. An automated axe scan of ready, pending,
successful simulation and expired states found no violations. This sample
does not establish accessibility conformance or trusted user presence.

The [parked native candidate](adr/0049-park-c5b19-native-candidate.md)
is outside this milestone.
