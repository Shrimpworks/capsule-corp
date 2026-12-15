# Milestone 6 — exact input custody and authoritative registration

**PASSED** on December 14, 2026 for two public fixtures against 06a2b37.
Owner-only alpha **IN_PROGRESS — TRENDING_GOOD**. Installed custody,
product admission, native qualification and live execution **BLOCKED**.

## Reproduce

Run `pnpm custody` after installation. This builds the TypeScript protocol
and exercises [the Go integration test](../internal/execution/registrationstate/offline_custody_test.go).
The root test suite also runs `custody:built`. Standalone Go tests skip
the cross-language case without the explicit flag. The test stops at
local byte selection. It never evaluates submitted source or starts a guest.

## Frozen offline contract

1. Use only the ordinary public proposal and the existing same-length
   variant. A bounded passive request copies the proposal. The compiled
   [planner](../scripts/offline-preview-planner.mjs) returns the canonical
   input from the resolver only for the test's `--custody-v1` switch.
   It also returns the exact plan, source, manifest and input digest.
   This local test pipe bypasses installed transport and is not a new
   IPC method. Milestones 1–4 keep their existing paths.
2. The [test store](../internal/execution/registrationstate/custody_store_test.go)
   admits only the pinned plans and independent fixture role bindings.
   It checks the source against the decoded manifest and plan, validates
   the canonical JSON profile, and checks exact lengths and SHA-256.
   The existing registration component issues IDs and sequences using a
   deterministic test source. Its update and the matching payload commit
   together. No second registration bridges the approval or attempt.
3. The test-only JSON image `capsule.test.input-custody/v1` holds the
   registration component's authority state plus an ordered, one-to-one
   payload array. Each entry has ID, manifest, source and input. The test
   uses one serial owner, a fixed clock and epoch, at most two registrations
   and a temporary mode-0600 file. It reuses the existing byte writer's
   temporary file, sync, rename and directory sync. It cannot open a V0,
   V1 or V2 installed store. Reopen rechecks exact encoding, trusted
   identities, state, links and commitments. Fenced owners cannot recover
   by retrying in place. There is no rollback or malicious writer defense.
4. Broker readback from that image includes source and commitments only.
   Both projections are ineligible. The sole existing public P-256
   [known answer](../internal/execution/testdata/public-approval.json)
   was moved unchanged from the lifecycle test. It contains public
   coordinates and the pre-existing envelope only. The second registration
   must refuse it. The approval component verifies the signature, consumes
   one grant and creates one attempt with fixture integrity and caller
   context. It uses the same store before and after restart.
5. Selection by attempt ID resolves the consumed grant, attempt and
   registration from one snapshot and returns owned source,
   manifest and input bytes to the test alone. It accepts no replacement
   content. Expiry prevents new Broker review. Under ADR-0025 and
   ADR-0029 it does not invalidate replay or recovery of a committed
   attempt. Repeated selection is a read, never execution authorization.

## Evidence and boundary

- The ordinary case recovers 50 source bytes and 118 canonical input bytes.
  Both proposal inputs have the same length and different commitments.
  The snapshot measured 11,799 bytes after two registrations, one consumed
  approval and one attempt. Encoded bytes including base64 count against
  the inclusive 8 MiB stop. The size predicate is checked below, at and
  above the stop. This measurement does not qualify larger workloads.
- Reject mismatched source, manifest, plan, digest, missing, altered and
  oversize input. Verify unchanged storage after refusal. Inject a confirmed
  abort and post-rename loss at registration. Verify complete publication,
  fencing and a fresh registration on retry. Reopen after approval and
  lose the consume/create response. Require a consumed grant and one
  linked attempt on disk before retry. Replay must preserve the ID and
  exact image, including after registration expiry.
- Reject unknown locators, crossed authority, expired review, changed identities,
  missing or swapped payloads, corrupt, truncated and non-exact snapshots.
  Check the registration set digest and exact final sequence, including
  loss of a registration together with its corresponding payload.
  Verify refusal without rewrite. Restore only disposable test bytes and
  reopen under a new test owner. No product restore activation follows.
- The [custody ADR](adr/0050-retain-canonical-inline-input.md) records
  the subsequently adopted principle. The existing browser demonstration
  remains precomputed and separate. This is neither an installed owner
  nor a real transport, user-presence operation or lifecycle qualification.
  The [Milestone 7 packet](INSTALLATION_TRUST_READINESS.md) prepares the
  installed identity decisions independently.

## Verification and independent review

A fresh GPT-6.3 Astra High reviewer blocked the first candidate
`280350024f4d319b5a9862a75f96a2a44877015d`. Removing the second
registration and payload together left a stale registration-set digest.
The new regression reproduced that failure before the fix. Reuse of the
set-digest validator and an exact final-sequence check closed it. The
review also led to stronger proof of pre-retry state and committed
recovery after expiry. The reviewer passed Milestone 7 preparation only.

A fresh GPT-6.2 Sol High reviewer passed the corrected staged diff
`f541c699786c7500066736581c65e8588788fe67` against `06a2b37` and
ran the focused test with the Go proxy disabled. The orchestrator
accepted the offline scope after the second review. ADR-0050 was then
Proposed. No live or production approval follows.

Author checks passed with frozen install, `make ci CI_BASE=06a2b37`,
`pnpm test` (314 Node tests plus the Go fixture gates), `pnpm custody`,
the focused Go race test, preview, review:offline, simulate, walkthrough,
changed document links and diff checks. The public fixture values and
both generated browser pages matched the baseline. Changed-code lint
passed. The separate full Go lint audit retains 50 existing revive
findings. These tests use serial store access and component reopen,
without installed ownership, power-loss or concurrent writer evidence.
