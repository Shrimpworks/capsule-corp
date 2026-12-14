# Product work independent of C5b19

December 14, 2026 · Assessment **PASSED** · Recommendation for the maintainer

**Next milestone — offline submission through Broker preview.** Show that
one exact public `main.mjs` proposal sent through the bounded submission
contract produces the plan the Broker projects from independent registration
readback. Stop before approval. This is a proposed integration milestone
within [internal alpha](ALPHA_VERTICAL_FLOW_READINESS.md), with no new
release, service, trusted UI or execution claim.

## Why this comes first

[Roadmap step 4](ROADMAP.md#internal-alpha-critical-path) connects the CLI
adapter to proposal custody and Broker review. This exercises the logic
before the installed transport and product trust boundaries. It needs
no launch job, signing key, guest, backend, live approval or C5b19 timing.

Evidence checked at eb0ec05 in the following paths.

- [Submission harness](../internal/execution/authorityplane/passive_product_adapter.go)
  delegates admitted bytes to a submission core. The [test double](../internal/execution/authorityplane/passive_product_adapter_test.go)
  captures those bytes and can return a predetermined ID. Its route test
  separately exercises register and fetch against fixture replies.
- [The current simulation](../packages/protocol/src/execution-plan-builder.test.ts)
  sends a constructed plan and source to
  [TestSimulatedLifecycle](../internal/execution/registeredlifecycle/production_approval_integration_test.go).
  That test accepts only the public known answer and calls registration
  directly. It already covers valuable downstream replay and recovery.
- The [passive adapter contract](INTERNAL_ALPHA_PRODUCT_ADAPTER_PASSIVE_CONTRACT.md)
  and [Broker projection](../internal/execution/brokerapproval/projection.go)
  already constrain the two ends. The gap in these paths is proving
  continuity through one submission without substituting an expected
  ID, a precomputed plan or a separately loaded source at the join.

## Independent workstreams

| Workstream | Can advance offline now | Limit and priority |
| --- | --- | --- |
| Proposal, registration and Broker projection | Compose the existing TypeScript planner and Go passive boundaries over public fixtures | First. Demonstrable end-to-end data custody before approval. Installed IPC remains blocked. |
| Broker review quality | Check ASCII-safe source, warnings, limits, ambiguous display and refusal snapshots against the same readback | Include a minimal preview now. Broader display corpus follows. Native user presence and signing remain separate. |
| Approval, recovery and completion | Extend [public-key and FakeBackend coverage](APPROVAL_FAKE_LIFECYCLE_INTEGRATION.md) for a specific uncovered divergence | Existing simulation covers a known answer. Do not manufacture grants for new proposals or conflate its two stores. |
| Installation and authenticated IPC | Reconcile proposed [setup](adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md) and [epoch](adr/0045-select-versioned-supervisor-authority-epochs.md) decisions against signed role inventory on paper | Parallel design option. Installed trust, peer checks and key use require separate evidence and permission. |
| Source validation, TypeScript, packaging and updates | Passive compatibility and restoration reviews can proceed on their own inputs | Later under [ADR-0040](adr/0040-freeze-owner-only-internal-alpha-posture.md). Avoid widening the single-file alpha. |
| Live lifecycle, runtime admission and hostile guest | Only existing passive evidence may inform design | **BLOCKED** for live work. No timing, backend, guest, result or product security claim follows from the proposed milestone. |

## Proposed acceptance contract

1. **Submit.** A developer test selects a checked-in public case by name.
   Use [ADR-0044](adr/0044-select-private-xpc-internal-alpha-cli-adapter.md)
   method and header checks and bounded admission before planning.
   Exercise the exact admitted proposal with the existing strict decoder,
   resolver and constructor using fixed trusted test inputs. Keep any
   cross-language test coordination outside product interfaces. No public
   stdin, file path, diagnostic HTTP, SDK or MCP submission route.
2. **Register.** Pass derived bytes through the method-specific passive
   registration boundary into the actual disposable fixture store.
   Preserve the exact plan, 562-byte bindings, manifest and source
   atomically. Use the returned registration ID. Expose only the locator
   as application data on the submission reply. Compare with independent
   expected values only after derivation.
3. **Review.** Fetch by that ID through the Broker's separate passive
   method. Produce a clearly simulated, read-only [ADR-0043](adr/0043-freeze-broker-rendering-and-approval-verification.md)
   projection from retained bytes only. Inline input remains digest and
   length only. No caller-supplied display text. Keep the preview separate
   from the submission reply.
4. **Challenge the join.** Require two distinct valid public cases with
   different source and matching derived changes. Mutate caller buffers
   after submission and compare retained readback. Refuse malformed,
   oversized, authority-bearing or mismatched inputs at their proper
   phase. A pre-dispatch cancellation or capacity refusal cannot reach
   planning. No failed registration may leave partial custody. Swapped
   locators must never be accepted as the original case. A valid other
   locator can fetch its own record. A lost reply does not imply rollback.
   Preserve fresh registration on retry and repeatable reads.
5. **Demonstrate.** One offline test command should show the two previews
   and refusal outcomes, with no proposal evaluation, attempt, signature,
   service or receipt. Keep the fixed `pnpm simulate` recovery regression
   passing separately. Require cross-language byte checks, restoration
   after each mutation, repository CI and independent scope review.

First resolve how the admitted Go test bytes reach the TypeScript planner
inside the bounded test flow. Never silently replace the planner with a
lookup table or expose a new product bridge. If the boundary cannot be
preserved, report that gap before broadening the design. The test can
establish application-level continuity only. Mock peers cannot prove OS
authentication, transport deadlines or protected installation.
