# ADR-0054: Propose a runner prelude for transport v2

- Status: Proposed
- Date: 2026-12-20
- Proposed successor to: [ADR-0046](0046-freeze-passive-typed-guest-transport.md)

## Context

[B1 and B2](../RESIDUAL_RISK_PROOFS_A_B.md) distinguish the intended child
from another genuine runner and a spent attempt from a retry. Under the
[selection test](../C5B19_GATE4R.md), reversing intent while keeping arrival
order fixed must reverse the eligible child. A nonce given to the first
arrival fails that test. A matching response authenticates only possession
of the Supervisor-created pipe ends. A relay can produce the same transcript.

## Decision

Propose a mandatory host-only prelude for a separately materialized v2
profile. Preserve [0041](0041-freeze-passive-fixed-owned-guest-successor.md)
v4 slots and the [#470 startup inventory](https://github.com/Shrimpworks/capsule-corp/blob/1df426aa692826b847fc3a4e134f4fab9f2aaed4/docs/RUNNER_STARTUP_CONTRACT.md).
No new slot, socket, listener, lookup, argument or environment value.
Pin v2 in the approved profile before consumption. No negotiation, detection
by first byte, fallback to v1 or retry. Reject bare ready, start and payload
bytes in place of the prelude. The subsequent guest frames and all v1
vectors remain byte-for-byte unchanged. Existing profiles cannot opt in.

### Order and authority

1. Only the fresh winning [consume/create](0011-supervisor-registered-plans-and-one-use-attempts.md)
   transaction may advance. Retain registered source and inline input under
   [0050](0050-retain-canonical-inline-input.md). Require durable prepared
   teardown under [0047](0047-prepare-teardown-obligation-before-launch.md).
   Ambiguous commit forbids spawn. No attempt lookup can recreate this edge.
2. Before creating its one exact child, the Supervisor creates six fresh
   anonymous pipes. It retains readers for child stdout 1, stderr 2 and
   completion 7, and writers for control 3, source 5 and input 6. Give the
   opposite ends only to that child through startup inventory. Preserve
   null 0 and immutable root 4. Exclude other holders and close redundant
   copies before use. Keep stop, reap and drains independent of the handshake.
3. Require startup checks, published exact child identity and independent
   two-way custody before challenge delivery. Both sides must have trusted
   expected bindings independent of incoming bytes. Compare each ordered
   pair of ends, direction and exclusive holders with the pinned slot record.
   Any unknown, alias, substitution or forwarding refuses. Repeat at response
   and maintain through closure. This independent check authenticates the
   peers on **all six** pipes. The exchange on 3 and 1 alone cannot
   authenticate 2, 5, 6 or 7, or establish exclusivity even on 3 and 1.
4. Reserve the first record on 3 for the challenge and on 1 for the reply.
   The child consumes one challenge, validates it against its independent
   record and replies once, then waits for normal authorization. The
   Supervisor consumes the reply once before any ready/start sequence,
   root use, source/input frames or VM effect. Preserve later readiness,
   start, completion-last and cancellation rules. A match grants no start,
   approval, evidence or result authority. Never log or forward these bytes.

### Fixed wire record

Exactly 196 bytes per direction. All identifiers and digests are raw octets
in existing order. The child copies bytes 4–195 exactly and substitutes the
response tag. No padding, length prefix, textual encoding or optional fields.

| Offset | Bytes | Value |
| ---: | ---: | --- |
| 0 | 4 | ASCII CH02 on 3 or RS02 on 1 |
| 4 | 16 | Installation ID |
| 20 | 32 | Current trust epoch digest |
| 52 | 16 | Supervisor ID |
| 68 | 16 | Registration ID |
| 84 | 16 | Consumed AttemptID |
| 100 | 32 | Approved v2 profile digest |
| 132 | 32 | Digest of the exact published child identity record |
| 164 | 16 | Lifecycle owner session ID |
| 180 | 16 | Fresh unpredictable Supervisor random bytes |

Reject zero fields. Draw once from a trusted cryptographic random source,
independent of the approval nonce. Refuse equality with that nonce or any
entropy failure. Never send the approval nonce. Compare the entire reply
against the locally retained expectation using the local attempt handle.
A changed random value can be detected only by the issuer. Refuse short,
extra, repeated, wrong-phase or mismatched records. Pipes are byte streams.
A future bounded reader must accumulate exactly one record within deadline
and reject stray bytes under the next phase's grammar, including split
duplicates. The offline model takes complete records only.

### Terminal state and evidence

One serialized installation ledger reserves the consumed ID before issue
checks. A pending entry can transition only to spent, before response checks.
Use the existing approved start deadline on a monotonic clock, exclusive at
equality, never extended by progress. Bound entropy, reads and writes by it.
Loss, clock regression, timeout, EOF, cancellation, partial delivery, crash
or uncertainty burns the attempt. No regrant, reconnect, second child or
retry. Discard pending state on restart and reconcile from durable spend
and teardown only. Keep capacity fenced until independent absence and
settlement. Never signal a recycled PID. The model has no durable store.

The [Go fixture](../../internal/execution/hostrunnerprelude/prelude.go)
uses closed outcomes `invalid`, `spent`, `custodyUnknown`, `expired`,
`entropyFailure`, `malformed`, `lost` and phase-local `matched`. Its
custody flags, ordered pipe tokens and child digest are synthetic inputs.
No platform verifier, canonical child-record encoder or live deadline
scheduler is provided. Never accept these assertions from a caller.
[Tests](../../internal/execution/hostrunnerprelude/prelude_test.go) pin both
records and exercise custody changes, byte mutations, races and loss.
Run `go test -race ./internal/execution/hostrunnerprelude`.
Follow the [fixed envelope reuse decision](../ECOSYSTEM_REUSE_AND_ADOPTION.md)
with existing Go types and standard library only. No new dependency,
cryptographic construction or product consumer. The transport owner must
recheck vectors and fault cases on change or remove the whole proposal.

## Consequences

Apple primary sources checked offline in the local Darwin manual pages
(`man 2 pipe`, `man 2 posix_spawn`, `man 2 dup`, `man 2 fork`).

- [documented] pipe(2) returns read and write ends. posix_spawn(2) describes
  inherited descriptors, file actions and the returned child PID.
- [documented] dup(2) duplicates a descriptor and fork(2) copies descriptors
  into the child. [inferred] Direction, metadata and a correct echo therefore
  cannot distinguish a copied endpoint from its intended holder.
- [unverified] Prove independent enrolled Supervisor origin to the child,
  exact Supervisor-created child continuity through exec and publication,
  and independent delivery of trusted expected identity and session to both
  sides. PID, signature and first arrival are insufficient.
- [unverified] Prove no duplication or transfer **before first use** or
  subsequently for either end of every pipe, including concurrent inheritance,
  pre-main code, rights transfer and substituted peers. Demonstrate on the
  exact installed build with two genuine children, swapped intent, copied
  ends, loss, restart and stalled teardown. Require independent review.

Offline containment item 2 **PASSED** for passive fixtures only.
Live custody and admission **BLOCKED** until these gates and the existing
profile, installation and lifecycle requirements close.
