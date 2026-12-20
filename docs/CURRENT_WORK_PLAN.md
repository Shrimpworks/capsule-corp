# Current work plan — build the application

## M11 product delivery

**December 16, 2026 · M11 internal-alpha application and CLI delivery PASSED.**
Scope covers local unregistered drafts, CLI and app-model parity and
session-local review. Nothing was registered, approved, signed or run.
Acceptance applies to `main` at `c24f321` plus #447. That commit merged
the #450 sidebar fix and has the same tree as the [owner-tested build](DEVELOPMENT.md#m11-owner-click-check)
at `f62316d`. The earlier `52c2c3b` build showed an empty sidebar.

M11.1–M11.3 merged in #440, #442, #443, #444 and #446. The macOS viewer
opens the bundled Hello example. The CLI validates and previews local
proposals. M11.3 followed the 2026-12-14 owner UI rule with Design A
agreed before building the screens. By owner decision, one line of text
explains why Approve and Run are unavailable.

**M11.4 automated checks PASSED.** The [delivery checks](DEVELOPMENT.md#m114-delivery-checks)
compare all 22 known answers with the core, executable and app model.
Tests cover review navigation, keyboard bindings, accessibility labels,
expiry with an injected clock and direct source references to unavailable
operations. Independent static review of #447 at `014d7f2` found no
required changes. The owner confirmed sidebar controls, draft details,
cancellation, decline, live expiry and empty history after relaunch.
Keyboard-only navigation, focus rings and VoiceOver order remain
**[unverified] on a real Mac**. Installed trust, guest lifecycle and
authenticated submission remain **BLOCKED**.

**Post-M11 follow-ups.** Keep **Create local draft**. The owner approved
correcting or omitting the expiry text on closed drafts, making Hello a
plain row and using a bold title with top-leading detail content. Investigate
divider smoothness and compare the macOS 26 sidebar sliver with system apps.
These items do not block M11.

The [step 2 decision packet](C3C_SUPERVISOR_STATE_OWNER_DECISION.md)
records the 2026-12-19 owner decisions. Start with schema review, then
the approved offline measurement campaign, then a deployment redesign
study. Charge temporary and timing-ledger bytes to the active cap at peak.
Engine, codec and genesis await compatibility review. Proof A still gates
the key and identity questions and C3c. No bytes are frozen.

This section owns the next implementation priority. It supersedes the
research-first handoff in [M10](MILESTONE_10_DELIVERY.md) and the older
task lists below. The [dashboard](STATUS_LANGUAGE.md#current-workstream-dashboard)
owns scoped status. [ADR-0040](adr/0040-freeze-owner-only-internal-alpha-posture.md)
still governs alpha acceptance. No live execution, installation, signing,
credential access or platform experiments are authorized by this plan.

### Where the owner experience stands

| Today | Build next | Keep unavailable |
| --- | --- | --- |
| Hello preview and session-local reviews | Check keyboard-only navigation, focus rings and VoiceOver order on a Mac | Trusted Broker approval, key use and signed evidence |
| Local CLI validation and preview with shared commitments and limits | Preserve parity and refusal checks as the interfaces evolve | Authoritative registration, agent access to user content and execution |
| [Diagnostic SDK](../packages/sdk/src/index.ts) and [MCP catalog](../packages/mcp-server/src/index.ts) | Read-only diagnostics, settings and clear unavailable states | HTTP mutations, fabricated runtime availability and runnable MCP jobs |

### Implementation order and acceptance

1. **M11.1 — open and inspect a draft.** Build the macOS application shell
   and task detail view in product code. Start with a bounded public example
   of one UTF-8 `main.mjs` and inline JSON. Show escaped source, byte length,
   digest, input commitment, requested capabilities and exact limits.
   Label the task **Unregistered draft**. Cover empty, valid, invalid and
   unavailable states. The owner can inspect and dismiss it with no service,
   signing key, installation or execution backend.
2. **M11.2 — prepare from the CLI.** Implement local validation and a
   preview for the same supported proposal. Share expectations across the
   CLI and UI using known answers. Check exact bytes, the 262,144-byte
   source boundary, malformed input and limit refusal. No silent clamping,
   arbitrary file access or forwarding host paths. A local draft has no
   registration ID. Authenticated submission remains a separate gate.
3. **M11.3 — review and revisit.** Add cancel, decline, expiry, task history
   and result inspection views. Distinguish local drafts, labeled public
   examples and unavailable results. Keep draft history session-local
   pending protected persistence. Approval and execution remain disabled
   with reasons. Never create a grant, execution receipt or successful job.
4. **M11.4 — demonstrate the application.** Verify matching CLI and UI
   projections, refusal paths, navigation, keyboard access and absence of
   launch or signing routes with automated tests and independent review.
   Record reproducible build and review steps. Check that the owner can
   explain what would be authorized and why the task cannot run. Record
   any unperformed user or platform checks as outstanding.

**Definition of done.** Deliver buildable application and CLI code plus
integration tests for that journey. A design, mockup or additional HTML
rehearsal alone cannot close M11. Keep test harnesses out of product imports.
A draft preview can never serve as the trusted approval display. That
display must independently fetch Supervisor-registered bytes. Defer the
second simulation installation and keep ADR-0051 Proposed.

### Parallel security work

- **Installed trust — BLOCKED.** Resolve [E1 observation](E1_OBSERVATION_FEASIBILITY.md)
  before signing or requesting a run. Preserve [M7](MILESTONE_7_DESIGN.md)
  gates for custody, state, peers, fresh presence and authenticated IPC.
- **Guest lifecycle — BLOCKED.** Keep [the native candidate parked](adr/0049-park-c5b19-native-candidate.md)
  until new launch-origin evidence warrants review. Runtime admission,
  independent teardown and recovery remain separate obligations.
- Use [M10's delivery order](MILESTONE_10_DELIVERY.md#delivery-order-and-exit-tests)
  for activating protected capabilities. If neither investigation produces
  new evidence, bring the deployment decision back to the owner. Continue
  independent product work. Never substitute a runtime flag or test key.

### Keep this current

At each handoff record what an owner can actually do, the verification
performed, the next demonstrable change and the exact capability still
blocked. Update this section when priorities change and the dashboard when
evidence changes. Keep architecture decisions in ADRs. Prefer product
implementation in the next work cycle. The suggested 65% implementation,
25% platform security and 10% documentation and review split is a planning
aid only. All required checks and independent reviews still apply.

## Prior milestones and evidence

[Milestone 10 offline delivery and planning](MILESTONE_10_DELIVERY.md) **PASSED**.
[PR #437](https://github.com/Shrimpworks/capsule-corp/pull/437) merged at
28e0709 with the reviewed tree. Use `pnpm rehearse` for feedback.
Defer separate simulator qualification. Installed work is **BLOCKED**
on independent observation and launch-origin evidence, among other gates.

[Integrated offline baseline](INTEGRATED_OFFLINE_BASELINE.md) **PASSED**
through [#432](https://github.com/Shrimpworks/capsule-corp/pull/432).
Main tree verified and #423–431 retired.
[M8 offline integration](MILESTONE_8_INTEGRATION.md) **PASSED** through
M8.6. Run `pnpm integration` for clean and interrupted single-registration
histories. [#436](https://github.com/Shrimpworks/capsule-corp/pull/436)
merged at d30dc84 with a matching tree.
[M9 offline preparation](MILESTONE_9_PREPARATION.md) **PASSED**.
Keep using M8. ADR-0051 remains Proposed. Installed operation remains **BLOCKED**.
The [diagnostic proposal](IDENTITY_DIAGNOSTIC_PROPOSAL.md) remains ungranted.
[E1 synthetic readiness](E1_OFFLINE_HANDOFF.md) **PASSED** independent
review. [E1-15 assessment](E1_OBSERVATION_FEASIBILITY.md) found no
permitted complete observer. Keep signing and E1 **BLOCKED**.

[Milestone 7 offline design](MILESTONE_7_DESIGN.md) **PASSED**.
ADR-0050 is Accepted for the custody principle only. The [E1 authorization proposal](E1_AUTHORIZATION_PROPOSAL.md)
is ungranted. The [draft manifest](E1_READINESS.md) still requires a reviewed
native revision and fresh signed evidence before any run request. Installed evidence and C3c remain **BLOCKED**.

[Milestone 5](ALPHA_INTEGRATION_ASSESSMENT.md) **PASSED** for integration
and readiness assessment. [Milestone 6](OFFLINE_INPUT_CUSTODY.md)
**PASSED** for exact input custody and attempt selection.
[Milestone 7 preparation](INSTALLATION_TRUST_READINESS.md) **PASSED**.
Installed evidence and Milestone 7 acceptance remain **BLOCKED**.
Installed identity evidence and qualifying teardown remain separate gates.

[Gate 4R](C5B19_GATE4R.md) **PASSED** through R6. The maintainer
accepted [ADR-0049](adr/0049-park-c5b19-native-candidate.md). Native
C5b19 is parked and **BLOCKED** pending an exclusive OS launch contract
or an independently rooted parent with protected child binding.
The [Gate 4 plan](C5B19_GATE4_V2_PLAN.md) is retained for reentry only.

[Independent product assessment](PRODUCT_WORK_AFTER_GATE4R.md) **PASSED**.
[Milestone 1](OFFLINE_BROKER_PREVIEW.md) **PASSED** through P6 for
offline submission through Broker preview of two public single-file
proposals. Run `pnpm preview` for the test-only demonstration.
Installed CLI authentication, live approval and execution remain outside
that scope. Internal alpha is **IN_PROGRESS — TRENDING_GOOD**.
Installed authentication, product admission and live work remain **BLOCKED**.

[Milestone 2](OFFLINE_APPROVAL_EXPERIENCE.md) **PASSED** through A6
for the offline approval experience. Run `pnpm review:offline` and open
`dist/offline-review.html` locally. Simulated decisions stay in the page.
Product user presence, signing and execution remain **BLOCKED**.

[Milestone 3](OFFLINE_ATTEMPT.md) **PASSED** for
the offline attempt walkthrough. Run `pnpm walkthrough` and open
`dist/offline-attempt.html` to compare recovery with refusal.

[Milestone 4](OFFLINE_RESULTS.md) **PASSED** for offline result inspection,
unsigned receipt preview and audit trail in the same walkthrough.

[Original Gate 3](C5B19_GATE3_HANDOFF.md) **PASSED** through D4. [Gate 4A](C5B19_GATE4_ORDINARY.md) **PASSED** for scope.
Ordinary reproduction and [offline verifier clock checks](C5B19_GATE4_CLOCK_CUSTODY.md)
**PASSED**. Gate 4B and 4C acceptance, first-run
authorization, live testing and product admission remain **BLOCKED**.

See the [work plan history](CURRENT_WORK_PLAN_HISTORY.md) for superseded assignments, recovery notes and earlier checkpoints.
