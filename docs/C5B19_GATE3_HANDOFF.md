# Gate 3 handoff, December 14, 2026

## Decision

**Gate 3 — PASSED** for implementation and offline evidence at
`8b40c2c3fb5e7be6c7be2ae5a81d67e171cfb0db`. D1 through D4 are accepted.
The [D3 acceptance update](C5B19_D3_MORNING_REPORT.md) closes the timing
findings. The [Gate 4 review](C5B19_GATE4_REVIEW.md) controls the next
decision. Live execution remains **BLOCKED**.

The implementation is retained in
[experiment PR 38](https://github.com/Shrimpworks/capsule-experiments/pull/38).
Review the [exact experiment plan](https://github.com/Shrimpworks/capsule-experiments/blob/8b40c2c3fb5e7be6c7be2ae5a81d67e171cfb0db/experiments/typed-guest-transport-c5b19-benign-teardown/PLAN.md)
and [source and image inventory](https://github.com/Shrimpworks/capsule-experiments/blob/8b40c2c3fb5e7be6c7be2ae5a81d67e171cfb0db/experiments/typed-guest-transport-c5b19-benign-teardown/inputs/ORIGINS.json)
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
- At `d39a50b`, GPT-6.1 Sol High passed the source review and GPT-6.3
  Astra High found two blockers. The follow-up `8b40c2c` closes the duplicate
  pipe reader and writer before the oracle takes over, and packages a separate
  verifier pinned to the instrumented images. Both clean builds matched all
  42 retained output hashes. The owner authorized one additional
  scoped verification. A fresh GPT-6.3 Astra High reviewer returned **PASSED**
  on December 14 for these two fixes and direct regressions. This decision
  supersedes the pending acceptance note in the pinned archive plan.

## Final verification

The reviewer ran `scripts/check.sh` in a private copy of all 20 tracked
files with an isolated Go cache, Go 1.25.13 and module downloads off.
It exited successfully. All 125 simulated histories, 14 mutation rejections
and 46 packaged classifications passed. All 42 portable hashes matched.
A separate build produced the same eight images and generated verifier sources.

The reviewer checked that both pipe ends have close-on-exec, that the
harness releases the original reader and all four duplicate spawn sources,
and that it closes the writer before replacing itself. Cleanup errors
prevent success without skipping supervision. Each verifier embeds the
matching fixture and Supervisor digests. Close-error handling and actual
descriptor inheritance remain untested in live processes.

The separate [archive recovery issue](https://github.com/Shrimpworks/capsule-corp/issues/309)
remains **BLOCKED** pending an owner backup of the original v19/v27 evidence
or separate authorization for a replacement. It does not prevent the offline
workflow.
