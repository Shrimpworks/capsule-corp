# Milestone 4 — offline results, receipt preview and audit trail

**PASSED** on December 14, 2026 against d771fb2. This extends the
[Milestone 3 walkthrough](OFFLINE_ATTEMPT.md) in place for its two public
fixtures. Installed trust, live execution and product admission remain **BLOCKED**.

## Inspect the cases

Run `pnpm walkthrough` after installation. Open `dist/offline-attempt.html`
directly after a successful build. An old file may survive a failed build.
Choose **Start review**, **Simulate approval** and **Inspect outcome**.

| Case | What to check |
| --- | --- |
| Proposal 01, original record | The 16-byte synthetic JSON result, unsigned receipt preview and ordered audit steps appear. Compare registration, plan and manifest with the Broker details. |
| Proposal 01, damaged copy | Recovery fails. Result and receipt fields clear. Return to the original record to compare the unchanged digest. |
| Proposal 02 | The public approval fails registration binding. No attempt, result, receipt or recovery controls appear. |
| Decline, cancellation or expiry | The practice session ends without an outcome panel. Reload to start over. |

Switching proposals resets the comparison to the original record.
All outcomes are recorded during the build. Selecting a case only changes
the display. The public evidence remains embedded in the page, so hiding
fields provides no confidentiality. The page cannot authorize, sign,
execute, issue receipts or read user files.

## What the checks establish

The [Go integration test](../internal/execution/registeredlifecycle/offline_walkthrough_test.go)
requires a fenced reader after response loss, then validates the reopened
completion, retry and replay behavior. It alters the stored JSON value
from true to null in a separate temporary snapshot without changing its
digest field. Opening that copy must return recovery-required with no
reader. Restoring the original bytes must recover the same completion.
This is a corruption check. It cannot detect an attacker rewriting all
evidence and digests together.

The test checks the exact synthetic bytes, length, SHA-256, unsigned
transcript digest, fake teardown, attempt and reviewed registration,
plan and source manifest. It projects only the public fixture fields.
The [builder](../scripts/review/build.mjs) pins the complete V2 report.
The [Node test](../scripts/offline-attempt.test.mjs) recomputes the
result digest, changes each preview field and checks outcome selection.
Review the evidence and disclosure before changing either fixture pin.
The audit text explains test assertions. It is neither a persistent event
log nor a replay of a signed transcript.

[ADR-0015](adr/0015-supervisor-transcripts-and-composed-receipts.md)
requires separately attributable approval and Supervisor evidence for
a composed execution receipt. This unsigned preview uses only the
[passive completion mechanism](adr/0042-freeze-passive-durable-completion-transaction.md).
No signed enforcement transcript, real runner, job output, attestation,
agent delivery, artifact release or new product authority is implied.
The existing no-guest test, built-in SHA-256 and text rendering suffice.
No new dependency or primitive is introduced.

## Verification and independent review

A fresh GPT-6.3 Astra High reviewer found no actionable defects in
the 13-file staged diff `167a68dd57a13a89093d178efb0699dc06df3536`
against d771fb2. The reviewer inspected the code before the documentation
and ran the focused Node integration test with the Go proxy disabled.

Author verification passed with `make ci CI_BASE=d771fb2`, `pnpm test`
(314 Node tests), preview, review:offline, simulate, walkthrough, static
site and changed document link checks. Changed-code lint passed. The
separate full Go audit retained 50 existing revive findings.

Offline Chromium checks covered keyboard access to Inspect outcome,
original and damaged records, restoration of the display, proposal
switching, refusal, non-approval paths, projection mutation and reflow
from 320 to 1280 pixels. The initial check caught comparison controls
visible on refusal. After the CSS correction, the controls were hidden
and the result and binding text cleared. Sampled axe scans found no
violations. These local checks do not establish WCAG conformance or
trusted display integrity.
