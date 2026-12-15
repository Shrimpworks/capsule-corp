# Milestone 8 — integrating one no-guest workflow

December 14, 2026 · M8.1 inventory and M8.2 scope **PASSED**
· M8 **PASSED** offline · Installed checkpoint **BLOCKED**

**Original engineering target.** Make a single synthetic attempt use the
same registration from submission through restart and result lookup.
Today the M6 custody test ends at byte selection. M3–M4 show a different
harness's lifecycle and results. Joining their HTML views or matching
digests cannot prove they shared one committed attempt.

## M8.1 — reuse audit at 50c9abd

Direct source inspection and the combined regression suite establish the
following reuse boundaries. A library in an ordinary Go file can still be
an oracle. None of the rows establishes a product endpoint.

| Boundary | Reuse under existing contract | Keep out of product or resolve first |
| --- | --- | --- |
| Proposal and planning | [TypeScript resolver](../packages/protocol/src/job-proposal-resolver.ts), limits and exact commitments | [Offline planner](../scripts/offline-preview-planner.mjs) supplies fixture policy and a private custody switch. Replace with authenticated installed inputs. No CLI-supplied profile or HTTP writes. |
| Registration | [Component.RegisterPlan and ResolveUsable](../internal/execution/registrationstate/component.go), [role and manifest checks](../internal/execution/authorityplane/facade.go) | Facade depends on an in-memory FixedStore. Its V0 request omits inline bytes. No digest backfill, second registration, production V0 change or test fixture allowlist. |
| Input custody | [M6 oracle](../internal/execution/registrationstate/custody_store_test.go) defines useful negative vectors and copy semantics. [ADR-0050](adr/0050-retain-canonical-inline-input.md) binds exact source and canonical input to one transaction. | Test-only JSON image, temporary file, deterministic IDs, clock and two known plans have no installed authority. Engine, genesis and successor IPC bytes remain C3c work. |
| Broker | [BuildProjection](../internal/execution/brokerapproval/projection.go) checks registered readback. [Verifier](../internal/execution/approvalattempt/production_verifier.go) checks signed candidates against configured authorizations. | Browser choices cannot issue approvals. Pre-signed [public fixture](../internal/execution/testdata/public-approval.json) supplies no signer. Require independent native rendering, fresh presence and enrolled key authorization before genuine approval. |
| Attempt and lifecycle | [Approval component](../internal/execution/registrationstate/approval_attempt_component.go) and [lifecycle component](../internal/execution/registeredlifecycle/component.go) provide replay and recovery mechanics. | [Coordinator](../internal/execution/registeredlifecycle/coordinator.go) is process-local. [FakeBackend](../internal/execution/registeredlifecycle/fake_backend.go) cannot establish launch, containment or teardown. Keep it test-only at the composition boundary. |
| Completion | [Compositor](../internal/execution/completioncomposer/compositor.go) joins created attempt, lifecycle and committed completion by attempt ID. | [Walkthrough](../internal/execution/registeredlifecycle/offline_walkthrough_test.go) supplies synthetic results. No guest output, real receipt, delivery or evidence signature. |

**Integration rule.** Start with a test-only composition over the existing
component APIs. Where package-private test stores cannot be shared, pass
only existing typed interfaces or use an external test package. Never export
test authority, add a product bypass or duplicate the grant to bridge
packages. A required new installed schema or Supervisor responsibility
returns to design review. Preserve the frozen methods and limits in
[Milestone 7](MILESTONE_7_DESIGN.md).

## M8.2 — minimum installed no-guest checkpoint

This is an intermediate integration target. [ADR-0040](adr/0040-freeze-owner-only-internal-alpha-posture.md)
still requires a fresh disposable guest for the actual internal alpha.
No-guest completion proves no source execution. Keep launch capability
absent, including on fallback, timeout, crash and restart.

- One owner on the named development Mac, concurrency one, one exact
  UTF-8 main.mjs up to 262,144 bytes and bounded canonical JSON up to
  262,144 bytes. Reject unsupported limits. No host paths, mounts, user
  secrets, network, backend options or source evaluation.
- For installed work require signed components, authenticated private
  IPC, protected single-owner state and independent Broker readback.
  The CLI gets only the registration locator. The Broker displays exact
  escaped source, input digest and length with values unavailable.
- Label simulation before consent and on every result. Require a
  separately reviewed, cryptographically distinct simulation audience
  and isolated state before any installed signing. A simulation grant
  must be unusable by every execution consumer, even after upgrade.
  Until a decision freezes that separation use only disposable test
  fixtures and no signing, real approvals or product attempts.
- Demonstrate interruption, restart and owner-only simulated result
  retrieval by ID. Expose at most a fixed summary to the agent. No
  executable route to a runtime, generic helper, guest or real receipt.

## Engineering sequence and gates

| Slice | Offline evidence required to advance |
| --- | --- |
| M8.3 | Extract an authority-free source and canonical-input validator only after confirming reuse and schema boundaries. Test valid pair, same-size substitutions, over-limit, mutated caller buffers, malformed encodings and missing bytes. Keep persistence private to the harness. |
| M8.4 | Bind one M6 registration, independent Broker readback and the existing public known answer to one consumed grant and attempt. Assert one registration for the success path, no re-registration at handoff, crossed approval refusal, cancellation and expiry before consumption. |
| M8.5 | Supply deterministic synthetic observations through a test-only adapter. Prove exactly one simulated start across response loss, restart and concurrent replay. Reject ambiguous store generations and changed authority. |
| M8.6 | Compare clean and interrupted histories through committed completion and user inspection. Reject missing or conflicting evidence, wrong audience and damaged state. Require independent review of the combined path and replay counts. |

An M8 pass requires observable counts, byte equality and stable IDs across
reopen for the successful fixture, zero effects for refusals and a negative
check that no simulator can enter a product build as an authority provider.
Run existing simulation, preview, review, walkthrough and custody gates
alongside the new integrated test. Replaying those five today is insufficient
to claim integration. See the integrated evidence and scoped acceptance below.

**Installed dependencies.** Require [E1 disposition](E1_OBSERVATION_FEASIBILITY.md),
C3c, separate installed state, IPC, key and presence qualification and an
approved simulation design before the installed checkpoint. The [parked native
candidate](adr/0049-park-c5b19-native-candidate.md) stays parked. No product
admission, guest authorization or launch follows from this plan.

## Offline integration evidence

Run `pnpm integration` after a frozen install. This invokes the protocol
build, a [command dependency check](../scripts/check-offline-boundary.mjs)
and the opt-in Go tests. `pnpm test:built` also runs the integration.
No new product type, installed store, service, endpoint or grant exists.

| Slice | What the tests exercise |
| --- | --- |
| M8.3 | [Custody validation](../internal/execution/registrationstate/custody_store_test.go) separates independently supplied bindings from the public-plan allowlist. Check the decoded manifest and exact plan commitments, canonical JSON, length and digest. Refuse missing, malformed, oversized and same-length substituted bytes. Clear original caller buffers after registration. |
| M8.4 | [Test adapter](../internal/execution/registrationstate/workflow_adapter_test.go) registers once, reopens and builds the Broker projection from that image. The projection remains ineligible and values remain hidden. A pre-existing public envelope exercises the verifier separately. Refuse a crossed plan, cancellation and expiry before approval. Also cancel and expire at attempt admission after a valid grant. Verify the approval set is unchanged and there are no attempts. The trusted time high-water can advance. Consumption and creation share one transaction. |
| M8.5 | Reuse the existing lifecycle mutation callback in a test-only owner. Publish authority, payload, lifecycle and effect history together under a distinct test version. Recheck lifecycle links, payload commitments and a test-held snapshot digest. Drive only by attempt ID. Interrupt after a simulated start and recover under a fresh owner. Two concurrent drives share one coordinator. |
| M8.6 | [Combined test](../internal/execution/registrationstate/single_attempt_test.go) compares a clean run and a run with attempt response loss, start interruption and completion response loss. Each has one application of prepare, create, start, observe, stop and destroy. Verify committed-last result after reopen and reject premature, conflicting or incorrectly bound evidence. |

**Readback.** The two runs use separate disposable stores with the
same deterministic known-answer IDs. Compare the registration, plan,
attempt, fixture result digest and exact public summary. Only a fixed
state, attempt ID and transcript ID belong in that summary. A test-only inspector returns the full synthetic result to the owner
role alone and refuses an unknown role, ID or agent request for full
content. These roles are synthetic. Damaging the stored result in a
disposable copy prevents opening it. Restoring the original copy
recovers the same digest. The owner result is
the literal public fixture `{"fixture":true}`. It was never produced by
running the submitted code. The result store references the attempt
and never registers a plan or owns input bytes.

**Limits.** Reopen simulates owner restart in one Go process. The fake
actor, test clock, deterministic effect-ID source, comparison bytes and
expected snapshot digest survive. No power-loss, cross-process exclusion,
malicious rollback or durable platform recovery guarantee follows.
The command guard checks the default Go command dependency graph for
the current simulation package. It cannot prove properties of arbitrary
build tags or future entry points. The known-answer approval has the
existing Supervisor audience and no corresponding installed signer.
The test mutates retained authority to exercise wrong-audience refusal.
An installed simulator still requires a distinct reviewed audience and
state. These tests confer no usable approval or installed authority.

**Next dependency.** Keep the [separate diagnostic](IDENTITY_DIAGNOSTIC_PROPOSAL.md)
ungranted. Before an installed no-guest checkpoint, decide whether a
separate simulation audience and state can be supported without opening
any launch route. Preserve E1, C3c and the other installed prerequisites.

## Review and acceptance

**PASSED** for M8.3–M8.6 on the offline fixtures only. Against 79fc0a7,
fresh GPT-6.3 Astra High review of 41ee23a4 identified missing inspection
refusals, result corruption coverage and post-approval cancellation and
expiry. Fresh GPT-6.2 Sol High reviewed the corrected combined code and
diagnostic diff (Git diff blob 8f8108116b751bdb3e20f2eb901074ba0ad955b1),
including the final temporary-directory confinement fix. The reviewers
read source and available evidence. They did not independently execute
the suite. The author ran the integrated test and repeated the scoped
race check three times. This decision excludes installed trust, platform
observations and actual work execution.
