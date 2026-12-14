# Capsule overnight recovery plan

For the outcome see the [D3 morning report](C5B19_D3_MORNING_REPORT.md).
The work window below is the original plan. All review rounds have been used.

Use one eight-hour work window. Times are elapsed from kickoff. This is a
sequence of work and decision points, with no scheduled start or live-run
authority. Record the actual start and finish in America/Toronto time in
the handoff. Skip completed blocks after verifying their pins.

## Morning objective

D1 and D2 are `PASSED` for the offline scope. Gate 3 is
`IN_PROGRESS — TRENDING_GOOD`. D3 acceptance and D4 remain `BLOCKED`.
The main goal is a reproducible simulated D3 control path from preparation
through terminal evidence that the unchanged D1 checker can evaluate.
Prioritize a normal case and a cancellation while storage remains pending.
Budget the rest of D3 separately if it cannot meet every
[completion criterion](C5B19_GATE3_COMPLETION_PLAN.md).

The application demo in [#417](https://github.com/Shrimpworks/capsule-corp/pull/417)
remains separate. Its success cannot establish native behavior.

| Elapsed | Owner and work | Evidence before advancing |
| --- | --- | --- |
| 0:00–0:20 | Orchestrator confirms both clean worktrees, branch heads and D1/D2 pins. Verify the frozen host and offline toolchain. | Compare D1 source hashes with the [accepted baseline](C5B19_D1_OFFLINE_CHECKPOINT.md). Check draft heads and packet scope. Stop on unexplained drift. |
| 0:20–0:50 | Replay the pinned [D2 checks](C5B19_D2_OFFLINE_CHECKPOINT.md) including the tagged archive and 40 linked simulations. | Confirm the accepted hashes and reproduction. A mismatch blocks dependent work. Investigate the first difference without silently changing D1 or D2. |
| 0:50–2:30 | D3 owner establishes the simulated syscall boundary and exact clock conversion tests. Capture failures first for overflow, regression, stale setup and one-tick overruns. | Verify the same original 1,000 ms setup/wall and force limits and 1,200 ms action limit at multiple timebase ratios. No reset on delayed service. |
| 2:30–4:00 | D3 owner continues with failing simulated control-loop tests. Exercise timely preparation, refused and expired preparation, one pending identity, cancellation and both same-tick reply orders. | Show that a stalled worker cannot postpone stop. A late confirmation never permits creation. Verify no direct control-to-store calls or locks during custody. |
| 4:00–5:30 | Connect the actual control code to simulated transport, time and process observations. Capture one normal and one pending-storage cancellation history. | Feed raw lanes and sidecars into D1. Require matching verdicts and refusal of a mutated history. Preserve the first failure before fixing it. |
| 5:30–6:40 | Extend the same path through A–F, late service, arithmetic overflow, repeated readiness, EOF, interruptions and capacity boundaries. | Test exact limits and one tick over. Include 6,999 paired waits plus 512 other events, independent lane overflow and bounded shutdown. List each missing case explicitly. |
| 6:40–7:20 | Freeze the candidate. Request independent D3 review only if all D3 exits have evidence. Otherwise preserve a partial checkpoint. | No milestone credit for an incomplete matrix. Keep D4 blocked and identify the first missing scenario. |
| 7:20–8:00 | Orchestrator runs final gates, checks clean diffs and PR readback, and prepares the morning handoff. | Push verified scoped commits to draft PRs. Include local and hosted failures, links and the next reproducible test. Do not merge or deploy. |

### When to stop or redirect

- Use the existing [Gate 2 packet](C5B19_GATE2_IMPLEMENTATION_PACKET.md).
  Simulate process, clock and storage effects. No fixture run, live storage
  test, guest, installed execution, new dependency, credential or production
  import. A changed authority, ABI, host or process tree requires renewed review.
- Cap independent review at three fresh passes per deliverable unless explicitly
  extended. Stop on a heavy pivot. Preserve dissent and exact evidence.
  A timeout or a green CI job cannot substitute for independent acceptance.
- If blocked, isolate the first failing case and its smallest reproduction.
  Continue independent documentation, verification or review work. Keep
  unrelated dependency cleanup and archive recovery in separate branches.
- Keep the final 40 minutes for verification and handoff. D4 packaging,
  Gate 4 actual-byte review and any owner-authorized run are separate work.

### Morning handoff

Report scoped status, parent Gate 3 status, branch and immutable commits in
both repositories, PR links and check results, reviewer counts and findings,
tests added, missing scenarios and the next command to run. Separate observed
results from inferred behavior. Identify the precise owner decision only if
one is required. Use the [status vocabulary](STATUS_LANGUAGE.md).
