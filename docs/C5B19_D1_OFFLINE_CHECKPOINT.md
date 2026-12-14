# C5b19 D1 offline checkpoint

D1 synthetic verification is `PASSED` on the corrected revision. Independent
acceptance is `BLOCKED` pending fresh review of the material timing correction.
Gate 3 implementation remains `IN_PROGRESS — TRENDING_BAD` under the
[completion plan](C5B19_GATE3_COMPLETION_PLAN.md). D2 is on hold. Gate 4,
child execution and product admission remain `BLOCKED`.

## Independent review and disposition

The first two passes covered the partial implementation through
`74b1e7eae2d5ba558a35aae021c10f7000c63172`. The
[earlier checkpoint](https://github.com/Shrimpworks/capsule-experiments/blob/74b1e7eae2d5ba558a35aae021c10f7000c63172/experiments/typed-guest-transport-c5b19-benign-teardown/PLAN.md#d1-offline-integration-checkpoint-december-13-2026)
retains the corrections and scope.

Pass 3 returned `BLOCKED` on `cdb4c4a3533e7f4eede307a57f8a2746e3e48055`.
**P1 disposition — Accept.** The checker calculated lateness but discarded it
when identity or terminal storage remained pending. Before the fix, 32 late
histories returned ordinary pending. The correction returns `storagePendingLate`
and still prohibits release. `TestPendingCleanupTiming` covers both operations
at blocked A–C and dropped D, independently isolating 1,000 ms force and
1,200 ms action latency. All 16 exact limits and 32 overruns (one tick or
one millisecond) now match expectations. The combined verdict flags a breach.
Inspect the supplied ticks to distinguish the two bounds.

## Offline D1 evidence

The [candidate source](https://github.com/Shrimpworks/capsule-experiments/tree/6785afd2a6d1a3929bf240fdf5114e0a998ca385/experiments/typed-guest-transport-c5b19-benign-teardown)
is the continuation of the partial checker at `74b1e7e` in
[archive PR #38](https://github.com/Shrimpworks/capsule-experiments/pull/38).
Only the synthetic Go tests and offline checker ran. No fixture executable, guest, native
controller, storage worker or installed service was exercised.

### Scope of the verdict

The v1 adapter takes frozen test expectations and a separate supplied capture.
Each lane starts at sequence one. A single payload-free harness event covers
the synthetic containment lane. The checker compares expected and observed
digests but cannot authenticate the producer. All inputs represent a single
attempt and lifetime. The caller cannot obtain a release decision. Claimed
success is ignored and any claimed public completion or capacity release fails.

A valid history can describe a refusal or an unresolved operation. Only
`absenceRecorded` represents the ordinary confirmed cleanup case. The other
named verdicts describe preparation refusal, pending or uncertain storage,
timing violation, natural absence, uncertain signal or custody failure.
`invalidAttempt` with an error covers contradictory, missing or unsupported
evidence. The grammar is deliberately finite. It does not classify all
possible native interleavings or make a scheduling guarantee.

### Verification map

| D1 question | Evidence in the archive |
| --- | --- |
| Are application and worker evidence distinct? | `begin`, `settle` and `finish` join immutable requests, sidecars, write counts, lane-local application and the expected record. `TestPreparationOutcomes` covers refusal, expiry and late application. |
| What if storage stalls? | `TestStorageDelayMatrix` covers identity and terminal sites A–D at 0, 800, 1200 and 1600 ms. `TestWorkerBlockedAndSnapshotUncertainty` covers simulated indefinite stalls at A–C. D drops the reply. A visible record cannot settle a pending submission. |
| Which event wins? | `TestStopWinsAndPendingBlocksPublication` compares control order for cancellation and setup expiry, both reply orderings, post-absence delivery, overlapping requests and repeat signals. |
| Did timing or custody fail? | `TestServiceBoundaryScenarios`, `TestD1FrozenInputsAndCausality`, `TestCustodyOutcomes` and `TestWaitPacingAndBudget` exercise setup, pre/post admission, delayed wall service, identity, exact wait status, and the original action and force limits. |
| What should later simulations expect? | `TestD1FullTraceBudgets` separates the 14,510-slot working budget from physical lane limits. `TestD1Readiness` describes one cancellation and one pending reply, EOF/error removal and interrupt resampling. Its finite storm cutoff is a synthetic test bound. D3 must run the actual loop against these expectations. |
| Can the tests distinguish weakened behavior? | `TestD1Counterexamples` and `inputs/ORIGINS.json` under `d1_v1` retain complete negative inputs, exact mutant edits, commands and observed failures. |

### Reproduction

In the pinned experiment directory, use the frozen Go 1.25.13 toolchain offline.

```sh
export GOTOOLCHAIN=go1.25.13 GOPROXY=off
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
```

These four checks passed on the candidate. Initial tests failed before the new
verdict types existed. The expanded tests then exposed acceptance of a reply
before setup expiry was latched, an impossible early control receipt relative
to the configured worker delay, and same-tick cancellation behind admission.
All three are regression cases.

The 23 raw captures are a gzip-compressed, base64-encoded JSON map in
`d1_v1.captures`. Decode the outer base64 and decompress before comparing
the recorded byte length and SHA-256. Each value contains Context, Capture
and Verdict. Byte slices use Go JSON base64. A separate temporary Go test
decoded and replayed all 23 entries without the scenario constructors.
All returned invalidAttempt with an error. All 18 selected compiled mutants
failed their named tests. For preparation bypass the first edit alone
survived because the pending-preparation guard also closed creation.
The recorded second edit removed that guard and the test failed. This
is selected mutation evidence, with no exhaustive coverage claim.

The archive's `d1_v1` source hashes apply to the pass 3 candidate.
`d1_review_correction` records the corrected source hashes and regression.
Replay and mutation checks were repeated after the correction.
