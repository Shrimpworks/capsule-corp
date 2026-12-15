# ADR-0049: Park the C5b19 native candidate pending launch evidence

- Status: Accepted
- Date: 2026-12-14
- Decision owner: Capsule maintainer
- Scope: Gate 4R R6 for this experiment only

## Context

[Gate 4R](../C5B19_GATE4R.md) through R5 separated teardown timing
from launch authorization. A genuine process can be the wrong first
arrival. The current evidence establishes neither exclusive job origin
nor independent binding of a trusted parent to the intended child.
Message-bound process identity remains a separate open question.

## Decision

The maintainer accepted Gate 4R and parked the current native candidate.
Keep the XPC baseline, [ADR-0047](0047-prepare-teardown-obligation-before-launch.md),
[ADR-0048](0048-separate-c5b19-evidence-custody.md) and all accepted offline
scopes unchanged. Gate 4B and 4C remain **BLOCKED**. Do not allow duplicate
starts, move admission into the Supervisor or replace transport to work
around missing origin evidence.

Reopen feasibility only on new evidence for one of these routes.

1. An OS enforcement contract excludes alternate jobs and duplicate
   starts over the required domains and lifetime before authority.
2. An independently rooted parent can bind the intended child before
   any authority, including lookup. Reassess role and process budgets,
   inheritance, parent loss and any new privileged responsibility.

Apply the [Gate 4R exit test](../C5B19_GATE4R.md) before scheduling
further work. A passing origin argument still requires sender and receiver
custody, all affected specification reviews, replay and ordinary-first
qualification. No change to product admission or authority follows.

## Consequences

Preserve the accepted archive. Avoid repeated inventories or synthetic
runs without a new question. Native timing remains unknown. Independent
offline product integration may proceed under its own scope. Selection
of a next milestone is separate from this decision. Implementation,
platform probes, installation, signing and live execution are not
authorized by this ADR.
