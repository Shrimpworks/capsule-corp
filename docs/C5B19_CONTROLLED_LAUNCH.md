# C5b19 — controlled launch and message authentication

December 14, 2026 · Capsule maintainer decision · baseline 79087b1

**PASSED** for two document comparisons. Gate 4 planning is
**IN_PROGRESS — TRENDING_GOOD**. Native selection and Gate 4B/4C remain
**BLOCKED**. No deployment, signing, registration, probe or live execution.
No change to [Gate 1](C5B19_GATE1_CUSTODIAN.md),
[Gate 2](C5B19_GATE2_SUCCESSOR.md), ADR-0048 or the accepted simulations.

## Recommendation

Keep the current refusals. Separate the decision to let code start from
the decision to let a particular process receive anything valuable.
A directly signed harness is the simplest comparison for a future design.
It would change the interpreter row and harness ancestry. It cannot be
substituted into the frozen mapping.

**First decision for the maintainer.** Must the OS prevent a second
process from starting, or may an inert second process start provided it
can never acquire authority? The current contract requires exclusion
of other shell invocations and disqualifies a second harness even before
consent. Keep that rule unless explicitly revised. If inert starts are
acceptable, require a separate proof of rightful first admission. A
first-come lock could select the wrong copy. Even an inert copy could
consume a one-use opportunity or trigger a service.

## 1. Controlled deployment

**Documented facts.** Apple describes [managed background tasks](https://support.apple.com/en-ca/guide/deployment/dep931381403/web)
on macOS 15 and later as protected installation of executables and job
configuration. [Managed login rules](https://developer.apple.com/documentation/devicemanagement/servicemanagementmanagedloginitems)
automatically allow matches. [Launch constraints](https://developer.apple.com/documentation/security/applying-launch-environment-and-library-constraints)
can refuse an unexpected executable or launcher. None of those reviewed
contracts says that an unmatched job cannot start the same image.
This comparison assumes no enrollment or new management authority.

| Control and owner | When it helps | Residual gap |
| --- | --- | --- |
| Administrator seals epoch, binaries, configuration and isolated account before login | Detect changed bytes and reject stale manifests | The hash describes the approved file, independent of what started the process. |
| Administrator inventories system, user and Aqua jobs, overrides and competing sessions | Detect known duplicates at inspection | A snapshot cannot exclude later registration, reload or another namespace. Require continuous enforcement through retirement. |
| OS constrains code and launcher before entry, launchd limits a job to one invocation | Reject wrong images and repeats of that job | Same allowed images under a different job can have the same measured inputs. |
| Job checks in for a reserved Mach name | After entry, a receive right can distinguish some callers in one namespace | Requires independent control of registration, domain, name and epoch. Adds a right and potential activation. Cannot exclude entry. |

**Observation.** In the macOS 26.5 SDK, launchd.plist(5) lines 629–664
scope LaunchOnlyOnce to the job. HideUntilCheckIn reserves a name and
delays lookup but is explicitly incompatible with XPC. The latter is
no fix for the existing XPC exchange. Keep the custodian endpoint separate.
See [the static comparison and SDK paths](C5B19_LAUNCH_IDENTITY_RESEARCH.md).

**Inference.** Take the approved login and vary only the originating
job while keeping protected files, launchd, responsible image, UID and
session fixed. The above file and image checks produce the same result.
This does not establish reachability. Closing the row requires an OS
contract excluding the alternate state for the whole epoch, including
user job control, or a reviewed change in the claim. No such exhaustive
control was identified. Do not deploy MDM simply to obtain a plist hash.

## 2. What a receiver can verify

[Apple DTS](https://developer.apple.com/forums/thread/681053) recommends
peer code requirements for modern XPC. For the C API configure one
[peer requirement](https://developer.apple.com/documentation/xpc/xpc_connection_set_peer_code_signing_requirement%28_%3A_%3A%29)
before activation in each direction, covering the exact permitted role.
A failed installation of that requirement must end the exchange.
[SecCodeCreateWithXPCMessage](https://developer.apple.com/documentation/security/seccodecreatewithxpcmessage%28_%3A_%3A_%3A%29)
can derive a dynamic code reference from a received message's audit
context. Validate the code against independent policy. Constructing the
reference alone makes no authorization decision.

**Observation.** Compare SDK Security.framework/Headers/SecCode.h
193–211 and 220 onward with usr/include/xpc/connection.h 689–695 and
772–795. The return is a code reference. The audit session accessor
returns a session ID. Neither supplies the 32 sender bytes for P.
This is a bounded public-interface finding. It does not establish
platform impossibility.

**Paper replay of the [closed exchange](C5B19_GATE2_SUCCESSOR.md#closed-exchange).**
These are expected decisions, with no assertion of installed behavior.

| Point | Distinguishing case | Required decision |
| --- | --- | --- |
| Before 1 | Same signed harness, wrong job or second start | No hello. A custodian filter runs too late to prevent activation. |
| 1–2 | Wrong role or same-team sibling, unexpected service | Reject in either direction. Pin the service instance separately. |
| 3–4 | Original endpoint reaches a second copy of the same image | A code match can still pass. Both parties must independently observe both process records for signed Q. Stop before owner approval if either is unavailable. |
| 5–6, 9–10 | Valid receipt presented by a different sender or after phase loss | Reject before writers or acknowledgment. Preserve closure proof and irreversible phase consumption. |
| 7–8 | Second anonymous connection, listener replaced or stale session | Require original live task, listener, nonce and signed history. Refuse any named retry. |
| After 8 | Same PID across exec, changed image, or standalone verifier | Preserve birth and prior signed retirement. Revalidate the new token, image and ancestry separately. |

A nonce binds a transcript to knowledge of a secret. A fresh per-process
key could prove possession, but still needs trusted enrollment of the
right instance, non-transferability and binding to the actual sender
of each delivery. A forwarded valid signature alone would authenticate
the signer. A PID lookup, caller-provided token or code match does not
close the gap. The frozen protocol therefore stops before message 1
on origin, and independently cannot substantiate Q at 4 even if origin
is assumed solved.

## 3. Lessons from other programs

- [Sparkle's installer advisory](https://github.com/sparkle-project/Sparkle/security/advisories/GHSA-g3hp-f6mg-559v)
  records a validation gap after an installation stage, patched in 2.9.2.
  Carry peer checks across every phase and replacement connection.
- [Chromium's Mach rendezvous change](https://chromium.googlesource.com/chromium/src/base/%2B/8290b78ce056c15f69734252a5b2333b65599cb4%5E%21/)
  associates an expected child with a process requirement, uses the
  Mach sender audit token during validation and supports checking the
  server before using returned ports. That revision gated enforcement
  behind flags. It illustrates a transport choice, with no claim about
  current defaults or equivalence to XPC.

## Decision order and stop conditions

1. Retain the frozen branch as evidence. If pre-entry exclusion remains
   mandatory, seek a documented exclusive launch restriction first.
   Do not spend a native trial trying to prove a universal negative.
2. If the owner permits a different admission point, compare a direct
   signed harness with a protected job-specific capability against
   duplicate first arrival, domain collision, extra activation, inherited
   rights and loss. Reject any design where an alternate wins authority.
   This would reopen Gate 1 and the affected Gate 2 policy and role rows.
3. For exact P, prioritize a paper comparison of authenticated Mach
   trailers on the actual authority-bearing messages. A separate Mach
   handshake cannot by itself authenticate later XPC messages. Replacing
   XPC would reopen transport, reply and port rights, FD ownership,
   interruption, replay and disposal evidence. Keep XPC unless an
   independently reviewed change accounts for all of them. An equivalent
   instance proof would also require revised P, Q and affected fixtures.
4. Only after both mechanisms have a defensible contract, consider the
   [separately authorized inert study](C5B19_LAUNCH_IDENTITY_RESEARCH.md#next-decision-and-stop-rule).
   No experiment or product admission follows from this report.

High confidence in the distinction between code, job and instance.
Installed attribution, exclusive job control and equivalent instance
binding remain unknown. No configuration, entitlement, dependency or
runtime change is proposed for adoption here.
