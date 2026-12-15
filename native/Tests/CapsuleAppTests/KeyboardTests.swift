import CapsuleDraftCore
import SwiftUI
import Testing
@testable import CapsuleApp

@Test func keyboardNavigation() {
    var browser = DraftBrowser()
    let open = DraftCommand.openExample
    #expect(open.shortcut.key == "o")
    #expect(open.shortcut.modifiers == .command)
    open.perform(on: &browser)
    guard case .valid = browser.state else {
        Issue.record("Command-O must open Hello")
        return
    }
    let dismiss = DraftCommand.dismiss
    #expect(dismiss.shortcut.key == .escape)
    #expect(dismiss.shortcut.modifiers.isEmpty)
    dismiss.perform(on: &browser)
    #expect(browser.state == .empty)
}
