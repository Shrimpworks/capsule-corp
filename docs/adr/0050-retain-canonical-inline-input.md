# ADR-0050: Retain canonical inline input with its registration

- Status: Proposed
- Date: 2026-12-14
- Scope: owner-only alpha candidate. Only the offline fixture contract is exercised.

## Context

The [integration assessment](../ALPHA_INTEGRATION_ASSESSMENT.md) found
that the plan commits to the canonical inline JSON digest and length while
the passive registration retains the source but lacks the JSON bytes.
A caller resupplying input at attempt time would violate ID-only selection.
A second independently published store would require its own coordination,
recovery, expiry and deletion rules.

## Decision

Propose retaining the exact canonical input under the same Supervisor
transaction as the source, manifest, full role bindings, plan and registration.
Bind each payload to exactly one registration in that image. Recompute
the source and input commitments independently. Reject noncanonical input,
partial custody, stale trust, ambiguity or any limit violation. Preserve
fresh registrations on retry. Approval consumption and attempt creation
remain atomic. Select the retained bytes by AttemptID alone from the same
verified generation as the created attempt. This confers no launch authority.

Keep [ADR-0040](0040-freeze-owner-only-internal-alpha-posture.md)'s one
owner and bounded store. Never replace input with a host path or reopen
a lost store as new authority. Retain bytes with their referenced history.
Stop admitting work before the active image reaches 8 MiB. The proposed
product path must budget for authority growth, metadata, archive references
and the other four stops before adoption. A sealed immutable reference is
an alternative only after separate binding, atomicity and lifetime review.

[ADR-0029](0029-select-authenticated-local-ipc-topology.md) and
[ADR-0044](0044-select-private-xpc-internal-alpha-cli-adapter.md) retain
their frozen V0 methods. A successor would need a distinct authenticated
method and closed input field. The existing 328,337-byte registration
application budget plus 262,144 input bytes gives a candidate upper bound
of 590,481 bytes before any additional framing. Requalify aggregate budgets,
request ownership, deadlines, exact field authority and cross-language
vectors before selecting a wire format. No V0 reader may infer missing
bytes from an old digest. No migration or fallback is authorized.

[ADR-0043](0043-freeze-broker-rendering-and-approval-verification.md)
continues to disclose only input digest and length. Do not claim the
owner saw the values. Changing that audience requires a separate
coordinated rendering and readback decision. No raw input is returned
to the daemon, browser or agent by the custody reader. Preserve
[ADR-0046](0046-freeze-passive-typed-guest-transport.md)'s canonical JSON
profile and attempt-bound transport requirements.

## Consequences

[Milestone 6](../OFFLINE_INPUT_CUSTODY.md) tests this ordering under
a private format. It changes no product endpoint, authority, approval
format, schema or installed storage. Test acceptance does not adopt
this proposal. Before any product implementation, resolve privacy,
retention, storage capacity and signed installation authority, review
the versioned contracts, and obtain a maintainer disposition.

## Adoption review

The [Milestone 7 review](../MILESTONE_7_DESIGN.md) recommends adopting
the custody invariant only. The maintainer disposition remains pending.
The test image, successor method, storage engine and installed operation
are outside that recommendation.
