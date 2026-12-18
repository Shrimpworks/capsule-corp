# ADR-0053: Propose inline input registration

- Status: Proposed
- Date: 2026-12-17

## Context

[ADR-0044](0044-select-private-xpc-internal-alpha-cli-adapter.md)
allows the daemon to invoke only RegisterPlanV0. Its four fields cannot
satisfy [ADR-0050](0050-retain-canonical-inline-input.md). Adoption
would require explicitly replacing that routing rule for this profile.
Keep SubmitMainMJSV0, RegisterPlanV0, Broker fetch and execution frozen.
No negotiation, dual write, digest backfill, migration or V0 retry.

## Decision

Propose a distinct daemon-only RegisterPlanV1 for offline review. Use
[ADR-0029](0029-select-authenticated-local-ipc-topology.md)'s closed
native dictionary model, protocol 0, method version 1, proposed tag 6,
purpose `capsule.ipc.register-plan.v1` and unchanged Supervisor audience.
Require the nine RegisterPlanV0 header keys with those substitutions.
Derive role and direction from authenticated service and method context.
Check peer, session, active installation and epoch independently before
copy. Reject missing, duplicate, additional or mistyped fields and
unsupported selectors. No paths, handles or execution parameters.

The daemon strictly decodes one proposal, resolves it and constructs
the plan. Only these five data keys may accompany the headers.

| Key | Bytes | Supervisor check |
| --- | ---: | --- |
| capsule.execution-plan | 1–65,536 | Decode exact canonical candidate CBOR against resolved roles and current state. Derive plan digest. |
| capsule.role-bindings | 562 | Decode the V0 projection. Independently resolve every role under ADR-0029 and require exact equality including padding. |
| capsule.source-manifest | 87–95 | Decode canonical single-member manifest against source and compare its digest, entrypoint and byte count to the plan. |
| capsule.source | 0–262,144 | Exact main.mjs bytes. Require nonempty UTF-8 for this rehearsal. |
| capsule.inline-input | 1–262,144 | Require exact ADR-0046 canonical JSON. Recompute SHA-256 and length and match both plan commitments. |

The four V0 maxima sum to 328,337. Adding 262,144 gives **590,481**
application bytes before native framing. A maximum-size synthetic
dictionary exercises allocation only. Padding a real plan is invalid.
Reserve actual lengths before copy, reject any individual excess even
under budget, and share the 2,626,696-byte Supervisor budget across
methods. Four maxima use 2,361,924 and leave 264,772. Eight would use
4,723,848. Independently enforce four connections per service, one
request per connection, eight total, zero backlog and serialized updates.

The ordinary Broker maximum is 528 bytes per approval. Four maximum
registrations plus four such approvals cost 2,364,036. The aggregate
edge tests inject synthetic prior charges to isolate that guard.

At admission start a proposed 5,000 ms deadline. Cancellation or expiry
before dispatch makes no core call. After dispatch suppress delivery
and hold capacity until completion or fenced recovery. A lost reply
does not establish refusal. Request IDs are nonzero 16-byte correlation
values only. Retrying is fresh and may produce a second registration.

Publish owned copies of all five validated fields with one Supervisor
registration or publish nothing. Only the Supervisor issues a fresh
nonzero 16-byte ID, sequence and registration bound to the plan digest,
verified expiry, installation, epoch and Supervisor identity. Preserve
ADR-0040 store stops. Refusal creates no locator, registration, approval,
attempt or content authority. Fence uncertain outcomes. Never supply
replacement bytes at execution. Broker review retains exact source and
shows input digest, length and values unavailable for disposable examples.

### Replies and substitution boundary

Keep [M7 §1 and §4](../MILESTONE_7_DESIGN.md) as confirmed on 2026-12-17.
Use RegisterPlanV0's closed reply headers with the new version and tag.
Echo the correlation ID. Success has zero status and reason and exactly
one data field, `capsule.plan-registration` (1–4,096 bytes). Validate the
canonical V0 PlanRegistration object type, version, nonzero ID, positive
sequence, exact plan SHA-256, installation, epoch sequence and digest,
Supervisor ID and expiry. The daemon returns only the nonzero 16-byte
RegistrationID to the CLI. Neither hop grants content retrieval.
Refusals use the six header fields with V0 status and reason codes and
no application data. A malformed or missing reply cannot undo a commit.

Reject inconsistent commitments, missing roles, crossed fields and
limits above trusted ceilings without clamping. After registration,
refuse substitutions against the retained registration and its exact
bytes. A fully consistent alternate pre-registration proposal is fresh.
The five fields carry no independent expected plan digest. Even a
malicious daemon can propose different consistent bytes. Registration
grants no approval. Under [ADR-0043](0043-freeze-broker-rendering-and-approval-verification.md)
the independent Broker re-fetches Supervisor-retained bytes by ID,
verifies the binding and presents those bytes for exact, one-use,
attempt-bound approval. Matching a correlation ID alone proves nothing.

### Offline evidence

[Generated cases](../../schemas/conformance/inline-registration-v1/vectors.json)
use typed dictionary entries. Prefixes `u:`, `s:` and `d:` denote unsigned
integers, strings and hex data. Patches replace a field, omit or duplicate
it, or synthesize a zero-filled data field. A header failure precedes
application decode. A shape case fits the allocation bounds but must fail
content validation. This fixture notation adds no transport bytes.
No new CBOR object, CDDL or field-manifest target is introduced.

Run `pnpm test` (includes the generator's `--check`) and
`go test ./internal/execution/registrationstate -run TestInlineRegistrationV1`.
[TypeScript](../../packages/protocol/src/inline-registration.test.ts)
reconstructs preferred bytes under the ordinary public proposal context.
[Go](../../internal/execution/registrationstate/inline_registration_test.go)
decodes the candidate objects and compares the M8 stored bytes after
clearing the original buffers. Each initial success starts from a clean
fixture store. Retry uses the next deterministic ID and sequence. These
known answers are test expectations only. A caller cannot predict a real
ID or infer which identical submission committed after reply loss.
The fixtures use a 10,000 ms wall-time ceiling and a 65,536-byte output
limit. No general resolver, scheduling, peer or platform claim follows.

## Consequences

Passive fixture conformance **PASSED**. Installed registration remains
**BLOCKED**. Adoption requires explicit ADR-0044 routing approval,
native method and deadline qualification, installed identity, trusted
resolvers, and storage and recovery evidence. The M8 fixed store is
a custody oracle only. A locator-only Supervisor reply remains an open
alternative for separate review. It is not adopted.
