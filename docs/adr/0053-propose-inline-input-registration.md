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

## Consequences

Installed registration remains **BLOCKED**. Require explicit routing
approval, independent conformance, installed identity, trusted resolvers,
storage and recovery qualification before adoption. The M8 fixed store
is a custody oracle only. Its known plans confer no installed authority.

### Open decisions

- [M7 §1](../MILESTONE_7_DESIGN.md) sends up to 4,096 PlanRegistration
  bytes to the daemon. The proposed narrower reply would return only
  the locator on success on both hops. Confirm the change before fixing
  the successor reply vectors.
- A crossed source or input commitment is detectable. A different valid
  plan with identical roles and payload commitments has no independent
  expected plan digest in these fields. Confirm the boundary for swap
  tests before defining pre-registration identity. Never trust a digest
  supplied by the same caller as independent evidence.
