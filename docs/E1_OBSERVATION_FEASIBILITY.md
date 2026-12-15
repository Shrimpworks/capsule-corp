# E1-15 observation feasibility and proposed scope decision

December 14, 2026 · Offline assessment **PASSED** · Existing E1 **BLOCKED**

**Recommendation.** Keep E1-15 intact. Decide whether a separate, strictly
diagnostic container experiment would be worth doing before investing in
a privileged observer. It could reject a bad identity candidate early.
It could never pass E1, close C3c, admit installation or authorize a probe.
No change to ADR-0045, the frozen matrix or either authorization follows.

## Which question needs which observation?

The [frozen matrix](MACOS_INSTALLATION_I2B3_SUPERVISOR_AUTHORITY_EPOCH_EXPERIMENT.md#mutation-matrix)
requires an empty **final** inventory in row 15. Its stop rules also prohibit
side effects during the run. The [proposal](E1_AUTHORIZATION_PROPOSAL.md)
requires evidence no prohibited effect occurred. The [later handoff](E1_OFFLINE_HANDOFF.md)
requires an independent baseline and continuous coverage through cleanup.
Keep the stronger operational condition until expressly revised. A final
snapshot and an interval claim require different evidence. Neither proves
the legacy process lacked authority to touch the current sentinel. That
question depends on working self-controls and classified cross-denials.

| Question | Available mechanism and limit | Decision |
| --- | --- | --- |
| Was the exact service registered at the end? | [SMAppService.Status](https://developer.apple.com/documentation/servicemanagement/smappservice/status-swift.enum) reports registration or authorization state. A lookup failure is ambiguous. Current status cannot exclude transient registration. | Require an exact service binding and a separately scoped observation. No registration or launch to obtain it. |
| Did the Coordinator run? | [Endpoint Security exec events](https://developer.apple.com/documentation/endpointsecurity/es_event_type_notify_exec) can report image execution. Apple requires a [restricted entitlement](https://developer.apple.com/documentation/bundleresources/entitlements/com.apple.developer.endpoint-security.client). [Sequence numbers](https://developer.apple.com/documentation/endpointsecurity/es_message_t/seq_num) help detect drops. | A missing event cannot establish full coverage. Require identities, subscription boundaries, event completeness and observer independence. No such observer is enrolled. |
| Were experiment keys absent? | [Apple access-group rules](https://developer.apple.com/documentation/security/ksecattraccessgroup) scope searches to accessible groups and specify the macOS data-protection or synchronizable condition. Even a correctly scoped query observes only matching visible items at that moment. | E1 excludes Keychain operations. Giving an independent observer role membership changes its authority. Process and file events alone cannot establish logical item history. No permitted mechanism identified. |
| Were roots, owners, stores or installs absent? | Owner checks can bind the two disposable entries. They do not cover other protected targets or prior transients. | No guessed paths or broad enumeration. Require an explicit target list, independent baseline, complete change history and final identity-specific checks. Missing visibility stays unknown. |

This is a scoped evidence gap. It does not assert macOS impossibility.
[Chromium's fake Keychain and scoped test queries](https://chromium.googlesource.com/chromium/src/%2B/28154a6fbbcaa037ae8692d96bc114286c57f6c7%5E%21/)
illustrate how to isolate API behavior for tests. Those tests cannot certify
absence on an installed host. Our [synthetic model](E1_OFFLINE_HANDOFF.md)
similarly tests decisions with supplied observations.

## Options and exit criteria

1. **Retain full E1.** Highest evidentiary value. First require a written
   source for each observation, scope, authority, identity, time bound,
   loss detection, independent verification and permitted cleanup. Stop
   at any unknown. Currently **BLOCKED**, including final key inventory.
2. **Add an observer or authorize narrow snapshots.** A separate identity,
   new privileges or group membership alter the experiment. A snapshot
   would still leave the interval open. Require a new trust review and
   explicit authorization before any access. Do not pursue this route
   solely for the present container question.
3. **Separate diagnostic, proposed only.** Freeze a new packet and identifier
   with independent review and an owner decision. First require a credible
   containment and residue plan that makes unobserved effects acceptable
   for that isolated test environment. If that cannot be justified, stay
   offline. Keep the same exact identities, no consent, two probes only,
   static Coordinator, inert group checks, refusal, owner cleanup and stop
   rules. Preserve every prohibition. Record which prohibited effects were
   independently observable and label every other class unknown. Static
   source, binary and dependency review constrain intended behavior only.
   A narrower claim cannot silently relax the existing run conditions.

For option 3, stop on any unexpected access. Only determinate evidence
from a separately authorized run that the legacy Supervisor can mutate
current private state without elevated consent could support a mutation-based
**NO_GO** for this exact candidate. Require independent adjudication against
the frozen criteria first. Reverse-direction mutation, unexpected reads and
uncertainty block a pass without establishing that finding. A clean comparison would
justify further research only. A prompt, observation gap within the new
scope, unverified cleanup, alias, changed input or unexpected access ends
the diagnostic. Never transfer a positive result to E1 or infer authorization
from this assessment. No new signing or platform work is requested now.

**Next decision.** Keep option 1 as the admission gate and prioritize
offline M8 work. Prepare option 3 only if early rejection would change
the engineering plan and the owner accepts the separately documented
residual uncertainty. Dynamic Keychain membership stays in its later gate.

## Independent review

Fresh GPT-6.3 Astra High passed the evidence assessment and blocked
ambiguous disqualification wording. After clarification, fresh GPT-6.2
Sol High review **PASSED** the decision scope and M8 boundary at SHA-256
658c953fdc1c35ae632e0bc45cfae42f77f15a0010e1eb6295e48577fedd99f6
before this review note. Neither review exercised platform behavior.
