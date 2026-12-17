# Integrated offline baseline

December 14, 2026 · **PASSED** for local integration · Installed alpha **BLOCKED**

The audit covered all 18 open Capsule pull requests before this candidate.
The baseline is main `20efae8a434e9b3a7e7781009cdca47a20bfb4cb` plus
32 commits through `f248207a08aac4e4dfeaf73b2bc4c5f076364229`. Every
milestone head is an ancestor of that tip. The source stack changes 61
files across docs, scripts, package commands, test code and public fixtures.
It adds no product Go implementation, dependency or installed endpoint.
This integration adds a regression test for the ungranted draft and the
[E1 handoff](E1_OFFLINE_HANDOFF.md).

## Integration outcome

Fresh GPT-6.3 Astra High review **PASSED** the combined diff through
40894a31ebb804e39f84e2579a0e97035aa15a4e. It checked ancestry, changes
across fixtures, tests, offline boundaries, links and E1 draft hashes.
Seven applicable hosted checks passed, nightly Go was skipped and there
were no unresolved review threads. GitHub required linear history.
[#432](https://github.com/Shrimpworks/capsule-corp/pull/432) was squash
merged at 50c9abd23c36b2a4ffe95a0f0816da476ba5d26e. Main and the reviewed
head both resolved to tree d14bb29a81c9b18c1be6e89b421715d5ff3f051a.
After checking each head for inclusion, #423–431 were closed without
deleting their branches. The following audit records pre-merge state.

## Source PRs

| Draft | Head | GitHub base at audit | Included work |
| --- | --- | --- | --- |
| [423](https://github.com/Shrimpworks/capsule-corp/pull/423) | 67b8517 | main | Gate 4R, parked C5b19 |
| [424](https://github.com/Shrimpworks/capsule-corp/pull/424) | 7f58f95 | 423 | M1 submission and preview |
| [425](https://github.com/Shrimpworks/capsule-corp/pull/425) | 1d1d22c | 424 | M2 practice approvals |
| [426](https://github.com/Shrimpworks/capsule-corp/pull/426) | d771fb2 | 425 | M3 simulated lifecycle |
| [427](https://github.com/Shrimpworks/capsule-corp/pull/427) | e278536 | 426 | M4 synthetic results |
| [428](https://github.com/Shrimpworks/capsule-corp/pull/428) | 06a2b37 | main | M5 includes 423–427 and integration assessment |
| [429](https://github.com/Shrimpworks/capsule-corp/pull/429) | fbd8985 | 428 | M6 exact input custody |
| [430](https://github.com/Shrimpworks/capsule-corp/pull/430) | 5990e5a | 429 | M7 design and E1 proposal |
| [431](https://github.com/Shrimpworks/capsule-corp/pull/431) | f248207 | 430 | ADR-0050 decision and ungranted manifest |

Each was mergeable against its immediate base. The two main-facing drafts
each had seven successful checks, the others four. Nightly Go was skipped.
No submitted GitHub reviews or unresolved review threads were returned.
Scoped design reviews do not approve a combined merge.

**Original integration path.** Review one combined PR from
`codex/integrated-offline-baseline` to main. No cherry-picks or parallel
landings. Recheck every source head and main for drift, review any delta,
require green checks and resolve conversations. Verify the resulting main
tree against the reviewed candidate before retiring redundant drafts.
Preserve later changes separately. Nothing in this record closes or merges a PR.

## Other open PRs

All nine Dependabot heads predate this baseline's current base. Keep their
dependency-policy review separate. No unresolved threads or submitted reviews
appeared. The nightly Go check was skipped on each. Checks below are historical
observations, with no claim about root cause or present compatibility.

| PRs | Observation | Disposition |
| --- | --- | --- |
| #367 tooling | TypeScript failed | Refresh and reproduce independently |
| #388, #396 CBOR | Seven successes each, competing 2.9.6 and 2.10.0 proposals | Evaluate one current pin with conformance and restoration checks |
| #389 setup-node, #412 setup-go, #415 dependency-review | Seven successes each | Recheck action pins and permissions on current main |
| #397 pnpm setup | Go failed | Investigate against current workflow |
| #413, #414 CodeQL | Both language analyses failed on both PRs, CodeQL neutral | Evaluate init and analyze together against the same version |

## Dependency follow-up

The failed [TypeScript run](https://github.com/Shrimpworks/capsule-corp/actions/runs/44759790218)
included new Markdown formatting differences. The [pnpm PR scan](https://github.com/Shrimpworks/capsule-corp/actions/runs/42239740979)
flagged GO-2026-6809 in the old Go library. The current Go 1.26.12 baseline
passes the scan. The [analyze](https://github.com/Shrimpworks/capsule-corp/actions/runs/46021659429)
and [init](https://github.com/Shrimpworks/capsule-corp/actions/runs/46021662253)
runs both reported mismatched CodeQL action versions. Test both at one
pin and group future updates. Keep tooling changes separate from the parser.

**PASSED** for isolated protocol checks on #388 and #396. For each,
substitute only its cbor version and sums into temporary copies of
50c9abd's module files, run `go mod verify -modfile=<copy.mod>`,
`go test -mod=readonly -modfile=<copy.mod> -count=1 ./internal/protocol/...`
and repeat module verification. Both candidate checks passed. Neither
changes the [GO-1 selection](ECOSYSTEM_REUSE_AND_ADOPTION.md) or
[ADR-0019 evidence](adr/0019-bounded-deterministic-cbor-and-cose.md).
The baseline retained 2.9.2 pending one candidate's provenance, transitive and license
comparison, bounded wrapper, mutation, restoration, fuzz and resource
evidence, plus an explicit upgrade and rollback disposition. The subsequent
[GO-1 review](V0_CBOR_OBJECT_SET_AND_WRAPPER.md#december-2026-pin-review) records the upgrade.

## Maintenance disposition

[PR #433](https://github.com/Shrimpworks/capsule-corp/pull/433) merged
at fea978b after seven applicable hosted checks. Matching CodeQL steps,
action pins and grouped tooling replaced #367, #389, #397 and #412–415.
Their diffs were checked against main and the superseded PRs retired.
[PR #434](https://github.com/Shrimpworks/capsule-corp/pull/434) merged
at 79fc0a7 with the observation decision and M8 scope. Verified its docs
tree against 04f5c77 and all remaining paths against e8a934f. These
decisions do not cover subsequent bot proposals or either CBOR upgrade.

## Verification and limits

In a clean linked checkout, frozen install and `make ci CI_BASE=20efae8`
passed for the combined source stack with Go 1.26.12. Replayed
`pnpm simulate`, `pnpm preview`, `pnpm review:offline`, `pnpm walkthrough`
and `pnpm custody`. The generated pages are local practice artifacts.
The full Go lint audit still reports 50 revive findings.
The guard in [e1-draft.test.mjs](../scripts/e1-draft.test.mjs) checks the
immutable historical file and its two scope hashes, then rejects eight
synthetic changes. It does not evaluate future grants.

[Milestone 5](ALPHA_INTEGRATION_ASSESSMENT.md) remains the gap assessment
at its original tip. M6 closed exact custody for fixtures only. M7 design
passed. Installed identities, authenticated product IPC, user presence,
durable product state, native teardown and real execution remain blocked.
