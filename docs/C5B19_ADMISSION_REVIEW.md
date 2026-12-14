# C5b19 — can a duplicate start safely?

December 14, 2026 · Decision for the Capsule maintainer · f7299bd

**PASSED** for three offline comparisons. **BLOCKED** for changed authority,
a native candidate and Gate 4B/4C. No run, installation or adoption.
The [earlier comparison](C5B19_CONTROLLED_LAUNCH.md) locates the two
independent failures before message 1 and at message 4.

## 1. Admission and the first observable effect

The [threat model](security/THREAT_MODEL.md) includes same-user substitution
and restored state. Hold the administrator, owner station and OS trusted
within the experiment assumptions. Allow an alternate start of the genuine
unmodified harness for this comparison. It follows the same program and
has the same static entitlements. An inert start would already change
[Gate 2 role enforcement](C5B19_GATE2_SUCCESSOR.md#role-enforcement).
The [sole custodian](C5B19_GATE1_CUSTODIAN.md#4-original-instance-only)
still cannot restart, even to refuse.

**Candidate for challenge.** Direct signed harness, local admission
before any authority-bearing action, existing XPC custodian and unchanged
independent witness. A trusted deployment authority would have to bind
the particular authorized launch to a fresh epoch and original task before
entry. Require a local OS check available only to that task, unusable after
transfer, replacement, restart or rollback. Never send this proof as a
bearer credential. No implementation of this prerequisite is established.
A new broker or extra listener would itself change scope.

Before this check, no lookup, witness UI, key use, persistent write,
reservation, handoff, child or inherited evidence right. Failure exits
locally without touching the real opportunity. Audit static sandbox,
bootstrap and key access separately. If an alternate can exercise them
before the check, the design fails even if the normal code path exits.
After success still require independent recipient-side evidence of the
admitted original on every exchange. A local check does not authenticate
a peer to the service. Require effective denial of activation by unrelated
same-user callers independently of the check.

**Paper counterexample.** Let G be the intended launch and D an alternate
with identical approved image, account, session and configuration. Give
each a distinct, genuine task identity. The receiver has no pre-enrolled
mapping of those identities to intent. Swap which task is intended while
keeping the observed arrival order fixed. The correct choice reverses.
No selection using these observations can accept the rightful first
arrival in both worlds. A random challenge gives freshness to either.
Rejecting both is safe but cannot demonstrate useful admission.

| History | Required outcome | Deciding weakness |
| --- | --- | --- |
| G alone | Exactly G progresses under all other checks | Reject-all fails the positive control. |
| D alone or D before G | D has no effect, G stays eligible | A lock, first key or first authenticated token selects D. A server-side rejection may already activate the service. |
| G before D or simultaneous | D cannot consume, replace or disturb G | A race winner proves order only. An after-the-fact duplicate detector cannot undo activation. |
| D receives G's endpoint or a copied challenge | No new authority, no fallback | Require actual sender continuity and nondelegable admission independently. |
| Crash after independent spend, restored disk | Never restore eligibility | Keep paper spend final. Burn interrupted attempts. Do not treat this as harmless early duplicate refusal. |

A finite check held the two observed tasks and order fixed. Of the
four subsets (neither, first, second, both), only neither avoids selecting
a wrong task under both assignments of intent. None selects exactly the
intended task under both. This assumes no independent intent signal.
A trusted prebinding would break the symmetry. This is a logical result
only. The no-effect requirement
concerns protocol effects, not immunity to host resource exhaustion.
Missing proof stops qualification. A real duplicate still disqualifies
the frozen installation.

## 2. What changing transport buys

**Source check.** macOS 26.5 SDK under Xcode MacOSX.platform, usr/include.
mach/message.h lines 497–531 and 757–763 describe an opaque eight-word
audit token, its trailer and receive selection. sys/fileport.h declares
descriptor and fileport conversions. xpc/xpc.h describes xpc_fd_create
and xpc_dictionary_dup_fd. Declarations do not establish end-to-end
disposal. [Apple's task API](https://developer.apple.com/documentation/security/sectaskcreatewithaudittoken%28_%3A_%3A%29)
uses the token of a Mach message. [Apple's Mach guidance](https://developer.apple.com/documentation/xcode/conforming-to-mach-ipc-security-restrictions)
warns about losing higher-level protections and possible termination under
enhanced restrictions. Preserve all hardening.

| Choice | Sender evidence | Remaining proof and cost |
| --- | --- | --- |
| Frozen XPC | Peer requirement and message-derived code reference | No reviewed source for the exact raw sender digest. Retains the specified exchange and its outstanding native obligations. |
| Mach introduction then XPC | Token for introduction | A different sender can be hypothesized on a later delivery. A prior token cannot establish that delivery's sender. Adds rights and a second failure path. |
| Mach throughout, including responses | A kernel audit trailer on each received message is a candidate input to P | Replaces XPC custody. Must rebuild admission, protected receiver selection, one-shot activation, message limits, cancellation and rights accounting. |

For the last option require a complete kernel trailer on the actual
delivery, never payload bytes. Keep the token opaque, verify exact ABI
and hash width before comparison. Bind both original records independently
in 4. Recheck live birth, code and task separately, including sender exit
between enqueue and receipt. After 8 require the authorized verifier
transition and new token, never token equality across exec.

**Reverse direction matters.** A valid request sender does not establish
who controls a supplied reply port. A recipient checking the sender after
delivery cannot undo a misdirected grant. Require independent binding of
each destination to its authorized receiver through every delivery,
starting with the first exchange. Protect the anonymous endpoint in 2
and the private readback nonce in 3 before disclosure, then the signed
exchange, writers and store-only bookmark in 6, and readback in 8.
Reject unbound reply rights. Inventory every send, receive and
file right including queued, rejected, timed-out and interrupted messages.
Require the eight writers and store-only bookmark in 6. Before 10
require 9, the ordered send barrier and disposal of extra and transport
copies while the harness retains eight validated writers. A successor
needs equivalent evidence. Require eleven fresh ordered read-only
descriptors without aliases in 8. Include conversion failure, extra
copies, malformed descriptors, peer death and lost acknowledgment.
Exclude inherited service and transport rights in descendants and Mach
rights across replacement. Preserve only the specified descriptor handoffs. Require
clean reap, full writer closure and the continuous nine-second budget
from final closure through verification. No named retry after loss. A fileport declaration proves none of this.

## 3. Threat-model delta and decision

| Frozen property | Direct harness with inert starts | Effect of full Mach |
| --- | --- | --- |
| Exclusive login and interpreter ancestry | Lost by design. Direct launch changes the role graph and signed release. | No repair of origin. |
| No alternate activation or opportunity consumption | Conditional on the missing local gate and independent activation exclusion | Requires fresh bootstrap and service-loss proof. |
| Original sender through both anonymous connections | Exact P remains unresolved | Potential trailer input only. Reprove continuity and destination custody. |
| One-use owner decision and rollback resistance | Retain signed transcript, independent spend and loss rules | Rebind changed release and any changed encoding. Preserve the same independent checks. |
| No inherited store authority, bounded worker access | Required unchanged | Reprove handle confinement, closure and readback. |
| Supervisor alone controls lifecycle, stop independent of storage | Preserve existing tree and timing limits | No transport dependency during custody. Repeat affected fault and timing qualification. |

**Recommendation.** Keep the accepted XPC simulation as the baseline.
Do not authorize inert duplicates or a transport rewrite. A valid trailer
can identify the wrong first arrival perfectly. Ask for a documented
origin mechanism first, including how it excludes competing activation
before any service lookup. If none is available, park this native candidate.
Do not iterate on transport to compensate. If one emerges, separately
require exact XPC evidence or a reviewed transport successor with receiver
binding before even proposing an inert native study.

Changing admissible starts needs owner approval and revised Gate 1.
Changing XPC custody requires revisiting [ADR-0048](adr/0048-separate-c5b19-evidence-custody.md).
Either change needs new Gate 2 role, release and affected exchange fixtures,
independent review and affected Gate 3 replay. The [accepted simulation](C5B19_GATE3_V2_HANDOFF.md)
remains scoped to its original packet. High confidence in the selection
counterexample under its assumptions. Actual alternate reachability,
installed privilege, trailer semantics on the target and native timing
remain untested. No claim of platform impossibility.

## Independent challenge

**PASSED** for paper review only. One fresh GPT-6.3 Astra High reviewer
checked the draft (SHA-256
`baef4ff7caa2b730a90c74713e4df90d791a8696107544419d80c04ccbaf4dc0`)
against the frozen documents and upheld the selection argument under
its assumptions. Two P2 findings were corrected above after review.
The inventory now distinguishes working descriptors from transport
copies and covers all eleven readback descriptors. Destination binding
includes the initial endpoint and private nonce. The reviewer did not
independently verify SDK observations or review the amended text.
