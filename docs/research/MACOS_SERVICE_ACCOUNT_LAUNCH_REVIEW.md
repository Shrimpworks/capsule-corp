# Can a dedicated Mac service account identify the intended launch?

2026-12-19 · Defensive paper review · One owner, one Mac

**[inferred] Paper comparison PASSED. Proof B — no concrete exclusive-origin
contract. Proof A — no continuous observation proof. Both remain BLOCKED.**
Stop native work under [owner decisions 1–3](../CORE_MVP_DECISION_BRIEF.md#owner-choices)
and [ADR-0049](../adr/0049-park-c5b19-native-candidate.md). The useful gain
is narrower. An ordinary owner process cannot simply select a different
service UID. We still need to know which invocation was authorized before
even the first lookup. Keep XPC, Gates 4B/4C closed and native timing unknown.
No second host, install, probe, signing, implementation or live grant.

[source-read] This tests the [study's two counterexamples](../DEPLOYMENT_REDESIGN_STUDY.md)
against [Gate 4R](../C5B19_GATE4R.md) and the [controlled launch comparison](../C5B19_CONTROLLED_LAUNCH.md).
The labels distinguish repository text, public contracts [documented],
deductions [inferred] and open platform questions [unverified]. Labels
apply to the paragraph or table cell they introduce. “No documented refusal”
means the linked sources do not establish the required exclusion. It
neither establishes reachability nor rules out another platform mechanism.

## Give the proposal its strongest assumptions

[inferred] Under the [threat model](../security/THREAT_MODEL.md), assume
trusted OS and administration, hostile unprivileged owner code and a
compromised proposal daemon. Grant a protected, current image and plist,
a unique non-login service account (`_capsule`) with no delegated switching rights, and correct
initial installation. Keep the proposal daemon and interactive Broker
outside that UID. An administrator acting with elevated authority is a
trust transition. Malicious root is out of scope. Legitimate maintenance,
partial upgrades and stale jobs still need safe handling.

[unverified] The [proposal compared with ADR-0029](../adr/0029-select-authenticated-local-ipc-topology.md)
needs an explicit process graph. If launchd starts two services, each
needs independent enrollment and a binding to the same attempt. If one
job starts a Supervisor which spawns the launcher, the launcher has a
different immediate parent. Requiring launchd as its direct parent would
reject the intended chain. A single process has no second peer to check.
No packaging or sandbox compatibility is assumed for these variants.

## What macOS checks

- [documented] [launchctl(1)][ctl] distinguishes system, user and login
  domains. System changes require root privileges. [launchd.plist(5)][plist]
  limits UserName to the privileged system domain. Apple's [setuid(2)][uid]
  describes refusal outside permitted IDs without privilege.
- [documented] [WWDC23][wwdc] distinguishes OS use in Ventura, signed
  launch constraints enforced from 13.3 and launchd plist constraints
  enforced from Sonoma (14). [Apple's application rules][apply] check
  self, parent and responsible executables. A failing spawn constraint
  prevents that job from starting a mismatched image. The initiating
  XPC client can be responsible even when another process spawns the service.
  [Constraint facts][facts] include signing identity and launch type.
  Types 1 and 2 are reserved and type 3 describes Launch Services app
  launch from 14.
- [inferred] A signed parent constraint can reject a shell with the
  wrong identity. A plist constraint protects that plist's choice of
  executable. Neither direction in [these facts][facts] supplies an
  authenticated tuple of system domain, job, boot generation, original
  activation and owner intent. Do not equate responsible with parent or
  assume a constant responsible identity after demand activation.
- [documented] [SMAppService.register()][sm] requires administrator
  approval before daemon bootstrap and reports an already registered
  service. Its LoginItem relaunch rule describes LoginItems.
  [AssociatedBundleIdentifiers][assoc] associates legacy items with the
  app in Login Items settings. [inferred] Neither gives the receiver
  proof of a unique boot job, even if the settings attribution is correct.
- [source-read] [The XPC comparison](../C5B19_CONTROLLED_LAUNCH.md)
  distinguishes message-derived code identity from both exact process
  records P and destination custody. [documented] Endpoint Security (ES)
  [responsible tokens][responsible] may identify the process itself if
  responsibility is absent or the responsible process exited.
  [AUTH_EXEC][auth] concerns permission to execute an image.
  [NOTIFY_EXEC][notify] reports execution. [Sequence numbers][seq]
  help detect dropped messages per client and event type.
- [inferred] Even perfect sender tokens distinguish tasks without
  choosing one. Notification is too late to prevent entry. An ES
  authorization policy would need its own independent intent input,
  protected startup before the first possible exec, complete coverage
  across restarts and proven refusal on gaps. [E1's entitlement
  analysis](../E1_OBSERVATION_FEASIBILITY.md) supplies no enrolled
  observer. [unverified] No such ES enforcement chain established here.

## Proof B against alternate histories

[inferred] Apply the [selection test](../C5B19_GATE4R.md#r2-who-may-authorize-what)
to two genuine tasks T1 then T2. Hold arrival order, distinct audit tokens,
UID, image and allowed parent/responsible measurements fixed. In one
history the original approved launch is T1. In another T1 is a stale
job and T2 is intended. A lock, nonce or first key picks T1 both times.
Even if both jobs are legitimate at different points in maintenance,
the receiver needs an independent intent mapping or proof the second
history is excluded throughout. This thought experiment does **not**
assume an ordinary owner can install a system job.

| Challenge | Documented limit and decision |
| --- | --- |
| Owner directly executes genuine bytes or supplies a user plist | [documented] [UID rules][uid] refuse an unrelated UID change without privilege. [UserName][plist] cannot select the service identity in an agent. [inferred] An accurate effective UID check rejects that peer. A mismatched [parent][apply] can prevent exec. Peer rejection alone comes after entry. |
| Duplicate inside the account, including a second shell or harness | [documented] [LaunchOnlyOnce][plist] limits that job. [inferred] No documented refusal across all starts under this UID with matching ancestry. Non-login provisioning does not establish a sole process. A wrong-parent denial covers only mismatches. |
| Second label or plist using the same protected executable | [documented] [Spawn checks][apply] compare executable properties. [inferred] No documented refusal for a second independently configured system job satisfying the same checks. Same-service [registration errors][sm] do not cover it. |
| Second login or GUI domain, Fast User Switching | [documented] [Session guidance][fus] distinguishes login sessions and the root session. [Domain rules][ctl] distinguish login by audit session. [inferred] Switching does not confer the service UID. No documented refusal tying a system service activation to just one eligible owner session or revoking prior endpoints on switch. |
| Owner bootstrap or kickstart | [documented] [launchctl][ctl] requires root for system modifications, excluding ordinary system bootstrap. It describes kickstart as an immediate run request. [unverified] No documented refusal relied upon here for every owner kickstart or service-specific restriction. [inferred] Even granting both denials, [on-demand activation][startup] requires separate caller controls. |
| Elevated administrator bootstrap, kickstart or replacement | [documented] [launchctl][ctl] describes bootstrap and kickstart with an option to kill a running instance before restart. [inferred] No documented refusal enforcing Capsule's chosen boot generation across authorized operations. This does not imply every command succeeds. |
| Crash, unload, re-registration or relaunch | [documented] [Registration][sm] detects an existing registration. [Job policy][plist] includes KeepAlive and LaunchOnlyOnce. [inferred] No documented refusal preserving one spent attempt across a new registration. Burn the session on loss and refuse replacement peers. |
| Environment, inherited descriptors and transferred rights | [documented] [Job configuration][plist] and [daemon startup][startup] provide job environment and sockets. [inferred] No documented refusal of every unexpected variable, open handle or forwarded endpoint. An owner's shell environment is not assumed to flow into a system job. Require exact initial inputs and closed handoff at every exec. |
| Parent loss, orphaned runner or guest | [documented] Apple's [historical manual][old] describes default cleanup of remaining members of the same process group and an opt-out. [unverified] Exact current guest behavior. [inferred] No documented refusal of orphan survival across all custody paths or proof of exact terminal wait. Fence capacity pending reconciliation. Never signal by recycled PID. |
| sudo elevation, MDM enrollment or policy change | [documented] [System privileges][ctl] and [managed background tasks][mdm] permit distinct administration paths, including protected deployment from macOS 15. [inferred] No documented refusal binding elevated changes to the original attempt. Suspend admission across transitions and require independent re-enrollment evidence. |
| Reboot, recovery, restored or cloned disk | [documented] [Startup][startup] loads system daemon configuration at boot. [inferred] No documented refusal of a stale approved image or replay of local spend after restore. Require independent epoch and spend continuity. Never resume an uncertain attempt. |
| Legacy LaunchAgent, old daemon or reused UID | [documented] [Legacy attribution][assoc] identifies items for display. [inferred] No documented refusal proving previous jobs, keys, open handles and writers retired. Require [legacy/current cross-denials][epochs] and verified retirement even if a legacy agent fails the new UID test. |

## Gate 4R accounting

[source-read] The following rows preserve [R1 and R2](../C5B19_GATE4R.md)
and the [full negative matrix](../C5B19_GATE2_SUCCESSOR.md#qualification-and-removal).
[inferred] Every row remains **BLOCKED** for native reliance. Each cell
identifies the missing evidence or mandatory refusal.

| R1 requirement | R2 step and remaining obligation |
| --- | --- |
| Release and roles | Enroll and initiate only after protected epoch, environment, all six launcher/responsible pairs through exec, exclusive jobs and single authorized login are established. Stop before lookup. |
| Activation and authentication | Establish only the named activation and original anonymous listener. Require both P records at 4, actual sender and intended recipient per delivery, endpoint and nonce custody, continuity through verifier transition. No retry or station request on ambiguity. |
| Independent spend | Spend only after exact owner ceremony and both peers' verification of the station response. Require irreversible independent spend before signing and durable local spend before transfer. Reject uncertain time, clones and replay. |
| Confinement and handoff | Before creation prove store-only worker, eight writers and bookmark at 6, closure and barrier through 9/10. No leaked service rights or fixture store access. Shared UID alone supplies no role isolation. |
| Preparation and custody | Create only after durable preparation and consumed authorization. Publish identity before one gated start. Stop under exact Supervisor custody only, one signal attempt, at most one pending operation, exclusive reap and durable join before release. |
| Runtime and timing | Start within budget or deny. Stop independently of storage. Loader, limits, four weak edges, continuous clock including sleep, signal and same-child wait remain unqualified. |
| Retirement | Verify only after reap, shutdown, finalization and writer closure. Require one readback nonce, eleven distinct ordered read-only descriptors at 8 and the original nine continuous seconds through replacement. |
| Product enrollment and approval | Independently enroll and recover. Preserve registered bytes, Broker review, registration-ID-only execution and atomic one-use consumption with attempt creation. No guest or backend credit. |

[inferred] [R3 exit test](../C5B19_GATE4R.md#r3-four-alternatives-under-the-same-criteria).
**A, OS exclusion** fails because administrator provisioning plus OS exec
checks lack an exhaustive enforcement point from before entry through
retirement across domains and reloads. **B, trusted parent** fails because
launchd's own identity does not select the enrolled job or bind one child
before lookup, key use, witness contact or reservation. **C, Supervisor
admission** is circular in the existing tree. Moving it to boot changes
preflight and spend ordering. **D, capability** still needs an independently
selected recipient, non-transferability and revocation. None may put a
service on the stop path. These option letters are separate from proofs A/B.

[source-read] [R4–R6](../C5B19_GATE4R.md) retain passive timing examples,
prior independent challenge and the parking decision. [inferred] No new
timing evidence, independent validation or reason to rerun the archive.
Reopen feasibility only with one of the first two complete packets, then
revisit sender/receiver evidence, affected Gates 1–2, Gate 3 replay and
ordinary-first qualification.

## Proof A under decision 2

[documented] [Apple TN3137][keys] limits the data protection Keychain to
user contexts. A daemon outside one must use file-based Keychains for
Keychain work. [Access groups][groups] scope visibility under the applicable
macOS conditions. [inferred] A dedicated file-based Keychain would require
separate provisioning, ACL, unlock, rotation and recovery evidence. It
does not inherit the proposed access-group proof. Omitting a login
Keychain supplies no general denial of file-based or delegated writes.

[inferred] **Narrower observation — BLOCKED.** In the [E1 inventory](../E1_OFFLINE_HANDOFF.md#inventory-feasibility-decision),
compare no change with a hypothetical writer in another context creating
then deleting a prohibited item between two clean inventories. Even
perfect service-UID process history leaves the logical item histories
indistinguishable. A dedicated store narrows the target only if every
other relevant route has independently been excluded. Neither layout
provides that exclusion or an independent loss-detecting item history.
[E1](../E1_OBSERVATION_FEASIBILITY.md) forbids Keychain operations and
joining protected groups. No queries, prompts or broader enumeration.

| [source-read] Seven classes under [E1](../E1_OBSERVATION_FEASIBILITY.md) | [inferred] Missing independent evidence from baseline through cleanup and final readback |
| --- | --- |
| Service registration | [Status][status] misses transient registration. Separate any proposed authorized installation from the forbidden E1 effect. |
| Coordinator execution | [ES notifications][notify] require complete identity and subscription boundaries including loss detection. A UID filter can miss another role. |
| Keys | No permitted continuous logical item record across legacy, current and delegated contexts. |
| Roots, owners, stores and installations | For each exact target require separate identity, creation, change and removal history including aliases and restore. Account ownership and disposable sentinel cleanup cannot substitute. |

[inferred] **Prevention — requires a new owner decision.** Under
[decision 2](../CORE_MVP_DECISION_BRIEF.md#owner-choices) first enumerate
all writers and routes, including installer, Coordinator, current and
legacy roles, user clients, brokers, file and system stores, imports,
sync where applicable, migration and restore. Prove initial absence,
mandatory denial before every effect through cleanup, failure on policy
loss and independent review. Neither “own” nor “none” establishes this.
Keep working self-controls and classified cross-denials separately.
Stop on any observation gap.

## Proposed text only if a future contract passes

[inferred] No ADR changes today. The following are conditional proposals.

- Supersede [0029](../adr/0029-select-authenticated-local-ipc-topology.md)
  for system service enrollment, cross-session private XPC, exact roles
  and lifetime. Keep the untrusted daemon outside lifecycle, keys and
  owner content. Require a separate ADR for any helper or new Supervisor duty.
- Revise Proposed [0038](../adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
  and [0045][epochs] before acceptance. Specify administrator provisioning,
  one-shot setup, Supervisor-only disabled genesis, independent release
  pins, service identity, key custody, rollback fencing and retirement.
  Never allow ordinary open to recreate missing trust.
- Retain [0040](../adr/0040-freeze-owner-only-internal-alpha-posture.md)
  one-Mac scope and sandbox requirements. Require a successor for any
  changed alpha privilege or installation posture. Reassess
  [0036](../adr/0036-select-role-separated-source-validator-launchers.md),
  [0041](../adr/0041-freeze-passive-fixed-owned-guest-successor.md) and
  [0044](../adr/0044-select-private-xpc-internal-alpha-cli-adapter.md)
  only where validator ancestry, fixed runner custody or CLI submission
  changes respectively. Do not repurpose validator launchers.
- Keep [0049](../adr/0049-park-c5b19-native-candidate.md) controlling.
  Evidence permits reconsideration. Changing the exclusion rule or
  adopting a different experiment graph requires a reviewed successor
  and renewed [custody review](../adr/0048-separate-c5b19-evidence-custody.md).

[inferred] A successor to the [threat model](../security/THREAT_MODEL.md) would need
explicit treatment of a long-lived system endpoint as a potential
confused deputy across sessions, shared-UID access to state, group drift,
UID reuse, writable parent directories, installer and update compromise,
partial uninstall and headless key recovery. Limit privileges independently
of account naming. Reject ambiguous enrollment and quarantine uncertain
state. [unverified] The outstanding question is which independent authority
can attest or enforce the intended invocation before any effect. Until
that is answered, stop here.

[ctl]: https://man.freebsd.org/cgi/man.cgi?apropos=0&manpath=macOS+27.0&query=launchctl&sektion=1
[plist]: https://man.freebsd.org/cgi/man.cgi?apropos=0&manpath=macOS+26.7&query=launchd.plist&sektion=5
[uid]: https://developer.apple.com/library/archive/documentation/System/Conceptual/ManPages_iPhoneOS/man2/setuid.2.html
[wwdc]: https://developer.apple.com/videos/play/wwdc2023/10266/
[apply]: https://developer.apple.com/documentation/security/applying-launch-environment-and-library-constraints
[facts]: https://developer.apple.com/documentation/security/defining-launch-environment-and-library-constraints
[sm]: https://developer.apple.com/documentation/servicemanagement/smappservice/register%28%29
[assoc]: https://developer.apple.com/documentation/servicemanagement/updating-helper-executables-from-earlier-versions-of-macos
[responsible]: https://developer.apple.com/documentation/endpointsecurity/es_process_t/responsible_audit_token
[auth]: https://developer.apple.com/documentation/endpointsecurity/es_event_type_auth_exec
[notify]: https://developer.apple.com/documentation/endpointsecurity/es_event_type_notify_exec
[seq]: https://developer.apple.com/documentation/endpointsecurity/es_message_t/seq_num
[fus]: https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPMultipleUsers/Concepts/FastUserSwitching.html
[startup]: https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPSystemStartup/Chapters/CreatingLaunchdJobs.html
[old]: https://github.com/apple-oss-distributions/launchd/blob/main/man/launchd.plist.5
[mdm]: https://support.apple.com/guide/deployment/background-task-management-declarative-dep931381403/web
[keys]: https://developer.apple.com/documentation/technotes/tn3137-on-mac-keychains
[groups]: https://developer.apple.com/documentation/security/ksecattraccessgroup
[status]: https://developer.apple.com/documentation/servicemanagement/smappservice/status-swift.enum
[epochs]: ../adr/0045-select-versioned-supervisor-authority-epochs.md
