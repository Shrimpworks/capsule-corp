# C5b19 D2 offline checkpoint

**D2 — `PASSED`** at `b470951d6f4d55f95d561547a4d8df5a2ae00af8`.
The orchestrator accepts the offline contract after independent review 2
of 3 returned **Ready**. D3 is next. Gate 3 is `IN_PROGRESS — TRENDING_GOOD`.
No native execution, child run or product admission is authorized.

[Experiment revision](https://github.com/Shrimpworks/capsule-experiments/tree/b470951d6f4d55f95d561547a4d8df5a2ae00af8/experiments/typed-guest-transport-c5b19-benign-teardown)
in [archive draft #38](https://github.com/Shrimpworks/capsule-experiments/pull/38)
extends [accepted D1](C5B19_D1_OFFLINE_CHECKPOINT.md) without editing the
D1 source or tests. The [Gate 2 packet](C5B19_GATE2_IMPLEMENTATION_PACKET.md)
and [Gate 3 exits](C5B19_GATE3_COMPLETION_PLAN.md) remain authoritative.

## What was verified

| Obligation | Evidence and limits |
| --- | --- |
| Exact bytes | Three operations exported from D1 supply request, candidate record, three reply outcomes and one cancellation. The C encoder and actual Go archive agree on the 397/395/98-byte transaction data. Both check the 57-byte cancellation. Tests include the obligation and process identity preimages, bound fields, short/trailing inputs, substitutions and duplicates. |
| Pending and transport | C copies the pending request. Settlement requires the exact tuple and digests. Expired preparation stays closed on late settlement. A simulated writer exercises errors and every count through one byte over the frame. Real pipe registration and readiness belong to D3. |
| Publication | One C storage thread enters BridgeApply. Go copies the submission, checks generation and history, and orders owner lock, private temp creation, write, file sync, close, rename and directory sync through worker-only C operations. No path or lifecycle authority crosses the wire. The live operations compiled only. |
| Faults | The linked simulation covers identity and terminal at A–D for 0, 800, 1,200 and 1,600 ms, one normal case and seven preparation failures. Go probes separately check blocked A–C, competing submissions, replacement, failed and uncertain identity and terminal eligibility. Visible bytes and dropped replies cannot settle control. |
| Dependencies | Go 1.25.13 standard library and cgo, Darwin APIs and CommonCrypto. The archive retains the import list, lock inventory, source hashes and exact reproduction block. No product dependency or import changed. |

## Review and restoration

Pass 1 returned `BLOCKED` at `b8f7a08e13f11c9b02ff739360fae4b4333c068a`.
**Accept P2.** A changed generation could reach the C validator without
the test requiring refusal. Removing the guard passed all 40 linked cases.
The new check requires the correct begin decision on each one-byte change,
including independently valid alternatives that cannot settle the original
request. The same mutant now fails and restoring the guard passes all 40.
Seven selected Go mutants also failed the named tests. The archive records
the diagnostics under `inputs/ORIGINS.json` in `d2`.

Pass 2 returned **Ready** without actionable findings. The reviewer verified
the generation refusal assertion, six hashes and import closure, then reran
the offline ordinary and race tests, vet, build, tagged archive checks,
strict C compile and all 40 linked cases. The implementation task ran the
mutations. The reviewer inspected their diagnostics. No third pass was needed.

## Reproduction and next dependency

Use the D2 block in the [pinned archive plan](https://github.com/Shrimpworks/capsule-experiments/blob/b470951d6f4d55f95d561547a4d8df5a2ae00af8/experiments/typed-guest-transport-c5b19-benign-teardown/PLAN.md#d2-offline-implementation).
The bridge needs the explicit `c519archive` tag, c-archive build and final C
link. A standalone Go executable lacks the C worker symbols. Ordinary Go
checks alone omit this bridge. The linked driver replaces storage and time
effects. It cannot prove live durability, native scheduling or custody.

D3 must bind the pinned owner directory and sole worker, stop on transport
failure, keep the control lane independent of worker locks, and compare actual
simulated control traces to the D1 oracle. The
[overnight work plan](C5B19_OVERNIGHT_PLAN.md) defines sequencing and stops.
