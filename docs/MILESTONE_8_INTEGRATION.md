# Milestone 8 — integrating one no-guest workflow

December 14, 2026 · M8.1 inventory and M8.2 scope **PASSED**
· M8 **IN_PROGRESS — TRENDING_GOOD** · Installed checkpoint **BLOCKED**

**First engineering target.** Make a single synthetic attempt use the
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
to claim integration. No M8.3–M8.6 acceptance is recorded here.

**Installed dependencies.** Require [E1 disposition](E1_OBSERVATION_FEASIBILITY.md),
C3c, separate installed state, IPC, key and presence qualification and an
approved simulation design before the installed checkpoint. The [parked native
candidate](adr/0049-park-c5b19-native-candidate.md) stays parked. No product
admission, guest authorization or launch follows from this plan.
