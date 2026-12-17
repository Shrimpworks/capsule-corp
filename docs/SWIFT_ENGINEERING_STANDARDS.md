# Swift engineering standards

This is the code-quality bar for Swift in Capsule's native macOS app, CLI and shared
library. The general guidance is adapted from the Tadpole project standards approved 2026-12-09.
The Capsule owner adopted these standards and the UI process below on 2026-12-14.

## Package, toolchain and dependencies

- Follow [ADR-0052](adr/0052-share-native-draft-core.md). Both `CapsuleApp` and the
  `capsule` CLI depend on `CapsuleDraftCore` in the `native/` SwiftPM package. Keep decoding,
  validation and projection in the core. It imports neither SwiftUI nor either executable.
- Target macOS 14 and use Swift 6 language mode. Keep deployment target, Swift tools version
  and language mode changes out of feature PRs. Review those changes separately.
- Prefer no additional dependencies. Before adding a package or implementing a primitive,
  identify the relevant roadmap row and complete the dependency checklist in
  [Ecosystem reuse and adoption](ECOSYSTEM_REUSE_AND_ADOPTION.md).

For an unsigned local click-check on macOS 14 or later, run `pnpm native:app` from the
repository root. Each build creates a fresh `Capsule Draft Viewer.app` under
`native/.build/viewer.*/`. Run the printed `open` command to launch it. Quit the viewer
before testing a new build. The script does not install or launch the app.

## Draft authority

- Label the preview **Unregistered draft** in both interfaces. A draft preview is never the
  trusted approval display. Sharing the bytewise encoding gives it no authority. The Approval
  Broker must read back Supervisor-registered data under
  [ADR-0043](adr/0043-freeze-broker-rendering-and-approval-verification.md).
- Keep Approve and Run unavailable and explain why. For example, “This draft has no registration
  ID. You can inspect it, but you can't approve or run it.” Installed actions remain `BLOCKED`.
- Native code may not use Keychain, LocalAuthentication, XPC listeners or registration, signing
  or networking outside a separately authorized gate for that operation.
- Keep drafts in memory. Persist data only through an owner-approved protected store. Never
  fall back to preferences, logs or a temporary file.

## UI process

Until the owner approves a design, keep the UI bare bones. Use stock controls with no custom
styling, extra screens or added affordances. Before building any new screen, give the owner a
short design note or mockup showing the task, states and available actions. Logic, state models
and tests may proceed independently while the design awaits approval.

End each UI stage with a short owner click-check script. Give a starting state, actions and
expected results. Build a real `.app` bundle for every click-check. The unbundled SwiftPM
executable lacks an `Info.plist` and bundle identifier, so the Dock, Cmd-Tab and app activation
can misbehave. Use `swift run CapsuleApp` for layout only.

For the draft viewer, use these steps.

1. Run `pnpm native:app` and use the printed `open` command. Check the Dock icon and switch
   away and back with Cmd-Tab.
   Open **Hello** with Cmd-O. Check that
   **Unregistered draft**, the source, byte length, SHA-256 and limits are visible.
2. Tab through the controls. Confirm VoiceOver reads why approval and running are unavailable.
   If an approved design shows **Approve** and **Run**, tab to both and check that each is
   disabled and VoiceOver reads its reason.
3. Press Escape. Confirm the draft closes and nothing else changes.

Record anything the owner or reviewer has yet to observe on a real Mac as
**[unverified] on a real Mac**. Offscreen rendering can check layout but does not draw AppKit
chrome. Have the owner check the sidebar, toolbar and window edges on a real Mac, including
the inset sidebar edge on macOS 26. Include keyboard focus and focus rings in the script too.

## Concurrency and SwiftUI

- Put view-facing state and actions in an `@MainActor @Observable` model. Do not use
  `ObservableObject` or `@Published`. Pass `Sendable` values across isolation boundaries.
- Use structured concurrency and `async`/`await`. Do not use `DispatchQueue` and completion handlers.
  Cancel long-lived tasks when their owner goes away. Await an explicit readiness signal,
  never a `Task.sleep` delay.
- Comment every `@unchecked Sendable` and `nonisolated(unsafe)` at the declaration. Name the
  mechanism that protects the state and explain why concurrent access is safe.
- Derive a pure presentation struct from the model. It supplies labels, rows, enabled states
  and refusal reasons. The view renders that value and forwards actions to the model.
  Keep `body` pure. No I/O, task creation, clock reads or state changes during evaluation.
- Give rows stable identities that survive refresh and reordering. Avoid array offsets and
  freshly generated UUIDs on each render.
- Keep one `Window` scene. Avoid `#available` branches that declare alternative scenes.
  That pattern broke on Swift 6.3.
- In a `NavigationSplitView`, set the sidebar split item's `collapseBehavior` to
  `.useConstraints`. AppKit's default can grow the window and squeeze the toolbar when
  the sidebar reopens. Give sidebar visibility one `@Observable` owner and bind both
  `columnVisibility` and the View menu item to that state. A Capsule sidebar PR is in progress.
- In `NSViewRepresentable` bridges and notification observers, capture the window and
  split view controller weakly. Never retain either object.
- When sheets arrive, present only one at a time. While a sheet is open, disable menu
  commands that change the screen beneath it and guard Cmd-Q against quitting accidentally.

## Keyboard, accessibility and errors

- Give destructive actions no keyboard shortcut, including menu equivalents. A Delete binding
  can intercept text editing and remove an entire item. Escape cancels. Return must never
  confirm a destructive action, even as a dialog default.
- Support keyboard-only use and give every control a meaningful VoiceOver label. Name the
  affected item in destructive labels. Express every status in words, never by colour alone.
- Map typed errors to plain words in one place. Say what happened, what it means and what
  the person can do next. Keep raw error descriptions, codes and private paths off screen.

## Style and resources

- Default to `internal`, keep helpers `private` and expose only what another target needs.
  Write a `///` comment on every public API explaining why it exists and what callers can rely on.
- Prefer structs and enums for values. Mark classes `final`. Handle missing values and thrown
  errors explicitly. No force unwraps or `try!`.
- In a packaged app, SwiftPM's generated `Bundle.module` accessor can call `fatalError` if it
  cannot find the resource bundle. Check `Bundle.main.resourceURL` first and handle missing
  resources safely. Only access `Bundle.module` where its bundle is known to exist.

## Testing

- Use Swift Testing. Cover accepted inputs and refusals. Under ADR-0052, compare exact proposal
  bytes and complete results against the TypeScript protocol oracle's shared
  [known-answer fixtures](../schemas/conformance/draft-projection-v0/README.md).
  Keep Node and fixture generation out of the native runtime.
- Test model transitions with injected clocks and explicit events. Advance time in the test.
  Never wait on wall-clock time or assert elapsed time.
- Use text snapshots of the pure presentation value. Include the draft label, disabled actions
  and reasons so a wording or availability change is visible in review.
- Use fakes, synthetic data and disposable directories with a temporary `HOME`. Automated tests
  must never touch real machine state, the Keychain or the user's actual `HOME`.

## Recommendations for existing native code

The native work reviewed on 2026-12-14 has few public API comments, no
`@MainActor @Observable` model yet and no separate presentation struct with text snapshots.
Recommended follow-ups are to document public contracts, introduce the model as view state
grows and extract presentation with snapshot coverage. These are recommendations only for
existing code.

## Before you open a native PR

- [ ] Check target dependencies, toolchain settings and any dependency review.
- [ ] Verify that the preview explains unavailable actions and adds no authority or storage.
- [ ] Review isolation, task cancellation, public API comments and error paths.
- [ ] Run the relevant Swift tests and repository checks. Report results and any missing evidence.
- [ ] For UI work, link the design note or mockup, record owner approval where needed and
      include the click-check script. Cover keyboard use, labels, focus and destructive actions.
      Mark unseen behaviour **[unverified] on a real Mac**.

## Precedence

If these standards conflict with `AGENTS.md` or the [threat model](security/THREAT_MODEL.md),
those documents take precedence. Raise the conflict for review.
