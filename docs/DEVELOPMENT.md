# Development

Start with the [active product slice](CURRENT_WORK_PLAN.md#m11-product-delivery).
After installing dependencies, run `pnpm rehearse` for the existing offline
baseline. Open the printed file only after success. The recorded walkthrough
is separate from the integration checks. Neither requires identity setup,
a signing key or a guest.

For a sequenced fresh-machine walkthrough (including Apple identity/credential setup and a
machine-loss recovery drill), see
[Development machine setup and recovery](DEV_MACHINE_SETUP_AND_RECOVERY.md). This page remains the
canonical reference for exact toolchain pins and common commands.

## Inspect the native public draft

Use Swift 6 on macOS (provisional deployment target 14, developed with
Xcode 26.6). The Swift package has no external dependencies. From the
repository root, build and test, then open the viewer with the last command.

```sh
cd native
swift build
swift test
swift run CapsuleApp
```

Focus the viewer window. Choose **Hello** in Tasks or press **⌘O**. Check the **Unregistered draft**
label, escaped `main.mjs` (50 bytes including the final LF), source SHA-256,
19-byte canonical input commitment, inline JSON slots, requested profile,
5,000 ms wall time and 65,536-byte output cap. Press **Escape** or choose
**Dismiss** to clear the detail. The viewer has no registration, approval,
signing or execution route. It needs no installation, key, service or guest.

The viewer opens only the embedded [Hello](../examples/jobs/hello.proposal.json).
The shared Swift API `projectDraft(_ bytes: Data) -> DraftResult` accepts
exact proposal bytes and returns a draft or classified refusal. It uses
CryptoKit SHA-256 and ADR-0043 byte escaping. The preview ceiling is
10,000 ms with a 5,000 ms default. Source and canonical input each allow
262,144 bytes. Limits are never clamped.

Run `swift test --filter typeScriptParity` from `native/` for all 22
TypeScript known answers. The full suite also checks the case inventory and
the embedded Hello bytes. Tests read the repository corpus directly at
`schemas/conformance/draft-projection-v0/cases.json`.

### Review a local draft (Design A)

1. From Hello, choose **Create local draft**. Check **This session** for
   **Hello #1 · Open**. The detail shows a fixed local expiry time 15 minutes
   after creation, the source digest prefix, input, exact limits and **None.
   Never registered or run.**
2. Tab through the controls with Keyboard Navigation enabled. Check VoiceOver
   reads the draft number, state, rows and action names. Return must leave
   both actions untouched. Escape closes the detail without ending the review.
3. Reopen #1 and cancel it. Create #2 from Hello and decline it. Check both
   actions are disabled on either ended draft. Leave #3 open until expiry
   and check **Expired**. Quit and reopen to check the session is empty.
4. Check that the window fits its contents, focus rings follow Tab order and
   the single availability line is read aloud. Explain what Hello requests
   and why a local draft cannot authorize a run.

### M11 owner click-check

**PASSED for local unregistered drafts only.** On December 16, 2026,
around 6:30–6:45 PM EST, the owner tested a local unsigned `.app` on
macOS 26 built from `main` at `52c2c3b` plus #450 at `f62316d`. On plain
`52c2c3b` the owner saw an empty sidebar. #450 was squash-merged into
`main` at `c24f321`, whose tree matches `f62316d`. M11 acceptance applies
to `c24f321` plus #447. The owner observed the following on the unsigned build.

- **Sidebar — PASSED.** Public examples → Hello appeared at launch. The
  toolbar button and View → Hide/Show Sidebar (Ctrl-Cmd-S) worked. The
  menu title tracked visibility. Window width stayed steady and the
  toolbar did not flash. Dragging the divider closed and open worked,
  though the owner found it less smooth.
- **Create — PASSED.** The owner chose to keep **Create local draft**.
  It produced **Hello #1 · Open** and **Unregistered draft · Open · expires
  &lt;fixed local time&gt;**. Source showed `main.mjs · 50 bytes · SHA-256 af51632fb076`,
  Input showed `inline JSON · 19 bytes` and Limits showed
  `5000 ms wall time · 65536 bytes output`. Result read “None. Never
  registered or run.” The availability line read “Approval and running
  are not available yet.”
- **Review and expiry — PASSED.** Cancel changed the state to Cancelled.
  Decline changed it to Declined without a prompt. An open draft changed
  to Expired at its displayed time. Both actions were disabled in each
  ended state. The owner did not precisely time the 15-minute interval.
- **Relaunch — PASSED.** After quitting and reopening, history was empty.
  Only Public examples → Hello remained.

The owner explained, “Approving authorizes running Hello with those inputs/limits; the draft can't run since it's never registered.”

**[unverified] on a real Mac** — The owner did not perform the keyboard-only
path (Tab order, focus rings, Return leaving Cancel and Decline untouched,
Escape) or check VoiceOver reading order. Automated tests cover model
behaviour and source bindings. Use `swift test --filter reviewTextAndActions`
in `native/` for text and injected-clock checks.

**Nonblocking follow-ups.** Investigate divider smoothness and compare
the macOS 26 left-edge sidebar sliver with system apps before assigning a
cause. The owner approved three post-M11 UI changes.

1. Replace “expires &lt;time&gt;” with “expired &lt;time&gt;” where applicable or
   omit it on closed drafts.
2. Show Hello as a plain list row instead of a pill button.
3. Give the detail a bold title and align content to the top leading edge.

## Validate and preview a local draft

From the repository root on macOS, run these commands to inspect the same
Hello bytes as the viewer.

```sh
swift build --package-path native --product capsule
native/.build/debug/capsule draft validate examples/jobs/hello.proposal.json
native/.build/debug/capsule draft preview < examples/jobs/hello.proposal.json
native/.build/debug/capsule draft preview --json examples/jobs/hello.proposal.json
```

Both commands take exact proposal bytes from stdin when the file is omitted.
Supply at most one regular file, with no symlinks anywhere in its path.
Use `./` for names beginning with a dash. The raw proposal cap is 2,097,152
bytes. The separate 262,144-byte source and canonical input caps still apply.

`validate` reports the local status or refusal. `preview` adds escaped source,
commitments, requested capabilities and limits for a draft. With `--json`
either command writes the complete shared `DraftResult` as sorted UTF-8 JSON
without a trailing newline. The file path stays local to the reader.

Exit 0 means **Unregistered draft**. Exit 1 indicates a classified refusal.
Exit 2 indicates a usage or I/O error with a diagnostic on stderr. A local
draft has no registration ID. Authenticated submission remains unavailable
pending the ADR-0044 adapter. Neither command approves, signs or runs code.

Run `swift test --package-path native --filter CapsuleCLITests` to compare
both commands in process and as a built executable with the TypeScript corpus.

## Prepare and hand off a local draft

Call `prepareDraft({ source, input, wallTimeMs, outputMaxBytes })` from
`@capsule-corp/sdk` with source text and plain JSON data. Omit `wallTimeMs`
for the profile default. The SDK returns `{ bytes, projection }` without
contacting the daemon or saving anything. The projection can be a refusal.
If the owner saves a proposal, use those exact bytes.

Build the unsigned dev bundle with `pnpm native:app`. Set `app` to the
printed absolute path ending in `.app` and use its companion CLI.

```sh
"$app/Contents/MacOS/capsule" draft open examples/jobs/hello.proposal.json
```

`open` requires one regular file and accepts no options. It starts a fresh
companion viewer and pipes the same bounded bytes for independent projection,
including refused proposals. A read failure or oversized file starts nothing.
Exit codes describe CLI validation and handoff, without viewer acknowledgement.
Use only a trusted local build and keep both executables together.

The viewer holds the result in memory until quit. It has no owner-draft screen
yet. The existing Hello example stays separate. Use `draft preview` for
inspection. No draft is registered, approved, signed or executed.

## M11.4 delivery checks

Verified with Apple Swift 6.3.3, Xcode 26.6 (17F113) and macOS 26.6.2
on arm64. From the repository root, run the automated checks first.

```sh
swift build --package-path native
HOME="$(mktemp -d)" swift test --package-path native
HOME="$(mktemp -d)" swift test --package-path native --filter cliParity
native/.build/debug/capsule draft validate --json < examples/jobs/hello.proposal.json
native/.build/debug/capsule draft preview --json < examples/jobs/hello.proposal.json
```

`cliParity` checks the complete core result and both executable JSON
responses against all 22 v0 answers. It injects the same bytes into the
app model, checks full preview commitments and verifies the shorter
review strings. Refusals must preserve classification and code and cannot
create a review. Only Hello is available through the viewer.

For independent review, inspect the CLI usage and rejected commands,
the source guards in `BoundaryTests.swift` and the SwiftUI bindings in
`CapsuleApp.swift` and `ReviewDetail.swift`. Static checks cover named
APIs and bindings only. For the owner check, run
`swift run --package-path native CapsuleApp` and follow the
[Hello preview](#inspect-the-native-public-draft) and
[Design A steps](#review-a-local-draft-design-a) above.

## Prerequisites

- Go at the version `go.mod` declares (1.26.12 at time of writing). Read the pin from `go.mod`
  rather than this list: the `go` directive is the single source of truth, and `go` selects at least that
  version automatically unless `GOTOOLCHAIN=local` is set. For exact reproduction use
  `GOTOOLCHAIN=go1.26.12`; a newer host default otherwise remains selected
- `golangci-lint` v2.12.2, matching the pin in `.github/workflows/ci.yml`, for `make check`
- Node.js 22.22.1, as declared by `.node-version`
- pnpm 10.28.2, as declared by `package.json`
- Bun 1.3.14 for runtime-profile experiments; it is not an admitted workload profile

The runtime version used to execute guest jobs is independent of the Node.js version used for
repository tooling.

Toolchain pins are part of the repository contract. Update their declarations, CI configuration,
and documentation together. A `go` directive bump in particular must also update `README.md`'s
prerequisite list and `AGENTS.md`'s toolchain line, which is how those two previously drifted two
minor versions behind `go.mod`.

## Setup

```bash
corepack enable
pnpm install --frozen-lockfile
```

## Common commands

```bash
make fmt
make check
make test
make build
make ci
```

`make ci` runs dependency audit, site/schema/ADR validation, type and formatting checks,
changed-file exported JSDoc, Go format/vet/security/vulnerability checks, tests and builds.
Install dependencies with the frozen lockfile first. The aggregate emits TypeScript once and
uses `pnpm test:built` afterward; standalone `pnpm check` and `pnpm test` prepare their own
build output. Run `make fmt` separately when formatting changes are needed.

The default comparison base is `origin/main`. Fetch it before a branch check, or supply the
exact PR base to reproduce its scope:

```bash
git fetch origin main
make ci CI_BASE=<base-commit>
pnpm verify:jsdoc --changed-since <base-commit> --include-worktree
```

Changed-file JSDoc checks whole TypeScript source files under `packages/`, including local
staged, unstaged and untracked files; tests, declarations and deletions are excluded. Local
Go documentation lint checks changed lines relative to the merge base, including tracked
working-tree edits. Stage new Go files before running it: untracked Go files cause an explicit
failure. Invalid bases fail instead of silently skipping documentation checks.

`golangci-lint` must be version 2.12.2. Security and correctness checks always cover all Go code;
only revive documentation findings use the change scope, matching CI's issue #217 policy.
The wrapper isolates linter caches by canonical checkout path: by default it uses Git's
per-checkout metadata directory; `GOLANGCI_LINT_CACHE` selects a parent directory with a
checkout-specific child. This prevents cached absolute finding paths from another worktree
from being dropped by changed-line filtering. It does not clear your shared linter cache.
Use `make lint-go-full` and `pnpm verify:jsdoc` for full documentation audits. These still expose
the existing backlog; passing the changed-code gates does not close #217.

GitHub-only dependency review, CodeQL, immutable-archive retrieval and nightly scheduling
remain separate. Local full Go tests cover more than the normal hosted `-short` job. To match
hosted documentation results, compare the same tree and event base; local dirty-tree checks
are an additional safeguard. See the [CI parity evidence](CI_PARITY_2026_10_15.md) and the
historical [recovery baseline](PROJECT_RECOVERY_2026_10_15.md).

## Local AI context

Create or refresh the ignored local AI Central links:

```bash
pnpm codex:links
```

The command expects `../ai-central/templates` by default. Set `AI_CENTRAL_HOME` to the AI Central
repository or its `templates` directory when it lives elsewhere. Use
`pnpm codex:links -- --dry-run` to preview changes.

Repository-specific `AGENTS.md` and steering remain tracked. Shared steering and the curated
AI Central bundles selected by `.codex/ai-central-skills.json` remain local and ignored by Git.
The selection and provenance checks are documented in [AI Central integration](../.codex/AI_CENTRAL.md).

## Packages

- `@capsule-corp/protocol` contains TypeScript views of the current canonical, pre-freeze JSON
  scaffold plus passive Phase 2A candidate views that no product endpoint consumes.
- `@capsule-corp/sdk` is a thin client for the trusted daemon.
- `@capsule-corp/mcp-server` will translate MCP tool calls into SDK requests.

Current JSON Schemas remain canonical for current tests, but they are not the intended v0 object
model. Do not extend the mixed `Job` capability union. The replacement must update schemas,
TypeScript/Go/Swift views, examples, SDK behavior, and shared fixtures together after the blocking
spikes. Phase 2A candidate schemas and Go/TypeScript decoded views now establish the first narrow
shape without activating it; see [Phase 2A contract foundation](PHASE_2A_CONTRACT_FOUNDATION.md)
and [Schema status](../schemas/README.md).

## Feasibility spike workflow

Blocking macOS, backend, cryptographic, content-handle, privilege, and update prototypes may be
one-off and are not required to resemble final product structure.

If spike code or one-time evidence is retained:

- place it in the separate
  [`Shrimpworks/capsule-experiments`](https://github.com/Shrimpworks/capsule-experiments)
  archive with a development-only README;
- state its hypothesis, exact environment, privileges/entitlements, and pass/fail criteria;
- include reproducible positive, negative, misuse, and failure-injection commands;
- prevent Capsule product packages from importing it;
- retain the canonical decision and exact commit-pinned evidence link in this repository;
- keep production conformance fixtures in `schemas/` or the owning product package;
- name the condition under which the prototype is removed or replaced.

A successful spike can conclude that a backend/control is unsuitable. See
[Feasibility Spikes](FEASIBILITY_SPIKES.md).

## Local daemon

The scaffolded daemon exposes only informational endpoints:

```bash
go run ./cmd/capsuled
curl http://127.0.0.1:7777/healthz
curl http://127.0.0.1:7777/v1/version
curl http://127.0.0.1:7777/v1/runtimes
```

It does not execute guest code yet.

## Backend development

Ordinary Go and TypeScript development does not require Linux. The planned backend workflow is:

- Native unit and contract tests on macOS and CI
- Registered-plan and recovery tests against a fake backend before hostile guest execution
- Disposable direct Apple Containerization development runs on exact supported Apple silicon/macOS
  versions
- Native libkrun/Hypervisor.framework development runs only after an exact pinned, signed,
  App-Sandboxed Apple-silicon profile closes its P0 readiness blockers
- OCI plus gVisor tests on Linux CI or a dedicated Linux worker

Apple Containerization may create a lightweight Linux VM for a development job, but Gate C failed
it as a production authority because a restarted Supervisor cannot durably identify or enumerate
the exact VM/helper through supported public APIs. Controller loss therefore remains unresolved;
the backend cannot produce ordinary success or release artifacts after ambiguity. No development
backend may execute an untrusted workload runtime directly on the host. The libkrun/HVF follow-up
is the lead native candidate under evaluation after conditionally passing its first isolation and
lifecycle corpus,
but its follow-up tracks found unresolved immutable block custody and a guest-visible `NullFs`
device.
The P0 reconciliation rejected stock and governed Bun for the first runtime, selected governed
`deno_core` as the engineering candidate without admitting it, narrows custody to the runtime root
for the first slice, and proposes bounded console ports for source/input and typed
inline JSON completion. Safe filesystem-image output parsing remains required before file artifacts,
while complete release-byte admission and composed validation remain open. The retained spike
runners are not a product development backend. Until one exact candidate profile passes the
complete documented corpus, receipts and UI must label every executable backend posture
`development`. See [Gate C P0 reconciliation](GATE_C_P0_RECONCILIATION.md).

## Security-sensitive changes

Before changing identity, signatures, approval, capability resolution, path handling, process
spawning, output collection, profile resolution, persistence, recovery, trusted IPC, updater/trust,
or backend configuration:

1. State the security property being preserved.
2. Add positive and negative tests.
3. Add an attack-corpus case where appropriate.
4. Update the threat model or an ADR if the trust boundary changes.

## Practice an approval decision offline

Run `pnpm review:offline` and open `dist/offline-review.html` directly.
Compare the two public proposals and select **Start review**. Practice
approval, decline, cancellation or expiry. Escape, losing focus and
switching proposals cancel a pending review. Reload for a new simulation.
The page never signs, sends, saves or runs a proposal. See the
[offline review contract](OFFLINE_APPROVAL_EXPERIENCE.md).

## Check the proposed simulation boundary

Run `pnpm simulation:boundary` for the [M9 offline tests](MILESTONE_9_PREPARATION.md).
Expect separation, recovery and admission cases. The tests use a fixed
unsigned decision and synthetic trust inputs. They never install software,
sign a decision or run the submitted source. A plain Go test without the
offline custody option skips these cases.

## Verify one registration through completion

Run `pnpm integration` to build the protocol and run the test-only
[Milestone 8 workflow](MILESTONE_8_INTEGRATION.md). Expect two identical
agent summaries and one simulated start per history. The fixed public
owner result is checked in memory. No proposal or command-line execution
parameters are accepted. The earlier HTML walkthrough below is separate.

For the repeated race check, first build the protocol with the command
above, then run this from the repository root with the pinned Go toolchain.

```sh
go test -race -count=3 -run '^(TestWorkflow.*|TestSingleAttempt)$' ./internal/execution/registrationstate -args -offline-custody
```

## Follow a simulated attempt offline

Run `pnpm walkthrough` and open `dist/offline-attempt.html` directly.
Choose **Start review** and **Simulate approval** on each proposal.
Compare the [recorded recovery and refusal](OFFLINE_ATTEMPT.md).
All checks run at build time with public fixtures and a no-guest backend.
Select **Inspect outcome**. For proposal 01, compare **Original record**
with **Damaged copy**. See [offline results](OFFLINE_RESULTS.md).

## Preview two proposals offline

Run `pnpm preview` after installation. The test builds the TypeScript planner
and sends two fixed public proposals through simulated submission, atomic
registration and separate Broker fetch. Look for two **SIMULATED REVIEW ONLY**
sections with distinct plan and input digests, escaped source and the same
resolved limits for each.
The second source includes a less-than sign displayed as `\x3c`. The tests
also show refusals, restoration and a lost response followed by a fresh retry.

This command accepts no user proposal. The Go test starts a fixed Node
helper over an internal pipe. No submitted JavaScript runs. There is no
installed peer, trusted UI, signature, approval, attempt or receipt.
See [Milestone 1](OFFLINE_BROKER_PREVIEW.md) for the evidence boundary.

## Simulate one proposal without a guest

Run `pnpm simulate` after installation. This test builds the protocol package,
decodes the repository's fixed proposal with a 50-byte `main.mjs` and sends its exact
plan and source to a Go test. Only the public known answer is accepted.
The passive authority store retains source and plan for Broker projection.
The separate durable test store registers the same readback and checks the
registration ID, sequence and digest against that projection.

The test refuses the public approval on another registration, verifies it
on the original, simulates lost responses, reopens the store and checks that
replay converges on one attempt. FakeBackend recovery checks each effect was
applied once. The cleanup diagnostic reports simulated cleanup only. No proposal
JavaScript runs, no live signing or installed IPC occurs, and the simulation issues no
job result, receipt or execution authority.
