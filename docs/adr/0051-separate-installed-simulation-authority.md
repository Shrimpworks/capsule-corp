# ADR-0051: Separate installed simulation authority from execution

- Status: Proposed
- Date: 2026-12-14
- Scope: owner-only development checkpoint before any guest admission

## Context

[Milestone 8](../MILESTONE_8_INTEGRATION.md) joined one public approval to
one FakeBackend history. Its known answer uses an execution audience and
test-installed public key authorization. A legitimate signature with that
audience could be misused if issued for a simulation and subsequently
accepted by an execution consumer. The fixture cannot be promoted.
[ADR-0040](0040-freeze-owner-only-internal-alpha-posture.md) still defines
the actual internal alpha. This intermediate checkpoint cannot meet it.

## Decision

Propose one separately built, simulation-only installation. Preserve the
existing allocation of roles. Add no helper, execution method, guest driver
or shared authority store. The following are requirements for a later
profile and byte-contract review. This ADR neither freezes those bytes
nor registers any identifier.

1. **Separate builds and principals.** Issue a distinct versioned signed
   role tuple, installation ID, trust epoch, purpose-specific keys, service
   identities, private containers and store format. Deny cross-membership
   with both execution and previous simulation versions. No launch or
   hypervisor entitlement, backend selector, runtime, guest image, helper
   channel or execution endpoint in the simulation build. Verify the final
   sealed closure and effective entitlements. A source flag is insufficient.
2. **Separate requests.** Only the enrolled private CLI may submit one
   bounded proposal through the daemon. The Supervisor owns immutable
   registration per [ADR-0050](0050-retain-canonical-inline-input.md).
   Bind the simulation profile in the plan itself. Keep raw input out
   of Broker, agent and log output. No mode, profile, clock, target or
   replacement input from the caller. Preserve existing V0 contracts.
3. **Separate human decision.** The native Broker independently fetches
   registered data and explicitly renders “Simulation only. Your source
   will not run.” Require fresh presence and a distinct simulation key
   inaccessible to the daemon and all execution roles. Bind signed object
   type, context, version, purpose, audience, authorized key identity,
   installation, epoch, Supervisor, registration, exact plan and profile
   commitments, nonce and validity interval. Select the candidate verifier
   from authenticated service and installed policy before decoding.
   Neither verifier may try the other format, key or audience on failure.
4. **Separate state.** Persist only simulation records. Keep execution
   attempts disabled at bootstrap, normal operation, recovery and upgrade.
   Consume a decision and create a single simulation record atomically.
   Resume by simulation ID only. A simulation ID cannot be converted to
   an AttemptID. The fixed result describes the rehearsal and makes no
   assertion about source behavior. No execution receipt, result signature
   or real teardown evidence. Label every owner view and agent summary
   as simulated. Disclose full content only to the authenticated owner.
5. **Separate retirement.** Stop admissions, settle outstanding simulation
   records, preserve replay and audit obligations, retire the old identities
   and require fresh enrollment before any execution installation. Never
   import state, reconstruct grants, migrate locators or reinterpret bytes
   across this boundary. Missing or uncertain history fences the identity.

## Consequences

- Reject a shared binary selected by a runtime flag and a common
  authorization key with display-only labels. Neither makes accidental
  routing fail closed. An unsigned local rehearsal remains available for
  offline development but provides no installed identity evidence.
- Maintaining a separate profile costs an additional identity, storage,
  update and retirement qualification cycle. Revisit the need for an
  installed rehearsal if it adds little evidence beyond offline M8.
- [M9](../MILESTONE_9_PREPARATION.md) tests only fixed unsigned examples
  and the existing verifier. Before implementation require maintainer
  disposition, versioned schemas, independent cross-language vectors,
  both-direction signature and key substitution tests, installed
  nonmembership evidence, resource and recovery qualification, independent
  review and separate owner authorization. Until then keep installed
  consumers disconnected.
