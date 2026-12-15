# Milestone 2 — offline approval experience

## A1. Contract and acceptance

Baseline 7f58f95. The [Milestone 1](OFFLINE_BROKER_PREVIEW.md) fixtures
and [ADR-0043](adr/0043-freeze-broker-rendering-and-approval-verification.md)
are authoritative for review data. This browser exercise is outside the
trusted UI. The ecosystem map reserves product user presence for native
controls. Reuse the Go projection, built-in Node tooling and browser
controls without a new dependency or cryptographic protocol.

- A2. Generate one self-contained file from both separately fetched
  records. Reject changed projections, crossed locators and eligible
  records. No file picker, dynamic input, services or remote assets.
- A3. Show exact escaped source, declared scope, input digest and length
  with the missing content explicit, resolved limits, warnings, identity,
  expiry and full verification details. No caller display labels.
- A4. Simulate approval, decline, cancel and expiry. Bind the active
  interaction to one fixture. Focus loss, hiding, switching or leaving
  cancels. Expiry wins at equality. Terminal decisions cannot be changed
  or replayed. No approval object, signing, durable decision or execution.
- A5. Exercise timing, substitution, misleading source, keyboard, focus,
  announcements, responsive layout, contrast and offline behavior.
- A6. Obtain independent review before accepting the offline scope.

No browser event, simulated outcome or file conveys authority. No change
to native work, product admission, the daemon, installed IPC or C5b19.

## A2–A4. Opening the experience

Run `pnpm review:offline` after installation. Open the generated
`dist/offline-review.html` locally. It needs no server or network.
Compare the two fixed proposals, expand verification details and select
**Start review** to practice. Each proposal has one in-memory session.
Switching cancels the previous pending interaction. Reload creates a
new simulation from embedded fixtures, never a fresh authenticated
Supervisor fetch. Regenerate after any build failure or source change.
No history or decision is saved.

The [Go test](../internal/execution/authorityplane/offline_review_test.go)
calls the Milestone 1 passive flow and checks both locator bindings
before serializing the public ineligible views. The [builder](../scripts/review/build.mjs)
accepts one exact SHA-256-pinned pair and embeds it as base64 with hashed
inline code and style. Any projection change requires checking the
fixture contents, request scope and display before revising the pin.
The capability description is fixed for these two reviewed fixtures.
Avoid generalizing it to arbitrary proposals. The input bytes are absent.

The [page](../scripts/review/app.mjs) renders text nodes. It preserves
the Broker's byte escapes and makes the complete digests and identities
available. The session starts a relative simulation of the earlier
fixture deadline, using browser milliseconds. An event checks elapsed
time again before any decision. Equality, regression or invalid elapsed
time closes the session. The browser clock is untrusted. A change to
displayed projection text or children during review disables the page.
These checks catch accidental substitutions in the demonstration.
An edited local file, altered browser, synthetic click or impersonated
window is outside this exercise. No product trusts the resulting state.

## A5. Verification and reproduction

- After the build, run `node --test scripts/offline-review.test.mjs`.
  This suite is also covered by root `pnpm test`. Check terminality,
  independent fixture sessions, earlier deadline and equality, clock
  errors, the pinned bundle, warning and source substitutions, missing
  input content and CSP hashes.
- Open the file offline. Tab through both selectors, open details with
  Enter, start with Enter and check focus on Cancel. Escape must close
  the pending interaction. In new simulations exercise each outcome
  and verify that switching away and back cannot reopen a terminal one.
- Switch while pending, blur the window or leave the page. Pending
  decisions must close. Alter the displayed source text in a local
  test DOM and try to approve in the same task. Expect only the
  unavailable message. No remote request is expected.
- Inspect at 320, 390, 768, 820, 821, 960 and 1280 CSS pixels including
  expanded digests. Verify text wrapping and visible focus. Audit ready,
  active and expired states with accessibility tooling.

Local headless Chromium checks using cached Playwright 1.65.1 and
axe-core 4.14.0 passed those interaction and reflow checks. Browser
networking was disabled. Focus loss and pagehide were injected events.
The WCAG A/AA automated scan (tags wcag2a, wcag2aa, wcag21aa, wcag22aa)
reported zero violations in the three sampled states. Browser tools
are local verification aids only. No manual screen-reader, installed
UI, focus security, real user presence or full WCAG claim follows.

## A6. Independent acceptance

**PASSED** through A6 on December 14, 2026 for the two public fixtures
only. One fresh GPT-6.3 Astra High reviewer found no actionable defects
in the nine-file staged diff `2e32fbfdd7ae804d6e7fbaa8d767136d5a72a540`
against 7f58f95. The reviewer checked the generated records and ran
the three focused Node tests. Browser and accessibility checks were
performed by the author separately, including automatic expiry with a
controlled browser clock and cancellation on hidden visibility. The
observer covers projection text and child changes only. It does not
authenticate the DOM, attributes, origin or user.

The [native candidate](adr/0049-park-c5b19-native-candidate.md) stays
parked. Live work and product admission remain **BLOCKED**.
