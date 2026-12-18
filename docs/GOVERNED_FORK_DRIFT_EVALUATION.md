# Governed fork drift evaluation

16 December 2026 · Capsule base `644340b8142b5f3774913f569ca01c8deb09a4da`

**Research PASSED** for source comparison and mechanical replay. **Fork updates BLOCKED**
(deferred by owner). Runtime and backend admission remain **BLOCKED**. This assessment
changes no pins, protections, execution authority or release claims.

## Decision requested

**Owner decision (2026-12-17)** — Defer all governed fork updates until runtime or guest
work reopens or a reachable advisory is found.

Keep two runtime forks. Evaluate Deno 2.9.9 with its locked external v8 158.0.0 as a control,
then prefer a separately reviewed 158.1.0 lock update if the binding fixes and engine advisory
review hold up. Stage libkrun 1.19.8 separately so a backend regression is distinguishable
from a runtime regression. Keep the existing accepted lines frozen meanwhile.

**Observed** means local Git objects, manifests, diffs or public GitHub readback.
**Replay** means text integration only. **Assessment** and estimates below are engineering
judgments. No fork code ran, no submodule was initialized, and no build, signing, guest,
release or fork write was attempted. Sources are public GitHub and this checkout only.

## Observed identities and net changes

The three cloned default heads and trees match the [accepted ledger](REPOSITORY_SETUP.md#accepted-governed-fork-readback).
The upstream tags peel to the following anchors. Queue sizes include merge commits and count
files by endpoint diff. Protection settings are historical ledger evidence here.

| Fork | Anchor | Accepted default under capsule/ | Queue |
| --- | --- | --- | --- |
| Deno | v2.9.4 `14eea3160ae5834476aa3b9d317b8d41d991b982` | accepted-v2.9.4-r3 `3fa21d1ae7705ab4bcb4bc98955f25301b20122a` | 14 / 31 |
| rusty_v8 | v150.2.0 `d305e6afa7736f6e298c30ae6646f7709ee9382b` | accepted-v150.2.0-r5 `d09221062280ae1675fe26c53c3f43871aae2055` | 27 / 44 |
| libkrun | v1.19.4 `728df8125077d0db44265f6e997c72b81b65c015` | upstream-v1.19.4-r3 `7432eda5a49220976b0167005aa43ee622f9d632` | 19 / 43 |

| Upstream candidate | Commit | Files | Added / removed lines |
| --- | --- | ---: | ---: |
| [Deno v2.9.9](https://github.com/denoland/deno/tree/2dd4b99cebf52880ce1a8549fb4bdb2b5850335f) | `2dd4b99cebf52880ce1a8549fb4bdb2b5850335f` | 1,065 | 54,649 / 31,092 |
| [rusty_v8 v150.4.0](https://github.com/denoland/rusty_v8/tree/5c15a6995c9bb4bacd3e341b59fff32c909c80bf) | `5c15a6995c9bb4bacd3e341b59fff32c909c80bf` | 7 | 690 / 105 |
| [rusty_v8 v158.0.0](https://github.com/denoland/rusty_v8/tree/548adfd54db42c670e0f3fd42211c3af109c0a73) | `548adfd54db42c670e0f3fd42211c3af109c0a73` | 77 | 14,226 / 3,745 |
| [rusty_v8 v158.1.0](https://github.com/denoland/rusty_v8/tree/f7258fb721d8c52a96ea366a94f67c17c846fbfe) | `f7258fb721d8c52a96ea366a94f67c17c846fbfe` | 80 | 17,703 / 6,211 |
| [libkrun v1.19.8](https://github.com/libkrun/libkrun/tree/c4d283c233bc0ae1993c289ec2a1b4da2242f1f8) | `c4d283c233bc0ae1993c289ec2a1b4da2242f1f8` | 76 | 4,587 / 457 |

### Deno and engine selection

[2.9.9](https://github.com/denoland/deno/releases/tag/v2.9.9), published December 9, was also
the latest 2.9.x tag found. The merge base is `356c132ed60e679b34535a287a493193aa8bb6a4`.
Left/right counts of 129/437 fall to **3/311** with Git patch equivalence. Neither measures
shipped drift. Comparing the two trees directly gives **370 additions, 682 modifications,
10 deletions and 3 renames**. Tests account for 531 paths, ext 237, libs 159 (52 core),
CLI 86 and the rest 52. Core alone changes +6,736/-3,325 lines.

[August 4, #36194](https://github.com/denoland/deno/commit/fa9ba06e33692fc69543026e341ce8ef0372ad4f)
added an experimental QuickJS choice for compiled/desktop runtimes. The in-tree
[facade](https://github.com/denoland/deno/tree/2dd4b99cebf52880ce1a8549fb4bdb2b5850335f/libs/deno_v8)
re-exports external bindings and normalizes callback and microtask types. V8 is the default.
Exactly one backend is required. QuickJS uses v8x 149.4.0-rc.4. Workspace dependencies
disable defaults, so audit the resolved feature graph through core and serde_v8, explicitly
select V8, refuse v8x and pin native archive provenance. The [December 3 roll](https://github.com/denoland/deno/commit/83291dd2edbffba42e501b5b9f7573d09e144ad9)
moved the binding requirement to 158.0.0. Cargo.lock resolves exactly that version.

| Tag | Commit | core / facade / locked v8 | Selected security-relevant changes from [release notes](https://github.com/denoland/deno/blob/2dd4b99cebf52880ce1a8549fb4bdb2b5850335f/Releases.md) |
| --- | --- | --- | --- |
| 2.9.4 | anchor above | 0.409.0 / direct / 150.2.0 | comparison point |
| 2.9.5 | `17fadf33a8df3af9488b9f42efd1f2290d6dc7a3` | 0.410.0 / 0.2.0 / 150.4.0 | origin-sensitive redirect headers #36360/36361, internal import maps #36303, metadata escaping #36198 |
| 2.9.6 | `e518fbd66dda5debcbdefc0beb0b3756b37b64fa` | 0.411.0 / 0.3.0 / 150.4.0 | proxy checks #36217, resolved-IP import denial #36486, create/write #36497, inspector #36465, buffer bounds #36432 |
| 2.9.7 | `0c071246a412575e07423263404a5d13e7ed6aa2` | 0.412.0 / 0.4.0 / 150.4.0 | Unix socket matching #36553/36785, SQLite symlinks #36357, multicast #36529, cache content hashing #36743 |
| 2.9.8 | `fe7ed012d92c642fd8e5607ac5a45d517538b5c5` | 0.413.0 / 0.5.0 / 150.4.0 | compiled dynamic import reads #36925, N-API bounds #36962, op context lifetime #37026 |
| 2.9.9 | candidate above | 0.414.0 / 0.6.0 / 158.0.0 | stripped ops #37270, source maps #37274, fd permissions #37243/37271, N-API overflow #36991 |

Prioritize [fast-op re-exposure](https://github.com/denoland/deno/commit/3dc08024db0d912dfc28f6985c1e5cd2fb1a64bd)
and [isolate disposal](https://github.com/denoland/deno/commit/cf09f6de7ba8b2bc1d1511bd11156f25001fe934).
The physical registry still needs its own gate. CLI, loader, npm, Node and network fixes
have lower expected reach in the closed child. Verify absence on the final link.
[Zero-copy snapshot loading](https://github.com/denoland/deno/commit/5d5600f8b4abb4c94e63bfce1cc5a29373295580)
drops bincode. Rebuild snapshots and retest canonical ordering. CLI checking now uses native
TypeScript and stock 6.0.3, rejects ES-module `export =`, and introduces compiler acquisition.
Keep these downloads outside offline builds. Rust toolchain stays 1.95.0.

### Native bindings and CVE triage

The eight commits to 150.4.0 change ValueView, SIMD string conversion, tests and benchmarks.
Both 150 tags point to V8 15.0.245.2, `ac1e23989121713ca642f6650b34deff7b686896`.
The 44/51 commits to 158.0/158.1 traverse 15.2 and reach the same 15.8.62.23 gitlink,
`297f7771e10071f09a77a53b3d1955957e4ceca5`. Neither minor bump advances engine bytes.
Review isolate affinity, Locker and Global threading, Option microtask queues, Boolean
interceptors, inspector and allocator APIs. SIMD is always compiled, multi-cage requires
source and excludes sandbox mode. Reconcile Linux sysroot support, artifact verification,
cache keys, mirror and skip-download paths. Rust stays 1.91.0. The seven extra commits
include String::write_v2 length (#2115), resizable BackingStore slices (#2118), cppgc
alignment (#2092), allocation limits and page hooks. Treat these as binding correctness
reasons to test 158.1 independently.

**Advisory evidence is partial.** GitHub repository advisory queries returned no July onward
entries for the three upstreams (latest Deno publication seen June 17). No release-specific
GHSA attribution was established. Keep the fix list separate from assigned advisories.
[CVE List](https://github.com/CVEProject/cvelistV5/tree/902be731469226b242166cda71e8a4bb7c6925de/cves/2026)
examples for V8 in Chrome during the interval include CVE-2026-87489 (memory corruption,
before 153.0.8010.36), CVE-2026-141793/141812/141814 (type confusion, use-after-free and
overflow respectively, before 158.0.8127.107). Also check CVE-2026-148125 (race, before
159.0.8154.58) beyond the candidate milestone. Chrome thresholds cannot establish standalone
V8 exposure or remediation. Before selecting bytes, map each advisory to upstream fixes,
gitlink ancestry/backports, compiled features and reachable APIs, with an owner for unresolved
cases. No complete CVE inventory or clearance is claimed.

### libkrun

Across 70 commits, prioritize balloon reports outside guest memory (`10d1aaf`), wrapping
GPU blob offsets (`6510462`), vsock guard release and refused connection removal
(`e77e9dc`, `d2d8dd6`), proxy cleanup, Unix/TSI half-close and draining, RX queue progress,
and macOS worker lifetime (`13a2aaa`). HVF masks SME on all vCPUs and handles two-byte MMIO.
Review block serial exposure (`ed10eb7`), init UID/GID parsing, virtiofs xattrs/readdirplus,
macOS balloon replacement in 2 MiB blocks and sleep clock handling. Keep unused devices
disabled. These fixes do not prove isolation or replace directional console validation.

Recheck C header and ABI for net tap const changes, render-server fd, reset exit code and
balloon mode APIs. Re-pin imago 0.2.2 → 0.2.6, workspace versions, firmware tarball CI
inputs and FreeBSD test image 14.3 → 14.5. No explicit MSRV increase identified across the
three comparisons. Toolchain pins alone cannot establish minimum compiler compatibility.

## Replay results

Each of the 11 merges had its second parent's tree. Replay therefore used each non-merge
once, in topological order. On conflict we recorded unmerged paths, aborted that pick and
continued on the last successful state. Later failures can cascade and later successes
can lack prerequisites. No resolutions or working combined queue are implied.

| Target | Clean / attempted | Conflicting commit and paths |
| --- | --- | --- |
| Deno 2.9.9 | 10 / 11 | `8d8c9e56` libs/core/ops_builtin.rs |
| rusty_v8 150.4.0 | 22 / 22 | none |
| rusty_v8 158.0.0 and 158.1.0 | 14 / 22 each | identical eight below |
| libkrun 1.19.8 | 15 / 16 | `ab3c9a57` src/devices/src/virtio/block/device.rs and src/libkrun/src/lib.rs |

Deno adds `op_get_shared_array_buffer_constructor` (#36627) inside the removed registry.
Keep only op_get_extras_binding_object, op_get_ext_import_meta_proto and
op_set_captured_bootstrap. Prove bootstrap still works without the new op or stop.
The sort patch applies but snapshot serialization changed. In libkrun reconcile the raw
read-only fd constructor and exported API against device ID and library changes. Successful
console picks alone cannot prove fd ownership or isolation.

**Clean commit IDs** in replay order (unique prefixes within each queue).

- v2.9.9 — a86d5b7c 1fdc8cea aafa35a9 9adb0b68 da10f70f 29b71f06 1f7d99a1 7ad62623 f6641075 275131fb
- v1.19.8 — 726dd76a 80bceae7 6bef122b 5eefb9f5 4b3169f9 f6376fd6 a5a33381 56afc9bd db0185d0 2fd862b1 8a2c9194 956eaec5 754c4b1d a10a1558 445df882
- v150.4.0 — f7d8315e ef8485d7 5419de6b 534e5237 17698cae 8b2c1cca 846b07c1 a43ee748 6b933c46 e84e27be c774d71b c92651bf aa921fa4 31e7bd74 9c9181dd 7d2cd985 343d1590 244641a9 e2191735 80e863dd 7daad797 84dea3cc
- Both 158 targets — f7d8315e ef8485d7 5419de6b 534e5237 17698cae 8b2c1cca 846b07c1 a43ee748 6b933c46 e84e27be c774d71b c92651bf 7daad797 84dea3cc

| Both 158 targets | Unmerged files |
| --- | --- |
| aa921fa4 | build.rs |
| 31e7bd74 | .github/workflows/governed-build.yml, governance/v150.2.0/README.md |
| 9c9181dd | .github/workflows/governed-build.yml, governance/v150.2.0/builder-linux-arm64.lock.json, scripts/governed/build_arm64_offline.sh, scripts/governed/verify_arm64_inputs.py |
| 7d2cd985 | .github/workflows/governed-build.yml, scripts/governed/verify_arm64_inputs.py |
| 343d1590 | scripts/governed/build_arm64_offline.sh, scripts/governed/collect_arm64_blocker.py, scripts/governed/verify_arm64_inputs.py |
| 244641a9 | .github/workflows/governed-build.yml, scripts/governed/verify_arm64_inputs.py |
| e2191735 | .github/workflows/governed-build.yml, governance/v150.2.0/README.md, scripts/governed/diagnose_arm64_gn_offline.sh, scripts/governed/fixtures/gn-args-diagnostic/BUILDCONFIG.gn, scripts/governed/verify_arm64_inputs.py |
| 80e863dd | .github/workflows/governed-build.yml, governance/v150.2.0/README.md, scripts/governed/diagnose_arm64_gn_offline.sh, scripts/governed/verify_arm64_inputs.py |

Only the first 158 conflict is established independently. The next seven touch Capsule-only
files after losing the prerequisite. Re-measure after porting the first.

### Mapping the 22 binding commits

**Replay** of individual path-prefixed apply checks against the unchanged facade gave
**0/22**. The aggregate also fails. Its 44 paths comprise three GitHub files, .gitignore,
build.rs, 16 governance files and 23 scripts/fixtures. The facade has Cargo.toml,
clippy.toml and lib.rs. There is no native builder there.

- `f7d8315e` through `a43ee748` in the clean 150 list cover publication, concurrency,
  bindgen runtime, offline closure, settings and source binding. Port those gates at the
  native repository root. Reject ambient downloads and wrong-source archives in Deno.
- `6b933c46` through `80e863dd` cover arm64 prefetch, headers, linking, GN and diagnostics.
  [Upstream #2058](https://github.com/denoland/rusty_v8/pull/2058) overlaps the
  `c92651bf`/`aa921fa4` edits. Retire duplicate resource-dir and include plumbing only
  after proving target and header equivalence. Translate RUSTY_V8_GLIBC_SYSROOT to the
  new RUSTY_V8_GLIBC_PREFIX contract and verify target triple, libclang, sysroot and linker.
  Keep old blocker JSON as history. It is obsolete as evidence for new bytes.
- `7daad797` and `84dea3cc` express governance policy. Reissue versioned ledgers and CI
  filters on each fork. No old lock, digest or workflow path transfers automatically.

## Assessment and proposed decision

Estimates are person-days for a first reviewed source port and gate preparation, excluding
queue time, full reconstruction, independent review and admission. Confidence is lower for
native work. Each runtime option requires the runtime and composition gates below.

| Path | Effort and risk | Security return and decision |
| --- | --- | --- |
| A. 2.9.4 + 150.2, targeted backports | 3–6 initially plus recurring engine triage, high residual risk | Carry reachable core fixes first. 150.4 costs another 1–2 days for binding review and adds string optimizations without engine remediation. Use only as a time-limited bridge with named maintenance owner. Same authority, no new ADR for equivalent patches. |
| B. 2.9.9 + fold and freeze | 15–25+, high provenance and update risk | Would require separately vendoring the native crate and gitlinks or substituting binary trust. No security benefit from consolidation itself. Requires an ADR changing source custody. Keep rusty_v8 active. |
| C. 2.9.9 + governed 158 | 3–5 Deno plus 5–10 native, high initial integration risk | Preferred. Test the locked control then the 158.1 binding fixes. Gains later V8 and core fixes subject to advisory review. Keep the source owners separate. Require a successor decision for composition, feature selection and changed evidence. |
| libkrun hold or backport | 1–3 per bounded fix, continuing divergence | Triage only reachable issues on the fixed device set. No new ADR for equivalent fixes. Defers broader HVF and worker fixes. |
| libkrun 1.19.8 | 4–8, high fd and lifecycle risk | Preferred separate review for bounds and lifecycle fixes. No new ADR for a source-only refresh under ADR-0022. Require one before changing device authority, ABI contract or accepted profile. |

**Proposed only — successor to ADR-0028 and ADR-0041 for this candidate.**
Retain independently governed native V8 source and Deno lines. Bind one reviewed V8-only
Cargo graph, toolchain, archive and snapshot to a new passive profile. Refuse alternate
engines, implicit downloads and unbound backend substitutions. Evaluate the libkrun
successor independently and compose only exact reviewed identities. Preserve historical
profiles. This decision confers no runtime, guest or release admission.

## Cost of a future authorized update

1. **Refs.** Preserve every [ledger](REPOSITORY_SETUP.md#accepted-governed-fork-readback)
   anchor, original merge, recovery, accepted and completed review ref, including libkrun
   baseline-v1.19.4-r1 and upstream-v1.19.4. Verify unused names before creating anything.
   For each selected version V (2.9.9, 158.0.0 control, 158.1.0, 1.19.8 or 150.4.0),
   lock `capsule/anchor-vV` at the exact tag SHA, use fresh `capsule/review-vV-r1`
   from that anchor and temporary `codex/port-vV-r1` for reviewed picks. Keep main
   integration-only. Never advance a historical ref. For same-anchor backports, verify
   the full accepted SHA against the ledger before creating each proposed review target.

   | Current accepted base | SHA prefix | Proposed new review target |
   | --- | --- | --- |
   | `capsule/accepted-v2.9.4-r3` | `3fa21d1a` | `capsule/review-v2.9.4-r4` |
   | `capsule/accepted-v150.2.0-r5` | `d0922106` | `capsule/review-v150.2.0-r6` |
   | `capsule/upstream-v1.19.4-r3` | `7432eda5` | `capsule/review-v1.19.4-r4` |

2. **Acceptance.** Require PR, green checks, resolved conversations, admin enforcement,
   no force/deletion, maintainer review and sole-maintainer zero required approvals with
   latest-push and CODEOWNER approval off. Read back exact base/head, parents, ancestry,
   tree, checks and protections. At the accepted merge, lock the completed review target
   and a fresh accepted ref with the target's version and revision (`capsule/accepted-vV-rN`
   or libkrun `capsule/upstream-vV-rN`) before switching default.
   A control alone receives no promotion. Update fork ledgers, verifier constants, CI branch
   filters, CODEOWNERS and Capsule setup/work plan together. Retain separate upstream,
   DCO and security review gates.
3. **Deno.** Recut both patches. Run tools/capsule/governed-deno-core/verify.mjs and
   c2b-fixture/verify.mjs, format, locked core checks, physical three-op and final-link
   scans, restore op_print to demand four-op rejection, perturb snapshot order and compare
   clean rebuilds. Repeat fixed source/input/completion, refused imports, file-open,
   descriptor and syscall seal tests.
4. **Native.** Recreate source lock (historically 20 gitlinks, enumerate anew), builder,
   Rust/LLVM/Clang/GN/Ninja pins, generated bindings, licenses, notices, SBOMs and unsigned
   provenance. Run scripts/governed/verify_inputs.py, verify_arm64_inputs.py and both
   release verifiers against clean offline builds. Mutate source, headers, interpreter,
   archive digest, target and tool paths. Require refusal. [Upstream CI](https://github.com/denoland/rusty_v8/actions/runs/48055430292)
   took about 121 minutes wall time. Its [Linux arm64 GNU release job](https://github.com/denoland/rusty_v8/actions/runs/48055430292/job/147439578302)
   took 15m19s with a cache step, x86 GNU 68m18s. Budget 2–6 hours per cold builder
   attempt (matrix timeout 360 minutes), 4–12 runner-hours for two independent attempts
   per target plus prefetch, retries and evidence. This is a planning allowance.
5. **Backend.** Recut the five-patch aggregate and later console deltas. Run the successor
   of governance/capsule-v1.19.4/scripts/verify-governed.sh, patch-queue, library,
   cargo-fmt, default-init separately and verify-mutations. Restore duplicate start,
   malformed-control acceptance, stop-blind output wait and unchecked port ID individually.
   Repeat raw-fd ownership, write refusal, directional chain, teardown, firmware/rpath,
   null filesystem and no-egress evidence before relying on changed bytes.
6. **Capsule.** Preserve the [historical candidate](GOVERNED_RUNTIME_RELEASE_CANDIDATE.md)
   (Deno ea18b9dc, rusty_v8 cbf56de2, backend compatibility cf0333cd). Version the
   release manifest, mutation corpus and scripts/verify-governed-runtime-release-candidate.mjs
   successor including exact keys, self digest, byte caps and C1 comparison. Runtime changes
   require all eight subjects (raw/gzip archive, binary, snapshot, bundle, root manifest,
   tar and gzip), dynamic root closure and C1 composition. Backend-only changes rebind
   compatibility without implying new runtime bytes. Recheck C2A caps, known answers,
   91 cases and 18 mutations. Keep C2B v1–v3 and materialized v4 immutable. Derive a
   successor with source/tree pins, fixture bindings, independent ABI audit, header,
   dylib, host runner, firmware and profile digest. Cross-check Go and TypeScript consumers
   under internal/protocol/runtimec2bpassive*, internal/execution/hostrunnermaterialized
   and packages/protocol with schemas/conformance.
7. **Transport.** Recheck ADR-0046 typed-guest-transport-v1 using
   scripts/generate-typed-guest-transport-fixtures.mjs --check and the paired verifier.
   Repeat 152/160/64-byte framing, 262144-byte caps, completion-last, cancellation,
   13 state/fault and 23 restoration cases. Regenerate changed bindings in successors only.
   Preserve ADR-0048 custody/freshness separation and ADR-0049's parked launch path.
   Run full Capsule verification and the [dependency checklist](ECOSYSTEM_REUSE_AND_ADOPTION.md)
   with footprint, fault, reproducibility, upgrade and removal owners. Live evidence needs
   separate authorization.

## Reproduction

Use a fresh system temporary directory. For each ledger row set fork to deno, rusty_v8
or libkrun, upstream to denoland/deno, denoland/rusty_v8 or libkrun/libkrun, base to
the anchor tag, head to the accepted SHA and targets to the space-separated candidate
tags above. Include intermediate Deno tags for manifest reads. Use Bash with unsigned,
local-only commits and no hooks. Partial clones may fetch missing blobs on demand.

```bash
set -eu
export GIT_COMMITTER_NAME=Replay GIT_COMMITTER_EMAIL=replay@example.invalid
export GIT_CONFIG_COUNT=3 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=false
export GIT_CONFIG_KEY_1=core.hooksPath GIT_CONFIG_VALUE_1=/dev/null
export GIT_CONFIG_KEY_2=credential.helper GIT_CONFIG_VALUE_2=''
git clone --filter=blob:none --single-branch --no-checkout --no-tags \
  "https://github.com/Shrimpworks/$fork.git" "$fork"
cd "$fork"
test "$(git rev-parse origin/HEAD)" = "$head"
for t in "$base" $targets; do
  git fetch --filter=blob:none --no-tags "https://github.com/$upstream.git" \
    "refs/tags/$t:refs/tags/$t"
  git rev-parse "$t^{}"
done
git log -1 --format='%H %T' "$head"
git diff --shortstat "$base" "$head"
for m in $(git rev-list --merges "$base..$head"); do
  git diff --quiet "$m^2" "$m"
done
for t in $targets; do
  git rev-list --left-right --count "$base...$t"
  git diff --shortstat "$base" "$t"
  git diff --name-status "$base" "$t"
  git log --oneline "$base..$t"
  git checkout --detach "$t"
  for c in $(git rev-list --reverse --topo-order --no-merges "$base..$head"); do
    if git cherry-pick "$c"; then echo "$t $c clean"
    else
      git rev-parse --verify CHERRY_PICK_HEAD
      git diff --name-only --diff-filter=U
      git cherry-pick --abort
    fi
  done
done
gh api --paginate "repos/$upstream/security-advisories?per_page=100" \
  --jq '.[]|[.ghsa_id,.published_at,.summary]'
cd ..
```

For the extra comparisons run from the temporary parent, with Deno last replayed at 2.9.9.
Check peeled tag identities against the tables before interpreting a rerun.

```bash
gh api 'repos/denoland/deno/tags?per_page=100' --jq '.[].name'
git -C deno merge-base v2.9.4 v2.9.9
git -C deno rev-list --left-right --cherry-pick --count v2.9.4...v2.9.9
git -C deno diff --shortstat v2.9.4 v2.9.9 -- libs/core
for t in v2.9.{4..9}; do
  git -C deno show "$t:Cargo.toml" | grep -E '^(v8|deno_core) ='
  git -C deno show "$t:Cargo.lock" | awk '/^name = "v8"$/{getline;print}'
done
git -C deno log --diff-filter=A v2.9.9 -- libs/deno_v8/Cargo.toml
git -C deno diff --exit-code v2.9.9 HEAD -- libs/deno_v8
for t in v150.2.0 v150.4.0 v158.0.0 v158.1.0; do git -C rusty_v8 ls-tree "$t" v8; done
for c in $(git -C rusty_v8 rev-list --reverse --topo-order --no-merges v150.2.0..origin/HEAD); do
  git -C rusty_v8 diff "$c^" "$c" |
    git -C deno apply --check --directory=libs/deno_v8 || echo "$c requires review"
done
gh api 'repos/denoland/rusty_v8/actions/runs/48055430292/jobs?per_page=100' \
  --jq '.jobs[]|[.name,.started_at,.completed_at]'
for id in 87489 141793 141812 141814 148125; do
  gh api "repos/CVEProject/cvelistV5/contents/cves/2026/${id%???}xxx/CVE-2026-$id.json" \
    --jq .content | base64 -d | jq '.containers.cna.descriptions[0].value'
done
```

A lazy history fetch initially reported a missing object. After bulk fetching missing
comparison blobs, the accepted commit resolved and the patch counts repeated with
`GIT_NO_LAZY_FETCH=1`. Confidence is high for observed trees, feature declarations and
mechanical conflicts, moderate for integration effort and limited for advisory coverage.
The owner decision is whether to fund both 158 comparisons and the independent backend
port, and who will maintain engine fix mapping before any advancement.
