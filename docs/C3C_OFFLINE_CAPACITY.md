# Offline v2 capacity campaign

**PASSED** for the scoped offline exercises in [decision 4](C3C_SUPERVISOR_STATE_OWNER_DECISION.md#five-stops-for-owner-review).
**BLOCKED** for installed state and C3c. All local timings and size projections are
**ENGINEERING ESTIMATES**. No work was admitted. This run establishes no installed
APFS durability, power-loss behavior, authorization, or engine choice.

## Reproduce

Revision `200fa1a6da7a98f9f6e6e454bf6775b591773da6`, 2026-12-19.
Go 1.26.12 darwin/arm64, default test build without race instrumentation,
macOS 26.6.2 (25G83), MacBookPro18,4, Apple M1 Max, local APFS temporary
volume. Other repository verification ran concurrently. The minimum positive
monotonic increment observed over 10,000 reads was 41 ns, an empirical
resolution estimate only.

```sh
export GOTOOLCHAIN=go1.26.12 GOPROXY=off
go test ./internal/execution/registrationstate -run '^TestCapacityInjected' -count=1
go test ./internal/execution/registrationstate -run '^TestOfflineCapacityCampaign$' -count=1 -v -timeout=15m -args -capacity-campaign
```

Each suffix identifies a different disposable directory with synthetic authority
and a fake held owner. The existing growth fixture migrates seeded v1 records
and activates one cohort per segment. All writes are serial fixture setup.
The owner-held startup verifier brackets full active and referenced verification
with Go monotonic time and checks owner continuity. Each observation binds
installation, Supervisor, epoch and session. First means the first measured
open after setup, warm means a fresh verification in the same process.
Setup already touched the files. Cold cache and process restart are unavailable.
The verifier repeated full verification with absent commit evidence before any
possible admission. No consume or create occurred.

## Observations

- Hot 127 left room for at most one attempt by count alone. Hot 128 and mixed
  128 (one archived cohort) stopped on both opens. At 15 references the count
  alone did not stop. At 16 both opens stopped. No simulated permit overrides
  missing publication or cleanup bounds. No startup exceeded two seconds.
- Small pairs use 16 bytes each. Maximum uses 262,144 bytes each. The pending
  files are one comment-only `main.mjs` and one canonical JSON string in
  `input.json`. Their lengths are measured separately. V2 has no corresponding
  custody encoding. Its primary length was unchanged.
- **ENGINEERING ESTIMATES** for last, equal and over use actual coexisting
  logical file lengths of 8,388,607, 8,388,608 and 8,388,609 bytes respectively
  on each root and reopen. Each charges the primary, a temporary candidate
  copy of equal length, both pending inputs, two 512-byte timing placeholders
  and all remaining temporary reserve bytes once. Only last fits the isolated
  comparator. The reserve fills the requested boundary synthetically. It
  cannot measure worst remaining registration, approval, attempt, lifecycle,
  completion, audit, journal, publication, recovery and cleanup growth.
  That bound is **UNAVAILABLE** and blocks new work even for last.
- Interrupted archive publication after active replacement returned an
  indeterminate outcome. The successor verified but missing history refused
  work. Orphan-1, orphan-2 and orphan-3 interrupted after segment publication
  and refused on integrity before comparison. Missing-1, missing-2 and missing-3
  refused ordinary open and left empty directories. Lost owner refused on
  every measured root. Active and archive inventories stayed unchanged during
  inspection and refusal. All 39 directory removals were checked after cleanup.

## Durable timing and injected comparator tests

Exact durable commit timing including genesis is **UNAVAILABLE**.
V2 syncs the temporary file, renames and syncs the parent directory.
[Migration](../internal/execution/registrationstate/fixed_store_v2.go#L628)
and [activation](../internal/execution/registrationstate/fixed_store_v2_archive.go#L1862)
invoke callbacks after directory close.
[Mutation](../internal/execution/registrationstate/fixed_store_v2_mutation.go#L364)
has no final callback. Meaningful commit timing requires the selected engine
and a separately approved instrumentation decision. No supplied p95, elapsed
API time or estimate was used as a measured commit sample.

The fast CI tests inject durations only. Across two simulated sessions they
retain genesis and all 19 subsequent samples. Rank ceil(95 × 20 / 100) is 19.
One 250,000,001 ns value and 19 at 250,000,000 ns pass. Two slow values trip.
Startup at 2,000,000,000 ns passes and one ns more trips. The tests model
retention of each of the five trips on reopen and refuse unknown bounds,
overflow, clock anomalies, wrong sessions, missing or empty histories,
sequence gaps and interruptions at intent, publication and sample closure.
A persistent timing journal and durable trip latch are **UNAVAILABLE** in v2.
These comparator tests provide no crash persistence evidence.

## Raw startup samples — ENGINEERING ESTIMATES

Individual roots only. Primary and pending are logical bytes. Pending excludes
the separately charged reserve files described above. No pooling.

| Root | Attempts | References | Primary | Pending pair | First ns | Warm ns |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| small-1 | 1 | 0 | 21298 | 32 | 2236000 | 1824000 |
| small-2 | 1 | 0 | 21298 | 32 | 1978500 | 1962166 |
| small-3 | 1 | 0 | 21298 | 32 | 1982125 | 2045167 |
| maximum-1 | 1 | 0 | 21298 | 524288 | 2137666 | 2050750 |
| maximum-2 | 1 | 0 | 21298 | 524288 | 2242417 | 1887084 |
| maximum-3 | 1 | 0 | 21298 | 524288 | 1992708 | 2212042 |
| hot127-1 | 127 | 0 | 1914251 | 32 | 164787375 | 167019542 |
| hot127-2 | 127 | 0 | 1914251 | 32 | 164539791 | 165210041 |
| hot127-3 | 127 | 0 | 1914251 | 32 | 189862500 | 166629000 |
| hot128-1 | 128 | 0 | 1929326 | 32 | 378816959 | 267391917 |
| hot128-2 | 128 | 0 | 1929326 | 32 | 166732250 | 168233625 |
| hot128-3 | 128 | 0 | 1929326 | 32 | 167516125 | 168788833 |
| segments15-1 | 17 | 15 | 179616 | 32 | 36004250 | 35079375 |
| segments15-2 | 17 | 15 | 179616 | 32 | 36277583 | 57686333 |
| segments15-3 | 17 | 15 | 179616 | 32 | 36138542 | 35574875 |
| segments16-1 | 17 | 16 | 168897 | 32 | 35107750 | 35811125 |
| segments16-2 | 17 | 16 | 168897 | 32 | 35561000 | 35843708 |
| segments16-3 | 17 | 16 | 168897 | 32 | 36835000 | 37191250 |
| mixed128-1 | 128 | 1 | 1920646 | 32 | 167959500 | 168273500 |
| mixed128-2 | 128 | 1 | 1920646 | 32 | 166895542 | 168903167 |
| mixed128-3 | 128 | 1 | 1920646 | 32 | 178615541 | 169213875 |
| interrupted-1 | 2 | 1 | 27606 | 32 | 4385792 | 4306708 |
| interrupted-2 | 2 | 1 | 27606 | 32 | 4350750 | 4018333 |
| interrupted-3 | 2 | 1 | 27606 | 32 | 3956625 | 3792666 |
| last-1 | 1 | 0 | 21298 | 32 | 1959375 | 1840209 |
| last-2 | 1 | 0 | 21298 | 32 | 1955375 | 1829666 |
| last-3 | 1 | 0 | 21298 | 32 | 1956291 | 1802667 |
| equal-1 | 1 | 0 | 21298 | 32 | 1978916 | 1949792 |
| equal-2 | 1 | 0 | 21298 | 32 | 1971458 | 1894917 |
| equal-3 | 1 | 0 | 21298 | 32 | 2314708 | 1932500 |
| over-1 | 1 | 0 | 21298 | 32 | 2470792 | 2256292 |
| over-2 | 1 | 0 | 21298 | 32 | 1978667 | 1811792 |
| over-3 | 1 | 0 | 21298 | 32 | 2535292 | 1951333 |
