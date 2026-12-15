# Milestone 1 — offline submission through Broker preview

Parent internal alpha **IN_PROGRESS — TRENDING_GOOD**. Installed IPC,
approval, execution and C5b19 native work **BLOCKED**.

## P1 — acceptance contract

Baseline 67b8517. Follow the [product assessment](PRODUCT_WORK_AFTER_GATE4R.md)
and ADRs 0040, 0043, 0044 and 0049. Keep this integration test-only.
Use the existing planner, passive admission pool, in-memory FixedStore,
Go protocol decoder and Broker projection. No new primitive, dependency,
product bridge or authentication claim. The only inputs are repository
fixtures and fixed mutations. The test may build TypeScript and run the
test adapters. Never evaluate submitted code, grant authority, sign,
install, open a service or create a guest.

| Phase | Positive evidence | Failure or mutation required |
| --- | --- | --- |
| P2 | Admitted exact bytes reach strict decode, resolution and construction | Invalid JSON, forbidden authority and policy excess refused. Oversize, invalid header, occupied slot and pre-dispatch cancellation never reach planning. |
| P3 | Register derived plan, role bindings, manifest and source atomically, return only Supervisor locator plus correlation | Reject substituted material and failed commit without partial state. Lost delivery can leave a record. Retry gets a fresh ID. |
| P4 | Fetch separately as Broker by ID, render read-only escaped source, digest, limits and warnings | Crossed IDs fail original binding. Caller mutation cannot change repeat reads. Input content stays hidden. |
| P5 | Two public sources produce distinct plans and previews. Restore clean baseline after faults. Existing recovery simulation stays separate. | Verify ordinary known answer and independent byte derivation for the second case. Never log raw proposal or approval. |
| P6 | Fresh independent review against this contract and product assessment | Resolve blocking findings before accepting this test-only scope. |

## Implementation and limits

Run `pnpm preview` from the repository root. The root `test:built` command
also includes the preview. Standalone Go tests skip this specific integration
without the explicit test flag because they cannot assume a compiled planner.

The Go test doubles the peer context, profile, roles, identifiers and
clock. The bounded adapter dispatches admitted proposal bytes over a
child's private input pipe to [the planner](../scripts/offline-preview-planner.mjs).
Only the fixed test starts that helper. It returns derived plan, manifest
and source bytes or a refusal stage. No application endpoint is installed.
The cases vary both source and inline input. The planner passes the
resolved input digest alongside the derived bytes. Go derives the
manifest digest from the handoff. The remaining bindings are fixed test
context. The Supervisor fixture independently checks both role sets.

[Submission and fetch](../internal/execution/authorityplane/offline_preview_test.go)
use separate passive methods. Extract the locator from the returned
registration, then require full canonical validation against the submitted
plan and Supervisor context. No expected ID is used to route the fetch.
The second source is the same length as the first. Derive its independent
expected manifest and canonical input digest in Go and substitute both digests in the ordinary known
answer for comparison only. The [external Broker test](../internal/execution/authorityplane/offline_broker_test.go)
sees only the separately fetched bytes, locator and test trust context.
The [refusal suite](../internal/execution/authorityplane/offline_refusal_test.go)
checks failure before dispatch, during planning, during registration and
after commit. The store is in memory. Response loss tests fresh registration
in that store, without claiming installed recovery or transport enforcement.

## P6 — scoped acceptance

**PASSED** for P1–P6 on December 14, 2026. The first fresh reviewer
(GPT-6.3 Astra High) withheld acceptance because a retry on a different
connection could mask a leaked admission slot. Each pre-dispatch
refusal now gets an isolated flow, an exact disposition and a clean
retry on connection 1. The second example also varies the inline input
to test independent digest agreement.

A fresh GPT-6.2 Sol High review **PASSED** the corrected staged diff
`1504b5b980252ec6f1de8fe71652472c544bfd9b` against 67b8517 in static
review. Follow-up wording clarifies that limits are identical. A local
temporary Go overlay omitting pre-dispatch cancellation release caused
the retry to fail with `CAPACITY` as expected. Removing the overlay
restored success. Three focused race runs passed on the corrected code.
The separate fixed recovery simulation also passed. The two commands
are independent and neither provides evidence of live authorization.
