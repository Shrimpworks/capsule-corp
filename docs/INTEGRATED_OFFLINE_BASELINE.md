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

**Integration path.** Review one combined PR from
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
