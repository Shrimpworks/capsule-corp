# C5b19 — can macOS establish the required launch identity?

December 14, 2026 · Decision owner is the Capsule maintainer.

**PASSED** for five desk studies and a static comparison.
**BLOCKED** for the frozen launch mapping, native work and Gate 4B/4C.
The [offline result](C5B19_GATE3_V2_HANDOFF.md) stands. No job was
registered, signed or launched. No OS probe, operational key, grant,
real service, fixture, Supervisor or guest was used.

## Decision

Do not build the six-role deployment yet. Prefer a directly launched,
signed harness for the next design comparison. Removing the interpreter
eliminates one identity transition. It leaves a separate question open.
**How does the harness establish that this invocation belongs to the one
authorized job before it can exercise authority?** A signature verifies
which image is running. The approved plist hash describes a file. Neither measurement alone
identifies an invocation.

Prioritize a design review of job-bound admission and message-bound
identity. Require both to have credible public interfaces before reopening
implementation. Keep the current Gate 2 packet and all denials in force.
The [controlled deployment and XPC comparison](C5B19_CONTROLLED_LAUNCH.md)
identifies the remaining decisions before message 1 and at message 4.
A different role count, extra activation surface or different process
binding requires a scoped Gates 1–2 decision and affected replay review.
This report proposes no change to [ADR-0048](adr/0048-separate-c5b19-evidence-custody.md).

## 1. Which risk are we trying to retire?

[ADR-0047](adr/0047-prepare-teardown-obligation-before-launch.md) starts
with delayed storage publication exceeding the teardown bound. Its
engineering question is whether stop and authoritative reap can proceed
with one write pending. The [threat model](security/THREAT_MODEL.md)
also requires one-use authority, exclusion of same-user substitution and
truthful evidence. These questions require different observations.

| Claim | Minimum evidence | Current disposition |
| --- | --- | --- |
| Control ordering under delayed or failed storage | Simulated histories, independent oracle, lost-custody and late-time regressions | **PASSED** for the bounded offline model only |
| Native timing on a particular machine | Exact approved images, actual clocks, wait and shutdown observations under the approved matrix | **BLOCKED**. Simulation cannot show scheduler or installed behavior. |
| Authority for any C5b19 attempt | Exact owner decision, independent consumption, release and role binding, protected handoff, containment and evidence through last read | **BLOCKED**. All adopted prerequisites apply even to a benign run. |
| General product admission | Hostile guest, backend, product trust and recovery evidence under their own gates | Outside C5b19. The paper register and test keys are not a product design. |

A smaller identity study can answer a platform question without creating
a lifecycle target. It cannot establish native teardown timing or waive
any C5b19 control. Changing platforms would leave the macOS question open.

## 2. Can signed constraints identify the job?

**Documented.** Apple separates [executable constraint facts](https://developer.apple.com/documentation/security/defining-launch-environment-and-library-constraints)
from [where the checks apply](https://developer.apple.com/documentation/security/applying-launch-environment-and-library-constraints).
A job's SpawnConstraint restricts its selected executable. Embedded
constraints check self, launcher and responsible executables. I found
no published fact in that list selecting the exact login plist, script
argument or owner ceremony. The SDK's EndpointSecurity/ESMessage.h
lines 201–206 specifically distinguish direct script execution from a
script passed to an interpreter. The latter lacks that exec event's
dedicated script field. Arguments may be observable separately.

**Static comparison.** On the pinned archive, the release's final 32
bytes match SHA-256(peer.bin). Bytes 4–35 of peer.bin match the login
plist hash. All seven 215-byte rows agree with the policy, including
launchd itself. These inert fixtures contain the expected mapping only.

For each option hold target, launcher, responsible image, launch type,
session and protected reference files constant. Change only the assumed
originating job label. Then independently change the launcher hash.

| Candidate | Different job, identical measured inputs | Wrong launcher hash | Cost and decision |
| --- | --- | --- | --- |
| Existing interpreter | Indistinguishable | Distinguishable | Also needs exclusive shell invocation and wrapper exec attribution. Hold. |
| Direct signed harness | Indistinguishable | Distinguishable | Removes wrapper, interpreter and first exec dependency. Preferred for investigation. |
| Signed bootstrap | Indistinguishable | Distinguishable | Extra signed role and transfer. Reconsider only if it owns an independently proven, nontransferable admission capability. |

This is an information comparison. It deliberately assumes the same
images and does not show that a second job can be installed or launched.
An enforced restriction making the second state unreachable would change
the result. Adding another image hash to the comparison would not.

**New lead.** SDK launch(3), sections MACH PORTS and ERRORS, and
servers/bootstrap.h lines 84–88 describe job check-in for a declared
Mach service. A successful check-in conveys a receive right. The manual
describes refusal for a name outside the calling job's definition or
one already checked in. launch.h lines 165–198 separately document
caller-owned socket activation. A declared resource is a stronger
candidate observation than a process reading an expected label.

**Limit.** Neither interface alone proves the exact administrator plist,
epoch or absence of another job. Check-in occurs after image entry.
A new advertised name or socket may itself enable activation, introduce
rights or violate the no-extra-trigger constraint. Do not add one to the
current harness. Never appropriate the custodian's existing endpoint.
First evaluate whether an administrator-enforced, exhaustive job allowlist
can rule out the alternate state without granting a new capability. Otherwise
determine whether a unique, protected binding can be established
without a new trigger, alternate namespace, retained right or child
inheritance. Reject resource check-in if these conditions fail. If the requirement is exclusion
before the first instruction, a check inside main is already too late.

## 3. What survives replacement?

**Documented.** SDK posix_spawnattr_setflags(3) lines 106–113 and
execve(2) lines 150–155 support replacement with PID and parent PID
continuity. [Apple's exec event](https://developer.apple.com/documentation/endpointsecurity/es_event_exec_t)
and SDK EndpointSecurity/ESMessage.h lines 233–243 distinguish the
calling and replacement images and their execution versions. A new
execution can share a PID with its predecessor while the audit tokens
differ. ESMessageCore.h lines 59–72 describe birth time, parent and
responsible tokens, including possible self attribution.

**Inference.** Keep the two-part check in the packet. Compare birth and
PID continuity separately from the new image, current token and old
signed session. A PID alone or equal token hashes across exec would
misstate the evidence. The event schema does not define which executable
the launch-constraint evaluator selects at SETEXEC. Importing an Endpoint
Security observer would also require [entitlement and user authorization](https://developer.apple.com/documentation/endpointsecurity/es_new_client%28_%3A_%3A%29).
Do not add that privileged dependency for this study.

## 4. Which process is responsible?

Apply the [role table](C5B19_GATE2_SUCCESSOR.md#role-enforcement) exactly.
For custom images retain strict team and signing identifier, pinned
launcher and responsible hashes, immutable prepublication and signed
library restrictions. Use system identity for Apple images. Reject any
unverified substitution. The following are assessments of specified
relationships. No installed row is accepted.

| Role | Required launcher / responsible | Assessment and decisive evidence |
| --- | --- | --- |
| Interpreter | launchd / launchd | Image restriction plausible. Same-shell job and argument exclusion lacks a documented discriminator. |
| Harness | interpreter / interpreter | Birth continuity plausible. Exact outgoing and responsible classifications across exec remain unknown. Require alternate login and shell-entry denials. |
| Supervisor | harness / harness | Best documented fit for direct helper launch. Still require actual constraint match and same-team sibling refusal. Descriptor rights require their own checks. |
| Fixture | Supervisor / harness | Parent is plausible. Grandchild responsibility cannot be inferred from Apple's direct-helper example. Require the exact responsible match plus no inherited store access. |
| Verifier | harness / harness | Preserve OS parent independently. Require original birth, signed predecessor and exact launcher checks. Reject standalone entry and stale retirement. |
| Custodian | launchd / launchd | Apple describes initiating-app responsibility for XPC services. The exact system-domain Mach job running under the experiment UID needs separate evidence. A launchd parent alone cannot settle it. |

Do not generalize Apple's XPC example to every launch daemon. Conversely,
do not infer that a system-domain job must have launchd as responsible
image. Neither result is confirmed here. The SDK documents LaunchOnlyOnce
in launchd.plist(5) lines 629–633. That concerns repeat invocation of one
job. It cannot authenticate a client or establish the origin of a login.

## 5. Can XPC supply the exact process binding?

**Documented.** The [peer code requirement](https://developer.apple.com/documentation/xpc/xpc_connection_set_peer_code_signing_requirement%28_%3A_%3A%29)
filters incoming messages. SDK xpc/connection.h lines 785–795 describe
listener rejection and reply failures. This check does not prove that a
service never activated. [Anonymous endpoint connections](https://developer.apple.com/documentation/xpc/xpc_connection_create_from_endpoint%28_%3A%29)
become invalid on listener loss. Retain that design and the ban on
named retries. Require proof of writer disposal independently.

[SecCodeCreateWithXPCMessage](https://developer.apple.com/documentation/security/seccodecreatewithxpcmessage%28_%3A_%3A_%3A%29)
uses the received message's audit context and returns a code reference
(SecCode.h lines 193–211). The reviewed public XPC headers and macOS
Swift interface did not establish an accessor for the exact 32 raw
sender bytes required by P. An audit session ID, code identity or PID
is not that digest. A Mach audit trailer exists in mach/message.h
lines 531–533 and 757. That does not give an XPC client the underlying
trailer or justify changing transport.

**Decision.** Keep code requirements and per-message validation. Require
a documented message-bound source for P, or a separately reviewed
replacement that distinguishes two instances of the same build and
rejects stale sessions, transferred endpoints and replacement replay.
A caller-supplied token, private API, nonce alone or PID lookup fails.
A successful ordinary code check cannot close this row.

## Next decision and stop rule

1. **Read-only design work first.** Write down the permitted launch and
   the same-image alternate launch. Identify the exact OS observation
   that separates them, its owner, when it becomes available and why an
   alternate process cannot reproduce it. Do the same for per-message
   sender identity. Stop if either has no defensible interface.
2. **Only after separate permission**, consider an isolated identity-only
   study of the remaining attribution questions. Use an explicitly named
   owned disposable macOS environment, inert signed role surrogates and
   synthetic inputs. Compare approved and alternate origin, direct and
   replacement entry, and original and lost listener. Vary one constraint
   per comparison and retain exact build, role, expected denial and actual
   decision. No operational witness, lifecycle target, storage worker,
   guest, credential access or production data. Stop on any extra
   activation, missing identity, ambiguous denial or unexpected authority.
   This is a proposed scope, not a runbook or permission.
3. Bring the results back to the maintainer. Only then choose whether
   to revise Gate 1 role authority and Gate 2 policy, manifests and P.
   Reverify affected simulations. Preserve the existing baseline and
   [ordinary-first qualification order](C5B19_GATE4_V2_PLAN.md).

## Reproduction and confidence

Project 54c9604, [reviewed packet b1cf218](https://github.com/Shrimpworks/capsule-corp/blob/b1cf21853de968e73290653494f4a593a7ff8496/docs/C5B19_GATE2_SUCCESSOR.md),
[archive 443cb17](https://github.com/Shrimpworks/capsule-experiments/tree/443cb17a2dad55d8ba6070bc013ca46fb606a993/experiments/typed-guest-transport-c5b19-custody-v2).
Read the macOS 26.5 SDK under Xcode's MacOSX.platform. Manual pages are
under usr/share/man, headers under usr/include and SecCode.h under
Security.framework/Headers. Search the public XPC headers, XPC Swift
interface and SecCode.h for audit token and session declarations.
The following passive check reads only the three archive fixtures from
the linked directory. It projects the image checks and expected login
hash, never an observed job label. The synthetic bootstrap represents
the same image in the two hypothetical jobs.

```python
from hashlib import sha256
from pathlib import Path
d = Path("deployment")
p = (d / "peer.bin").read_bytes()
r = (d / "release.bin").read_bytes()
assert p[:4] == b"C5P2" and len(p) == 1541
assert r[-32:] == sha256(p).digest()
assert p[4:36] == sha256((d / "login.plist").read_bytes()).digest()
rows = [p[i:i+215] for i in range(36, len(p), 215)]
assert [tuple(x[:3]) for x in rows] == [
    (0,255,255), (1,0,0), (2,1,1), (3,2,2), (4,3,2), (5,2,2), (6,0,0)]
for launcher in (rows[1][3:23], rows[0][3:23], sha256(b"bootstrap").digest()[:20]):
    def observed(job):
        return rows[2][3:23], job["launcher"], launcher, p[4:36]
    approved = dict(label="approved", launcher=launcher)
    assert observed(approved) == observed(dict(approved, label="other"))
    assert observed(approved) != observed(dict(approved, launcher=bytes(20)))
```

High confidence in the byte comparison and documented distinctions.
Limited confidence in exact installed attribution until observable
evidence exists. Absence from the reviewed APIs is a research gap,
not a finding that macOS cannot support the objective.
