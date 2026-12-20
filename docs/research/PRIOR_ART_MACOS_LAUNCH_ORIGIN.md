# Who selected this macOS launch?

19 December 2026 · Prior-art track 1 · [Capsule baseline a7b1d30](https://github.com/Shrimpworks/capsule-corp/tree/a7b1d30)

**[inferred] Documentary comparison PASSED. Exclusive origin and live admission BLOCKED.**
None of the reviewed contracts establishes that only the owner-intended invocation
can acquire authority on one Mac under [Gate 4R](../C5B19_GATE4R.md).
The closest construction combines a protected OS activation, a parent that
chooses its own child, and verification on every delivery. The missing step
is proving who can activate that first parent. Keep [ADR-0049](../adr/0049-park-c5b19-native-candidate.md)
in effect. This is a bounded finding about public evidence, not an impossibility result.

## What counts as success?

[documented] The [owner brief](../CORE_MVP_DECISION_BRIEF.md), [deployment study](../DEPLOYMENT_REDESIGN_STUDY.md)
and [threat model](../security/THREAT_MODEL.md) require treating same-user code
and the proposing daemon as potential adversaries. Keep the MVP on one Mac.
The [controlled-launch comparison](../C5B19_CONTROLLED_LAUNCH.md) distinguishes
excluding entry from denying a running copy its first consequential action.

[inferred] Apply the [R2 selection test](../C5B19_GATE4R.md) to two real,
correctly signed tasks T1 and T2. Keep their distinct process tokens, arrival
order, files and observations fixed. In one history the owner intended T1,
in the other T2. If a rule picks T1 both times, one decision is wrong.
Refusing both preserves safety but provides no usable launch. A successful
rule must exclude one history by enforcement or receive a protected input
that changes with intent. Asking the winner to create a nonce adds no such input.

[documented] below denotes a linked published description, including repository
requirements or an advisory. [source-read] identifies a source snapshot, not
a shipped build. [inferred] marks analysis using the linked evidence and
[R1–R3](../C5B19_GATE4R.md). [unverified] marks an unresolved property.
Links to moving branches describe the material reviewed, with symbols for lookup.
Scope was public reading and repository documents only. No platform tests,
signing, installation, credential access or guest activity.

## Apple mechanisms and the direction of each check

| Control and threat | Mechanism | Same-user genuine copy |
| --- | --- | --- |
| Helper substitution or unauthorized installation | [documented] Legacy SMJobBless pairs the app's [SMPrivilegedExecutables](https://developer.apple.com/documentation/bundleresources/information-property-list/smprivilegedexecutables) requirement for the tool with the tool's [SMAuthorizedClients](https://developer.apple.com/documentation/bundleresources/information-property-list/smauthorizedclients) requirements for apps allowed to install it. [SMAppService](https://developer.apple.com/documentation/servicemanagement/smappservice) registers bundled login items, agents and daemons on macOS 13+, subject to approval. | [inferred] Installing the right service and approving its availability leave the identity and authority of each later requester to be checked. A second genuine app meets the same signing predicate. |
| Wrong executable for a registered job | [documented] A [launchd plist spawn constraint](https://developer.apple.com/documentation/security/applying-launch-environment-and-library-constraints) restricts the executable launchd may start for that job. Apple describes its own protected daemon plists in [WWDC23](https://developer.apple.com/videos/play/wwdc2023/10266/). | [inferred] “This job starts only X” does not imply “X starts only from this job.” [unverified] Equivalent third-party protection against another job or domain for the entire epoch. |
| Unexpected launch context or injected library | [documented] [WWDC23](https://developer.apple.com/videos/play/wwdc2023/10266/) dates signed self, parent and responsible launch constraints to 13.3 and plist and library constraints to Sonoma (14). The OS evaluates launch predicates on spawn/exec. Library constraints restrict loaded code. [Facts](https://developer.apple.com/documentation/security/defining-launch-environment-and-library-constraints) include signing identity and launch type. Type 3 signifies Launch Services app launch from 14, types 1 and 2 are reserved. | [inferred] A mismatched shell parent can be denied even for genuine bytes. Launch Services is a route, not proof of a particular human action. “Environment” here does not establish a clean environment-variable set, arguments, inherited descriptors or Mach rights. |
| Wrong instigator behind a valid parent | [documented] In [Apple's XPC example](https://developer.apple.com/videos/play/wwdc2023/10266/), launchd parents the service and the requesting app is responsible. For app → helper → helper, the first helper parents the second while responsibility remains with the app. | [inferred] Check both relationships. A second real app can have the same responsible code identity. Attribution alone does not select the owner-authorized instance or authenticate subsequent messages. |
| Impostor IPC peer or stale PID | [documented] [Apple DTS](https://developer.apple.com/forums/thread/681053) describes C XPC peer signing requirements (12), NSXPCConnection signing requirements (13) and lightweight peer requirements (14.4). Distinguish [launch requirements](https://developer.apple.com/documentation/lightweightcoderequirements/launchcoderequirement) from [received-message matching](https://developer.apple.com/documentation/xpc/xpc_peer_requirement_match_received_message). [Apple's ES example](https://developer.apple.com/videos/play/wwdc2020/10159/) uses audit tokens to identify process instances. | [inferred] Prefer OS-bound evidence for the actual message over looking up a PID later. Even a perfect token needs an independently expected recipient and sender. [unverified] Exact bidirectional token, forwarding and continuity coverage for Capsule's private XPC exchange. |
| Prevent execution by policy | [documented] An entitled Endpoint Security client can subscribe to [ES_EVENT_TYPE_AUTH_EXEC](https://developer.apple.com/documentation/endpointsecurity/es_event_type_auth_exec), evaluate the proposed image and [process metadata](https://developer.apple.com/documentation/endpointsecurity/es_process_t) and answer before execution. [WWDC20](https://developer.apple.com/videos/play/wwdc2020/10159/) describes synchronous authorization, caching, muting and implicit allow for a missed deadline by that client. | [inferred] Useful veto for a disallowed lineage. A per-attempt rule must avoid reused decisions and cover startup, client loss, exclusions and timeouts. The documented timeout behavior defeats reliance on that client alone for continuous denial. Even perfect delivery needs the selector. |
| Unauthorized extension or driver client | [documented] [System Extensions](https://developer.apple.com/documentation/systemextensions/installing-system-extensions-and-drivers) mediate activation of bundled extensions. [DriverKit user-client access](https://developer.apple.com/documentation/bundleresources/entitlements/com.apple.developer.driverkit.userclient-access) names drivers an entitled app may connect to. | [inferred] OS-managed activation narrows who hosts privileged functionality. Another invocation of the entitled app still has its entitlement. [unverified] An owner-specific one-use activation contract for arbitrary Capsule work. |

## VM and container tools

[inferred] Use the [same selection test](../C5B19_GATE4R.md) on the host side of
the [virtualization entitlement](https://developer.apple.com/documentation/bundleresources/entitlements/com.apple.security.virtualization).
A guest isolation boundary can work perfectly after the wrong host invocation
has already won. Supported launch interfaces below do not establish that
arbitrary callers can use them without additional consent.

| Project and protected boundary | Evidence | Genuine-copy result |
| --- | --- | --- |
| Apple Containerization and container, workload isolation and service separation | [documented] [Containerization](https://github.com/apple/containerization/blob/main/README.md) uses a lightweight VM and guest vminitd with gRPC over vsock. The [container CLI](https://github.com/apple/container/blob/main/docs/technical-overview.md) starts a launch agent, container-apiserver, with XPC helpers and a runtime per container. Its docs explicitly exclude App Sandbox clients because services do not apply client sandbox restrictions. | [inferred] The guest channel identifies where work goes. The agent topology does not demonstrate exclusive selection among CLI invocations. |
| Tart, concurrent VM use | [source-read] [Run.swift](https://github.com/openai/tart/blob/main/Sources/tart/Commands/Run.swift#L511-L514) takes a VM directory lock and reports VMAlreadyRunning on failed trylock. See [tart run](https://tart.run/quick-start/). | [inferred] A second contender can lose while the wrong first contender holds the lock. |
| UTM, unintended remote activation | [documented] [UTM remote control](https://docs.getutm.app/advanced/remote-control/) records removal of URL automation in 4.5.1 because web content could start a VM without user knowledge. Shortcuts, AppleScript and utmctl remain documented Mac routes. | [inferred] Closing a web trigger reduces exposure. [unverified] Exclusive local caller selection across those routes and their permissions. |
| Lima and Colima, instance and runtime separation | [documented] Lima supports [VZ](https://lima-vm.io/docs/config/vmtype/vz/) and documents [per-instance hostagent PID and REST socket](https://lima-vm.io/docs/dev/internals/). [Colima](https://github.com/abiosoft/colima/blob/main/README.md) builds on Lima and supports CLI start with VZ. | [inferred] Selecting an instance or socket does not select a particular limactl or Colima process. [unverified] An independent origin gate in either path. |
| OrbStack, local engine administration | [documented] [Headless use](https://docs.orbstack.dev/headless) supports starting with orb and controlling the Docker engine from the CLI. | [unverified] Internal peer checks and duplicate-session handling. [inferred] The published interface supplies no proof of exclusive activation. |
| Docker Desktop, limiting host privilege | [documented] [Mac permissions](https://docs.docker.com/desktop/setup/install/mac-permission-requirements/) describes the legacy helper through 4.88. launchd starts com.docker.vmnetd for limited work including privileged ports and policy caching. The backend uses a Unix socket. From 4.97 Docker documents direct privileged-port binding. | [inferred] Reducing privileged operations limits impact. The socket name alone cannot select a backend invocation. [unverified] Exact peer checks, intermediate versions and any VM launch interlock. |
| Anka, VM library separation | [documented] Veertu documents [separate root and non-root libraries](https://docs.veertu.com/anka/anka-virtualization-cli/getting-started/creating-vms/) and [anka start](https://docs.veertu.com/anka/anka-virtualization-cli/command-line-reference/). | [inferred] Two invocations within one user context do not cross that account boundary. [unverified] A further per-launch selector. |

## Endpoint products and sandbox brokers

| Project and threat | Evidence | Genuine-copy result |
| --- | --- | --- |
| Microsoft Defender for Endpoint, malicious activity | [documented] [Microsoft](https://learn.microsoft.com/en-us/defender-endpoint/mac-support-sys-ext) identifies com.microsoft.wdav.epsext and a network extension, and warns that unavailable extensions can impair protection. | [unverified] Exact authorization subscriptions, parent rules and behavior on duplicate genuine launches. [inferred] Extension presence cannot certify a particular activation. |
| Google / North Pole Security Santa, unauthorized binaries | [documented] [Santa rules](https://northpole.dev/features/binary-authorization/) include hashes, signing IDs and CEL. Workshop customers with Santa 2026.2+ can examine ancestors from immediate parent to launchd, including path and signing ID. [Limitations](https://github.com/northpolesec/santa/blob/main/docs/docs/limitations.md) distinguish binary execution from scripts. | [inferred] A rule can separate a shell from an approved parent. Identical allowed ancestry under another job needs a different discriminator. Do not assume every deployment has ancestry data. |
| Little Snitch, unwanted network egress | [documented] [Rules](https://help.obdev.at/littlesnitch7/concepts-rules) match a process, usually by signature-derived Code ID, and destination to allow or deny connections. | [inferred] Same code can match the same network rule. The decision concerns a connection, too late to establish exclusive exec. |
| Chromium, compromised child and misdirected IPC | [documented] [Mac sandbox](https://chromium.googlesource.com/chromium/src/%2B/HEAD/sandbox/mac/README.md) describes compiled Seatbelt policy passed to the child. [source-read] [Chromium 124 rendezvous header](https://chromium.googlesource.com/chromium/src.git/%2B/refs/tags/124.0.6341.1/base/mac/mach_port_rendezvous.h#35) describes parent registration of rights for a direct child, then bootstrap lookup and Mach exchange. | [inferred] Preselecting the child improves on first caller wins. A second genuine browser can be a parent too. [unverified] Non-transferability and Capsule's pre-lookup requirement. |
| Firefox, child confinement | [source-read] Mozilla's [GeckoChildProcessHost](https://github.com/mozilla/gecko-dev/blob/master/ipc/glue/GeckoChildProcessHost.cpp) manages child launch and Mac Mach connection state. [StartMacSandbox](https://github.com/mozilla/gecko-dev/blob/master/security/sandbox/mac/Sandbox.mm#L266) applies a parameterized profile via sandbox_init_with_parameters. | [inferred] Restricting what a child can do does not establish who intended the browser launch. [unverified] Current shipping handshake and duplicate-parent refusal. |

## Failure evidence and its limits

- [documented] [CVE-2026-24065](https://github.com/advisories/GHSA-hmpm-h2c9-p557)
  describes a PID-based XPC signing check race in Waves Central 13.0.9–16.5.5.
  [inferred] Checking a later process at the same PID can authenticate the wrong principal.
- [documented] [CVE-2024-7457](https://github.com/advisories/GHSA-xgc5-8vg7-68x3)
  describes a Stash helper using its privileged context to obtain rights instead
  of validating the client's authorization. [inferred] A valid helper can still
  authorize the wrong request.
- [inferred] Neither failure is necessary for the [two-task counterexample](../C5B19_GATE4R.md).
  Fixing both still permits identical signing predicates. [unverified] Beyond
  the linked cases and UTM's documented removal, project-specific bypasses or
  CVEs affecting this precise property were not established here. No clean
  vulnerability history or exploitable product is inferred.

## What would change the decision on one Mac?

[inferred] Prefer [R3 option A](../C5B19_GATE4R.md) if Apple documents an
enforcement point for a closed set of jobs. Otherwise the closest pattern is
option B, an independently enrolled, exclusively activated parent with a
Chromium-like child assignment. A capability can supplement either only after
selection. Require the following evidence before reconsidering native work.

| Challenge | Required refusal or binding [inferred from R1–R3](../C5B19_GATE4R.md) |
| --- | --- |
| Direct exec, unexpected shell, same bytes elsewhere | [inferred] Name the OS check, administrator and protected release. Deny before entry for option A. Cover exec transitions and all six launcher/responsible pairs. |
| Second launchd job, login or bootstrap domain | [inferred] Show an enforced job and session set from enrollment through retirement, including user registration and overrides. A snapshot or LaunchOnlyOnce for one job leaves other jobs unresolved. |
| Crash, reload, re-registration or competing parent | [inferred] Prove stale epochs and replacements cannot reacquire the original opportunity. Loss closes the attempt. Apply the same exclusion test to option B's parent, with no recursion to another unproved launcher. |
| Attacker-controlled environment, descriptors, forwarded rights | [inferred] Bind the exact child to independent owner intent before lookup, key use, witness contact or reservation. Establish fixed inputs and inherited rights, refuse transfer and replay, and authenticate both directions on every delivery. |
| Wrong arrival order or failed observer | [inferred] Swap intent with order fixed. Show why the wrong task cannot consume or trigger anything even during gaps. Unknown selection denies admission. |

[documented] Preserve [authenticated IPC](../adr/0029-select-authenticated-local-ipc-topology.md),
[separate validator launchers](../adr/0036-select-role-separated-source-validator-launchers.md),
[owner-only scope](../adr/0040-freeze-owner-only-internal-alpha-posture.md),
[passive guest binding](../adr/0041-freeze-passive-fixed-owned-guest-successor.md)
and [private XPC](../adr/0044-select-private-xpc-internal-alpha-cli-adapter.md).
[Coordinator bootstrap](../adr/0038-select-one-shot-coordinator-supervisor-bootstrap.md)
and [authority epochs](../adr/0045-select-versioned-supervisor-authority-epochs.md)
remain proposed. [R1–R2](../C5B19_GATE4R.md) still require independent spend,
original peers, Supervisor-only creation and custody, evidence integrity and
storage-independent stop. [inferred] Give a parent no approval, lifecycle or
stop-path role. No new helper, ES deployment or transport change is justified.

[documented] Proof A remains independently **BLOCKED** under [E1](../E1_OBSERVATION_FEASIBILITY.md).
A prohibited key could appear and disappear between two clean inventories.
Keychain queries and observer membership in protected groups are excluded.
[inferred] Even exclusive exec would not supply a complete logical key history.
Keep both proofs separate from the [deployment decision](../DEPLOYMENT_REDESIGN_STUDY.md)
and require new evidence for each.
