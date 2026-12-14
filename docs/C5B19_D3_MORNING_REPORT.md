# C5b19 D3 morning handoff

December 14, 2026 · America/Toronto · Started 00:06

## Acceptance update

**D3 — PASSED** for offline simulation at
[8d4fa7e](https://github.com/Shrimpworks/capsule-experiments/commit/8d4fa7e8ee3958d348acf7440cf1f4bca7d8bc0d).
A fresh GPT-6.3 Astra High reviewer verified the corrected timestamps and
regressions. The fatal service tick was 24000101 after setup at 24000100.
Preparation and pre-spawn ingress at 100 and 101 yielded stop ticks 101 and
102 respectively. Neither case spawned. Exact setup remained timely and the
next tick was late. All 125 histories and 14 mutation rejections matched.
This closes the scoped follow-up to the overnight rounds. Live custody and
timing remain untested.

## Historical morning decision

**D3 simulation — `PASSED`. Independent acceptance — `BLOCKED`.**
Gate 3 remains `IN_PROGRESS — TRENDING_GOOD`. Both final reviewers found
issues at `18c99bd`. The corrections at `8d4fa7e` passed local verification
and have not received a fresh independent review. The three authorized rounds
are complete. D4, Gate 4 and execution remain `BLOCKED`.

## The two priority paths

Both [overnight objectives](C5B19_OVERNIGHT_PLAN.md) reproduced in simulation.
The normal run admitted start, stopped at its 1,000 ms wall deadline and
observed absence 1 ms later. When identity publication remained blocked at
site A, cancellation latched stop on the same simulated tick. There was no
start. Absence followed 1 ms later with the write still pending. These are
scripted observations on a 125/3 ns timebase. They cannot predict host latency.

The experiment is separate from the application demo. No native fixture,
guest, live storage test, installed service or product execution ran. The
native objects were compiled only. The simulation used the D2 Go archive
with in-memory storage, separate virtual worker time and synthetic process
observations.

## Verification on the corrected revision

The [archive candidate](https://github.com/Shrimpworks/capsule-experiments/tree/8d4fa7e8ee3958d348acf7440cf1f4bca7d8bc0d/experiments/typed-guest-transport-c5b19-benign-teardown)
on `codex/c5b19-benign-teardown` in
[experiment PR #38](https://github.com/Shrimpworks/capsule-experiments/pull/38)
kept the accepted [D1](C5B19_D1_OFFLINE_CHECKPOINT.md) and
[D2](C5B19_D2_OFFLINE_CHECKPOINT.md) source hashes unchanged.

| Independent D1 verdict | Histories |
| --- | ---: |
| Recorded absence | 42 |
| Invalid attempt, including deliberately malformed histories and capacity padding | 42 |
| Storage pending | 15 |
| Timing violation | 11 |
| Preparation refused | 9 |
| Custody failure | 2 |
| Storage uncertain | 2 |
| Natural absence | 1 |
| Signal uncertain | 1 |
| **Total matching expectations** | **125** |

D1 also rejected an altered preparation generation on each valid history.
Clang undefined-behavior instrumentation on the C sources produced the
same 125 trace hashes. The prebuilt Go archive was outside that instrumentation.

### Control and evidence

- Darwin continuous time is represented by one frozen ratio and separate
  lane watermarks. Arithmetic tests cover exact limits and one-tick changes
  at three ratios plus invalid inputs, regression and overflow.
- Control alone owns application, admission, cancellation, stop, signal and
  same-parent wait evidence. The C translation-unit call graph from creation,
  control service and cleanup did not reach worker service, the Go bridge,
  a join, an allocator or filesystem serialization. This check stops at
  external symbols. Actual linked-runtime behavior remains a later review.
- The sole worker serializes through D2. The matrix covers A–D on both
  identity and terminal at 0/800/1,200/1,600 ms, modeled A–C stalls and
  E/F service delays. EOF, errors, interruptions, duplicate bytes and
  shutdown timeouts have dedicated cases.
- The simulator exercised 6,999 paired waits. A separate trace-writer test
  filled the working budget with 512 other events and checked physical
  lane limits and no overwrite. The harness lane is a synthetic input.
- Fourteen selected compiled variants changed behavior as expected.
  D1 classified the delayed stop as late and rejected the other thirteen.
  The evidence includes exact edits, raw compressed traces and diagnostics.

## Independent review

**Round 1 · GPT-6.3 Astra High — `BLOCKED` on [2f142b8](https://github.com/Shrimpworks/capsule-experiments/commit/2f142b83aff03f9e8d32744d1b0345e9cedccd7f).** All four
findings accepted. The reviewer independently reproduced the initial 93
histories and 14 mutations. The following corrections required a new review.

| Finding | Disposition and retained regression |
| --- | --- |
| Failed identity allowed a signal | Recompute the original creation binding before start and before the exact-child probe and signal. Exercise failed, zero and substituted identity and a change before stop. |
| Only pre-poll time checked at shutdown | Bound the poll by the remaining interval. Sample actual service. Exact two-second EOF succeeds and one tick late fails. |
| The full 14,510-slot budget had only been tested separately | Additional simulated control runs fill 6,999 wait pairs plus 512 other events and try one extra event. D1 checks the budget and rejects the extra slot. Deliberate padding fails lifecycle validation. |
| Receipt could be recorded after absence despite an earlier read | Leave the reply unread when stop wins. Record receipt on the actual read and application separately. Compare the simulated read tick with the recorded tick. |

The second candidate reproduced 101 histories with identical checksums under
C undefined-behavior instrumentation. All 14 mutations were detected again.

**Round 2 · GPT-6.2 Sol High — `BLOCKED` on
[5f92c5f](https://github.com/Shrimpworks/capsule-experiments/commit/5f92c5f3b29768b1c40ac815a500227a97216232).**
All three findings accepted. The reviewer independently reran the 101
histories and 14 mutations and verified the round 1 corrections.

- Validate and record cancellation before selecting deadline service.
  A misbound frame at the exact wall deadline had allowed apparent success.
  At simultaneous valid cancellation and deadline, keep both observations
  and fail closed because D1 cannot credit the combined trigger.
- Configure the worker reply writer as nonblocking. Exercise full and broken
  pipes, short and zero writes. In each case stop can proceed independently
  while control still has no settlement.
- Assemble bounded short reads on worker request and cancellation paths.
  Split frames, partial EOF, excess and readiness faults have dedicated tests.

**Round 3 · paired fresh contexts** reviewed
[18c99bd](https://github.com/Shrimpworks/capsule-experiments/commit/18c99bddaf84f71a9a05dc9a1367b7365a4f2dfc)
independently. The four reviewers had no inherited implementation chat.
No further review round is scheduled.

Both returned **Not ready** on the 122-history revision. Both independently
reproduced the corpus and mutations. Sol reported seeing historical verdict
labels in the metadata during inspection. The two distinct findings are
accepted and corrected in [8d4fa7e](https://github.com/Shrimpworks/capsule-experiments/commit/8d4fa7e8ee3958d348acf7440cf1f4bca7d8bc0d).

- **GPT-6.3 Astra High, P1.** A check at exact setup expiry could precede
  fatal service by one tick and still produce a timely result. The correction
  evaluates lateness at the actual service sample and preserves any earlier
  breach. The new `fatalTick` case now yields a timing violation.
- **GPT-6.3 Astra High and GPT-6.1 Sol High, P2.** Both identified
  backdating at preparation cancellation. Sol reproduced a missing stop
  event. The new `prepTick` and `preSpawnTick` cases advance the clock by
  one tick. The latch now records actual service time, preserves the ingress
  anchor separately and refuses creation without losing evidence.

## Reproduce and resume

In the pinned experiment directory use the
[offline reproduction block](https://github.com/Shrimpworks/capsule-experiments/blob/8d4fa7e8ee3958d348acf7440cf1f4bca7d8bc0d/experiments/typed-guest-transport-c5b19-benign-teardown/PLAN.md#offline-reproduction)
under D3. Start with `GOTOOLCHAIN=go1.25.13 GOPROXY=off go test -count=1 ./...`.
The full block also builds the tagged bridge, compiles native objects,
runs simulated replay under the test-only D1 overlay and checks the mutants.
The `d3` object in `inputs/ORIGINS.json` holds driver sources, digests, ten
compressed sample captures and all fourteen weakened traces.

The project branch is `codex/d3-simulated-control`, stacked on
[D2 PR #420](https://github.com/Shrimpworks/capsule-corp/pull/420). Local
project verification passed the offline install, full Go suite, `make ci`,
`pnpm test` and site build. Full Go lint still reports 50 existing revive
documentation findings. The dependency audit reports two low and two moderate
findings. These project checks are separate from D3 acceptance.

**Owner decision.** Keep the review cap in force. To resume acceptance,
authorize a single independent verification of the final timing diff and
three new cases, or arrange a human review of that revision. No automatic
retry. Keep the implementation frozen for that decision. Actual runtime
closure, fixture packaging and a separate first-run decision remain later gates.
