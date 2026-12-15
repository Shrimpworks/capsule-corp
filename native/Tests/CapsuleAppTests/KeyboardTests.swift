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

@Test func reviewShortcuts() {
    var browser = DraftBrowser()
    #expect(DraftCommand.create.shortcut.key == "n")
    #expect(DraftCommand.create.shortcut.modifiers == [.command, .shift])
    let choices: [(DraftCommand, KeyEquivalent, LocalDraft.State)] = [
        (.cancel, "k", .cancelled), (.decline, "d", .declined),
    ]
    for (command, key, state) in choices {
        DraftCommand.openExample.perform(on: &browser)
        DraftCommand.create.perform(on: &browser)
        #expect(browser.selected?.state == .open)
        #expect(command.shortcut.key == key)
        #expect(command.shortcut.modifiers == [.command, .shift])
        command.perform(on: &browser)
        DraftCommand.dismiss.perform(on: &browser)
        #expect(browser.history.last?.state == state)
    }
}
