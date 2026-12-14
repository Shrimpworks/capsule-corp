# Gate 3 handoff, December 14, 2026

## Decision

D1, D2 and D3 are **PASSED** for their offline scopes. The
[D3 acceptance update](C5B19_D3_MORNING_REPORT.md) closes the last
timestamp findings. D4 is **IN_PROGRESS — TRENDING_GOOD**. Gate 3 acceptance awaits final review.

The implementation is retained in
[experiment PR 38](https://github.com/Shrimpworks/capsule-experiments/pull/38).
Review the [exact experiment plan](https://github.com/Shrimpworks/capsule-experiments/blob/d39a50bd849259b03d67f2e1db704d3af286e509/experiments/typed-guest-transport-c5b19-benign-teardown/PLAN.md)
and [source and image inventory](https://github.com/Shrimpworks/capsule-experiments/blob/d39a50bd849259b03d67f2e1db704d3af286e509/experiments/typed-guest-transport-c5b19-benign-teardown/inputs/ORIGINS.json)
together. The product has no experiment imports.

## Evidence

- The combined baseline incorporates #417–421, including the fixed public
  proposal, one-use approval and recovery workflow. `pnpm simulate` runs
  without a guest. The fast-uri patch closed the known package audit finding.
  `make ci`, `pnpm test` and `go test ./...` passed. Standalone whole-tree
  Go lint remains **BLOCKED** by 50 existing revive documentation findings.
- On the frozen macOS host, `scripts/check.sh` builds ordinary and instrumented
  images, exercises the fixture and watchdog with simulated effects, reruns
  Go tests, race checks, vet, 125 synthetic histories and 14 weakened variants,
  then replays synthetic files through the packaged oracle reader. Live
  fixture, harness, Supervisor and storage operation remain untested.
- GPT-6.3 Astra High blocked the first D4 revision. Corrections bind
  the observed images, case and delay to replay, delay cancellation until
  500 ms, cover interrupted waits and late wakes, and test fixture checks
  through the same admission code. Repeated builds exposed timestamps and
  debug paths in the outputs. The build now suppresses those differences.
- GPT-6.2 Sol High blocked the second revision. The correction records raw
  custody results, checks admission through simulated filesystem calls,
  requires exact build inputs, and distinguishes 46 packaged classifications
  from permission to claim a successful run. The watchdog boundary regression
  failed on the earlier comparison and passed after correction.
- The third and final review pairs fresh GPT-6.3 Astra High and GPT-6.1 Sol High reviewers.

## Gate 4 and later

**BLOCKED** for actual-byte acceptance and first-run permission. Independent
review must cover the exact generated and linked bytes, runtime waiters and
signal behavior, descriptor allowlist, immutable image custody, clock and lock
paths, authorization and cleanup. Preserve any uncertain attempt. Any changed
bytes require a fresh readback and the applicable review before a separate
owner decision. No live execution, timing claim, guest admission or product
security claim follows from these simulations.

The separate [archive recovery issue](https://github.com/Shrimpworks/capsule-corp/issues/309)
remains **BLOCKED** pending an owner backup of the original v19/v27 evidence
or separate authorization for a replacement. It does not prevent the offline
workflow.
