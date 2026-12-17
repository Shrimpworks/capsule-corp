import CapsuleDraftCore
import Foundation
import Testing
@testable import CapsuleApp

@MainActor
@Test func reviewTextAndActions() throws {
    let zone = try #require(TimeZone(secondsFromGMT: 0))
    let locale = Locale(identifier: "en_GB")
    let start = Date(timeIntervalSince1970: 0)
    var now = start
    let model = DraftModel(browser: DraftBrowser(now: { now }))

    func check(_ state: String, enabled: Bool) throws {
        let draft = try #require(model.browser.selected)
        let view = ReviewPresentation(draft, locale: locale, timeZone: zone)
        #expect(view.id == draft.id)
        #expect(view.title == "Hello #\(draft.id)")
        #expect(view.sidebar == "Hello #\(draft.id) · \(state)")
        #expect(view.status == "Unregistered draft · \(state) · expires 00:15")
        #expect(view.source == "main.mjs · 50 bytes · SHA-256 af51632fb076")
        #expect(view.input == "inline JSON · 19 bytes")
        #expect(view.limits == "5000 ms wall time · 65536 bytes output")
        #expect(view.result == "None. Never registered or run.")
        #expect(view.availability == "Approval and running are not available yet.")
        #expect(view.canReview == enabled)
    }

    for _ in 1...3 {
        model.perform(.openExample)
        model.create()
        try check("Open", enabled: true)
    }
    model.perform(.dismiss)
    #expect(model.browser.state == .empty)
    #expect(model.browser.history.map(\.state) == [.open, .open, .open])
    model.select(1)
    model.review(1, action: .cancel)
    try check("Cancelled", enabled: false)
    model.select(2)
    model.review(1, action: .cancel)
    try check("Open", enabled: true)
    model.review(2, action: .decline)
    try check("Declined", enabled: false)
    #expect(model.browser.selected?.declineReason == "Owner chose not to proceed.")
    model.select(3)
    now = start.addingTimeInterval(899)
    model.refresh()
    try check("Open", enabled: true)
    now = start.addingTimeInterval(900)
    model.refresh()
    try check("Expired", enabled: false)
    #expect(model.browser.history.map(\.state) == [.cancelled, .declined, .expired])
}

@Test func reviewControls() throws {
    let app = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
        .deletingLastPathComponent().deletingLastPathComponent().appending(path: "Sources/CapsuleApp")
    let window = try String(contentsOf: app.appending(path: "CapsuleApp.swift"), encoding: .utf8)
    #expect(window.contains(#".accessibilityLabel("Hello, public example")"#))
    #expect(window.contains(".accessibilityLabel(row.sidebar)"))
    #expect(window.contains(#".accessibilityLabel("Create local draft from Hello")"#))
    #expect(window.contains(#"Button("Dismiss") { model.perform(.dismiss) }"#))
    #expect(window.contains(".keyboardShortcut(DraftCommand.openExample.shortcut)"))
    #expect(window.contains(".keyboardShortcut(DraftCommand.dismiss.shortcut)"))
    #expect(window.contains(".onExitCommand { model.perform(.dismiss) }"))
    #expect(window.components(separatedBy: ".keyboardShortcut").count == 3)
    let review = try String(contentsOf: app.appending(path: "ReviewDetail.swift"), encoding: .utf8)
    #expect(review.contains(#"Button("Cancel draft")"#))
    #expect(review.contains(#"Button("Decline draft")"#))
    #expect(review.contains(#".accessibilityLabel("Cancel draft \(review.title)")"#))
    #expect(review.contains(#".accessibilityLabel("Decline draft \(review.title)")"#))
    #expect(review.contains(#".accessibilityLabel("\(label), \(value)")"#))
    #expect(review.contains(".disabled(!review.canReview)"))
    #expect(!review.contains(".keyboardShortcut"))
    #expect(review.components(separatedBy: ".onKeyPress(.return) { .handled }").count == 3)
}
