import Foundation
import Testing
@testable import CapsuleDraftCore

@Test func closedReviewModel() throws {
    // Exact allowlists exclude registration, approval, grants, execution and receipts.
    #expect(LocalDraft.State.allCases == [.open, .cancelled, .declined, .expired, .dismissed])
    #expect(LocalDraft.Action.allCases == [.cancel, .decline, .dismiss, .expire])
    var instant = Date(timeIntervalSince1970: 0)
    var browser = DraftBrowser(now: { instant })
    browser.openExample()
    let cancelledExample = browser.apply(.cancel)
    #expect(!cancelledExample)
    #expect(browser.history.isEmpty)
    browser.createLocalDraft()
    let initial = try #require(browser.selected)
    #expect(initial.state == .open)
    #expect(initial.deadline.timeIntervalSince(instant) == 900)
    for action in LocalDraft.Action.allCases {
        instant = initial.deadline.addingTimeInterval(-0.001)
        var copy = browser
        copy.refresh()
        #expect(copy.selected == initial)
        let early = copy.apply(.expire)
        #expect(!early)
        let expected: LocalDraft.State
        switch action {
        case .cancel: expected = .cancelled
        case .decline: expected = .declined
        case .dismiss: expected = .dismissed
        case .expire:
            instant = initial.deadline
            expected = .expired
        }
        let accepted = copy.apply(action)
        #expect(accepted)
        #expect(copy.selected?.state == expected)
        #expect(copy.selected?.declineReason == (expected == .declined ? "Owner chose not to proceed." : nil))
        let terminal = copy.selected
        for next in LocalDraft.Action.allCases {
            let repeated = copy.apply(next)
            #expect(!repeated)
            #expect(copy.selected == terminal)
        }
        instant = initial.deadline
        copy.refresh()
        #expect(copy.selected == terminal)
        var late = browser
        let changed = late.apply(action)
        #expect(changed == (action == .expire))
        #expect(late.selected?.state == .expired)
    }
}

@Test func sessionHistory() throws {
    var instant = Date(timeIntervalSince1970: 0)
    var browser = DraftBrowser(now: { instant })
    browser.openExample()
    browser.createLocalDraft()
    let first = try #require(browser.selected)
    browser.createLocalDraft()
    #expect(browser.history.count == 1)
    browser.openExample()
    #expect(browser.selected == nil)
    #expect(browser.state == .valid(first.projection))
    browser.createLocalDraft()
    browser.dismiss()
    #expect(browser.state == .empty)
    #expect(browser.selected == nil)
    #expect(browser.history.map(\.state) == [.open, .dismissed])
    instant = first.deadline.addingTimeInterval(1)
    browser.revisit(first.id)
    #expect(browser.state == .valid(first.projection))
    #expect(browser.selected?.state == .expired)
    #expect(browser.selected?.projection == first.projection)
    browser.dismiss()
    browser.revisit(2)
    #expect(browser.selected?.state == .dismissed)
    #expect(DraftBrowser().history.isEmpty)
}

@Test func unavailableReasons() {
    #expect(LocalDraft.result == "No result: never registered or run")
    #expect(LocalDraft.approvalReason == "Approval requires the trusted Broker display fetching Supervisor-registered bytes.")
    #expect(LocalDraft.runReason == "Execution BLOCKED. Local drafts cannot be registered or run.")
}
